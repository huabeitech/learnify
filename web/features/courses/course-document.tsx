import { useEffect, useState, type ReactNode } from "react"
import { Download, FileText, LoaderCircle } from "lucide-react"
import { errorMessage, request, requestDownload } from "@/api/client"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import { CoursePDFAttachment } from "./media"

export type CourseDocument = {
  id: number
  name: string
  status: "processing" | "failed" | "ready"
  hint?: string
  error?: string
}
export const documentsURL = "/training/course-documents"

// Keep polling even when the author moves to another chapter or opens preview.
export function ConversionWatcher({
  id,
  onResult,
}: {
  id: number
  onResult: (doc: CourseDocument) => void
}) {
  useEffect(() => {
    let stopped = false
    let lastHint: string | undefined
    let warned = false
    let timer: number
    async function check() {
      try {
        const result = await request<CourseDocument>(
          documentsURL + "/" + id,
          {}
        )
        if (stopped) return
        if (result.status !== "processing") {
          onResult(result)
          return
        }
        if (result.hint !== lastHint) {
          lastHint = result.hint
          onResult(result)
        }
        warned = false
      } catch (e) {
        if (stopped) return
        if (!warned) {
          warned = true
          toast.add({
            title: errorMessage(e, "无法获取转换进度，正在重试…"),
            type: "error",
          })
        }
      }
      timer = window.setTimeout(check, 2500)
    }
    timer = window.setTimeout(check, 1500)
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [id, onResult])
  return null
}

export function DocumentEditorPreview({
  id,
  name,
  status,
  hint,
  error,
  replaceButton,
  onResult,
}: {
  id: number
  name: string
  status?: CourseDocument["status"]
  hint?: string
  error?: string
  replaceButton: ReactNode
  onResult: (doc: CourseDocument) => void
}) {
  const [action, setAction] = useState<"download" | "retry">()
  const url = documentsURL + "/" + id
  async function run(type: "download" | "retry") {
    setAction(type)
    try {
      if (type === "retry") {
        onResult(
          await request<CourseDocument>(url + "/retry", { method: "POST" })
        )
      } else {
        const file = await requestDownload(url + "/source", 120000)
        const link = document.createElement("a")
        link.href = URL.createObjectURL(file)
        link.download = name
        link.click()
        setTimeout(() => URL.revokeObjectURL(link.href), 30000)
      }
    } catch (e) {
      toast.add({
        title: errorMessage(e, type === "download" ? "下载失败" : "重试失败"),
        type: "error",
      })
    } finally {
      setAction(undefined)
    }
  }
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2 rounded-md border px-3 py-2">
        <FileText
          className="size-4 shrink-0 text-muted-foreground"
          aria-hidden
        />
        <span className="min-w-0 flex-1 basis-36 truncate text-sm" title={name}>
          {name}
        </span>
        <div className="ml-auto flex gap-2">
          <Button
            type="button"
            variant="ghost"
            className="h-11 md:h-9"
            disabled={!!action}
            onClick={() => run("download")}
          >
            <Download data-icon="inline-start" />
            {action === "download" ? "正在下载…" : "下载原件"}
          </Button>
          {replaceButton}
        </div>
      </div>
      {status === "processing" ? (
        <p
          role="status"
          className="flex items-center justify-center gap-2 py-10 text-sm text-muted-foreground"
        >
          <LoaderCircle className="size-4 animate-spin" />
          {hint || "正在生成文档预览…"}
        </p>
      ) : status === "failed" ? (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-center gap-2 py-6 text-sm"
        >
          <span className="text-destructive">
            {error || "无法生成预览，请重试或更换文件。"}
          </span>
          <Button
            type="button"
            variant="outline"
            disabled={!!action}
            onClick={() => run("retry")}
          >
            {action === "retry" ? "正在重试…" : "重新处理"}
          </Button>
        </div>
      ) : (
        <CoursePDFAttachment source={url + "/pdf"} filename={name} editing />
      )}
    </div>
  )
}
