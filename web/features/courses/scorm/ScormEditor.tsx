import { ScormPackageStatus } from "@/src/generated/enums"
import { CoursewareLauncher } from "../courseware/Workbench"
import { useEffect, useEffectEvent, useRef, useState } from "react"
import { Package, Upload } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  getAccessToken,
  request,
  requestDownload,
  errorMessage,
} from "@/api/client"
import type { EditableLesson } from "../course-authoring"
import type { ScormPackage } from "../api"

import { packages } from "../api"

export function ScormPoll({
  id,
  update,
}: {
  id: number
  update: (value: ScormPackage) => void
}) {
  const notify = useEffectEvent(update)
  useEffect(() => {
    let closed = false
    let timer: ReturnType<typeof setTimeout>
    async function poll() {
      try {
        const data = await request<ScormPackage>(packages + "/" + id, {
          cache: "no-store",
        })
        if (closed) return
        if (
          data.status === ScormPackageStatus.Ready ||
          data.status === ScormPackageStatus.Failed
        ) {
          notify(data)
          return
        }
      } catch {
        /* Temporary network errors are retried while the draft remains open. */
      }
      if (!closed) timer = setTimeout(poll, 2000)
    }
    void poll()
    return () => {
      closed = true
      clearTimeout(timer)
    }
  }, [id])
  return null
}

export function ScormEditor({
  node,
  limit,
  onEdit,
  issue,
}: {
  node: EditableLesson
  limit: number
  onEdit: (v: Partial<EditableLesson>) => void
  issue?: string
}) {
  const picker = useRef<HTMLInputElement>(null)
  const current = useRef<XMLHttpRequest | null>(null)
  const [progress, setProgress] = useState<number>()
  const [error, setError] = useState("")
  const pkg = node.scorm
  useEffect(
    () => () => {
      current.current?.abort()
    },
    []
  )
  function upload(file?: File) {
    if (!file || current.current) return
    if (
      !file.name.toLowerCase().endsWith(".zip") ||
      !file.size ||
      file.size > limit * 1048576
    ) {
      setError("请选择不超过 " + limit + " MiB 的非空 ZIP 文件")
      return
    }
    const xhr = new XMLHttpRequest()
    current.current = xhr
    setError("")
    setProgress(0)
    xhr.open("POST", "/api/v1/org" + packages)
    xhr.setRequestHeader("Authorization", "Bearer " + getAccessToken())
    xhr.responseType = "json"
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable)
        setProgress(Math.round((e.loaded / e.total) * 100))
    }
    xhr.onload = () => {
      if (xhr.response?.code === 0) onEdit({ scorm: xhr.response.data })
      else
        setError(xhr.response?.message || "上传失败，请检查文件大小和网络连接")
    }
    xhr.onerror = () => setError("上传失败，请检查网络连接")
    xhr.onloadend = () => {
      current.current = null
      setProgress(undefined)
    }
    const data = new FormData()
    data.append("file", file)
    xhr.send(data)
  }
  async function download() {
    if (!pkg) return
    try {
      const file = await requestDownload(
        packages + "/" + pkg.id + "/source",
        600000
      )
      const link = document.createElement("a")
      link.href = URL.createObjectURL(file)
      link.download = pkg.name
      link.click()
      setTimeout(() => URL.revokeObjectURL(link.href), 60000)
    } catch (e) {
      setError(errorMessage(e, "下载失败"))
    }
  }
  if (!limit) return <p>当前未启用 SCORM，请联系管理员。</p>
  return (
    <div className="grid min-w-0 gap-4 text-sm">
      <CoursewareLauncher
        title={node.title}
        pkg={pkg}
        disabled={progress !== undefined}
        apply={(scorm, graded) =>
          onEdit({ scorm, scormRule: graded ? "passed" : "completed" })
        }
      />
      <input
        hidden
        type="file"
        accept=".zip"
        ref={picker}
        onChange={(e) => {
          upload(e.target.files?.[0])
          e.target.value = ""
        }}
      />
      <div
        className="rounded-lg flex min-w-0 flex-wrap items-center gap-3 border border-dashed bg-muted/30 p-4"
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault()
          upload(e.dataTransfer.files[0])
        }}
      >
        <Package className="size-6 text-muted-foreground" />
        <div className="min-w-0 flex-1 basis-44">
          <div className="font-medium wrap-anywhere">
            {pkg?.name ?? "拖放 SCORM 课件到这里"}
          </div>
          <div className="mt-1 text-xs text-muted-foreground" role="status">
            {progress !== undefined
              ? "上传中 " + progress + "%"
              : pkg
                ? [
                    (pkg.size / 1048576).toFixed(2) + " MiB",
                    pkg.status === ScormPackageStatus.Ready
                      ? "SCORM " +
                        pkg.version +
                        " · " +
                        pkg.items?.length +
                        " 个学习单元"
                      : pkg.status === ScormPackageStatus.Failed
                        ? "处理失败"
                        : "正在解析课件…",
                  ].join(" · ")
                : "支持 SCORM 1.2、2004，ZIP 最大 " + limit + " MiB"}
          </div>
        </div>
        {progress !== undefined ? (
          <Button variant="outline" onClick={() => current.current?.abort()}>
            取消上传
          </Button>
        ) : (
          <div className="flex flex-wrap gap-2">
            {pkg?.status === ScormPackageStatus.Failed && (
              <Button
                variant="outline"
                onClick={() =>
                  request<ScormPackage>(packages + "/" + pkg.id + "/retry", {
                    method: "POST",
                  })
                    .then((scorm) => onEdit({ scorm }))
                    .catch((e) => setError(errorMessage(e, "重试失败")))
                }
              >
                重新处理
              </Button>
            )}
            <Button
              variant="outline"
              id="course-pdf-upload"
              onClick={() => picker.current?.click()}
            >
              <Upload />
              {pkg ? "更换课件" : "选择课件"}
            </Button>
            {pkg && (
              <>
                <Button variant="ghost" onClick={download}>
                  下载
                </Button>
                <Button
                  variant="ghost"
                  onClick={() => {
                    onEdit({ scorm: undefined })
                    setError("")
                  }}
                >
                  移除
                </Button>
              </>
            )}
          </div>
        )}
      </div>
      {(error || pkg?.error || issue) && (
        <p className="text-destructive" role="alert">
          {error || pkg?.error || issue}
        </p>
      )}
      <fieldset className="grid gap-3">
        <legend className="mb-2 font-medium">完成条件</legend>
        {(["completed", "passed"] as const).map((rule) => (
          <label
            className="rounded-lg flex cursor-pointer items-start gap-2 border p-3 has-checked:border-primary"
            key={rule}
          >
            <input
              type="radio"
              aria-label={
                rule === "completed" ? "课件学习完成" : "课件考核通过"
              }
              name="scorm-rule"
              className="mt-1 accent-primary"
              checked={node.scormRule === rule}
              onChange={() => onEdit({ scormRule: rule })}
            />
            <span>
              {rule === "completed" ? "课件学习完成" : "课件考核通过"}
              <span className="mt-1 block text-xs leading-5 text-muted-foreground">
                {rule === "completed"
                  ? "所有学习单元完成后自动完成学习。"
                  : "课件需上报考核通过状态，否则学员无法完成学习。"}
              </span>
            </span>
          </label>
        ))}
      </fieldset>
      {pkg?.items && pkg.items.length > 1 ? (
        <div>
          <h4 className="font-medium">学习单元</h4>
          <ol className="mt-2 list-inside list-decimal divide-y">
            {pkg.items.map((i) => (
              <li className="py-2 wrap-anywhere" key={i.id}>
                {i.title}
              </li>
            ))}
          </ol>
        </div>
      ) : null}
    </div>
  )
}
