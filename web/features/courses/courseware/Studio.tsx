import { useEffect, useRef, useState } from "react"
import {
  ChevronLeft,
  Download,
  Eye,
  History,
  Plus,
  Save,
  Sparkles,
} from "lucide-react"
import { request, requestDownload, errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { dialog } from "@/components/dialog"
import { cn } from "@/lib/utils"
import { packages, type ScormPackage } from "../api"
import {
  base,
  busy,
  kinds,
  post,
  quiz,
  type Content,
  type RecordItem,
} from "./data"
import { Generate } from "./Generate"
import { PageFields } from "./PageFields"

type Props = {
  title: string
  pkg?: ScormPackage
  disabled: boolean
  apply: (pkg: ScormPackage, graded: boolean) => void
}
export function CoursewareLauncher(props: Props) {
  const [mode, setMode] = useState<"new" | "history" | "edit">()
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button
        type="button"
        disabled={props.disabled}
        onClick={() => setMode("new")}
      >
        <Sparkles />
        AI 生成课件
      </Button>
      {props.pkg?.coursewareId && (
        <Button type="button" variant="outline" onClick={() => setMode("edit")}>
          编辑源课件
        </Button>
      )}
      <Button
        type="button"
        variant="ghost"
        disabled={props.disabled}
        onClick={() => setMode("history")}
      >
        <History />
        生成记录
      </Button>
      {mode && (
        <Studio {...props} mode={mode} close={() => setMode(undefined)} />
      )}
    </div>
  )
}
function Preview({
  id,
  content,
  index,
}: {
  id: number
  content: Content
  index: number
}) {
  const [html, setHtml] = useState("")
  const [error, setError] = useState("")
  useEffect(() => {
    const controller = new AbortController()
    const timer = setTimeout(() => {
      post<string>(
        "/" + id + "/preview",
        { content },
        "POST",
        controller.signal
      )
        .then((data) => {
          if (!controller.signal.aborted) {
            setHtml(data)
            setError("")
          }
        })
        .catch((e) => {
          if (!controller.signal.aborted)
            setError(errorMessage(e, "预览加载失败"))
        })
    }, 350)
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [content, id])
  if (error) return <p className="p-4 text-destructive">{error}</p>
  return html ? (
    <iframe
      key={index}
      name={String(index + 1)}
      title="课件实时预览"
      className="size-full rounded-md border-0 bg-white"
      sandbox="allow-scripts"
      srcDoc={html}
    />
  ) : (
    <p className="p-4">加载预览…</p>
  )
}
function Studio({
  title,
  pkg,
  apply,
  close,
  mode,
}: Props & { mode: string; close: () => void }) {
  const [history, setHistory] = useState<RecordItem[]>([])
  const [record, setRecord] = useState<RecordItem>()
  const [content, setContent] = useState<Content>()
  const [index, setIndex] = useState(-1)
  const [preview, setPreview] = useState(false)
  const [working, setWorking] = useState(false)
  const [error, setError] = useState("")
  const [dirty, setDirty] = useState(false)
  const [editing, setEditing] = useState(false)
  const lock = useRef(false)
  const initial = mode === "edit" ? pkg?.coursewareId : undefined
  const pending = record && busy(record)
  const edit =
    record && content && !pending && (editing || record.status === "ready")
  function run(fn: () => Promise<void>) {
    if (lock.current) return
    lock.current = true
    setWorking(true)
    setError("")
    void fn()
      .catch((e) => setError(errorMessage(e, "操作失败，请重试")))
      .finally(() => {
        lock.current = false
        setWorking(false)
      })
  }
  function setCurrentRow(row: RecordItem) {
    setRecord(row)
    setContent(row.content)
    setEditing(false)
    setDirty(false)
    setError("")
  }
  async function load(id: number) {
    const row = await request<RecordItem>(base + "/" + id, {})
    setCurrentRow(row)
  }
  useEffect(() => {
    let closed = false
    if (mode === "new") return
    const load = initial
      ? request<RecordItem>(base + "/" + initial, {}).then((row) => {
          if (!closed) setCurrentRow(row)
        })
      : request<RecordItem[]>(base, {}).then((rows) => {
          if (!closed) setHistory(rows)
        })
    load.catch((e) => {
      if (!closed) setError(errorMessage(e, "加载失败"))
    })
    return () => {
      closed = true
    }
  }, [mode, initial])
  const id = record?.id
  useEffect(() => {
    if (!pending || !id) return
    let closed = false
    let timer: ReturnType<typeof setTimeout>
    const poll = async () => {
      try {
        const row = await request<RecordItem>(base + "/" + id, {})
        if (closed) return
        if (!lock.current) setCurrentRow(row)
        if (!busy(row) && !lock.current) return
      } catch (e) {
        if (!closed) setError(errorMessage(e, "读取进度失败，稍后自动重试"))
      }
      if (!closed) timer = setTimeout(poll, 2000)
    }
    timer = setTimeout(poll, 1200)
    return () => {
      closed = true
      clearTimeout(timer)
    }
  }, [id, pending])
  function update(v: Partial<Content>) {
    setContent((c) => c && { ...c, ...v })
    setDirty(true)
    setError("")
  }
  async function save() {
    if (!record || !content) throw Error("没有可保存的课件")
    if (!dirty) return record.revision
    await post("/" + id, { revision: record.revision, content }, "PUT")
    const revision = record.revision + 1
    setRecord({
      ...record,
      revision,
      status: "ready",
      title: content.title,
      content,
    })
    setDirty(false)
    return revision
  }
  async function pack(download: boolean) {
    if (!content) return
    const revision = await save()
    let value = await post<ScormPackage>("/" + id + "/package", { revision })
    for (
      let n = 0;
      n < 90 && ["pending", "processing"].includes(value.status);
      n++
    ) {
      await new Promise((resolve) => setTimeout(resolve, 1000))
      value = await request<ScormPackage>(packages + "/" + value.id, {})
    }
    if (value.status !== "ready")
      throw Error(value.error || "课件仍在打包，请稍后重试")
    if (download) {
      const blob = await requestDownload(
        packages + "/" + value.id + "/source",
        90000
      )
      const a = document.createElement("a")
      a.href = URL.createObjectURL(blob)
      a.download = content.title + ".zip"
      a.click()
      setTimeout(() => URL.revokeObjectURL(a.href), 30000)
    } else {
      apply(value, content.pages.some(quiz))
      close()
    }
  }
  async function dismiss() {
    if (working) return
    if (preview) {
      setPreview(false)
      return
    }
    if (
      !dirty ||
      (await dialog.confirm({
        content: "关闭将丢失未保存的课件修改。",
        confirmText: "放弃修改",
        destructive: true,
      }))
    )
      close()
  }
  const row = record
  const titleText = edit
    ? preview
      ? "预览课件"
      : "编辑课件"
    : pending
      ? "正在生成课件"
      : row
        ? "生成记录"
        : mode === "new"
          ? "AI 生成课件"
          : "生成记录"
  return (
    <ProjectDialog
      key={edit ? "edit" : "home"}
      open
      backdropProps={nestedDialogBackdrop}
      title={titleText}
      size="lg"
      defaultFullscreen={!!edit}
      bodyScrollable={!edit}
      bodyClassName={edit ? "flex flex-col overflow-hidden" : ""}
      headerClassName="border-b"
      onOpenChange={(open) => {
        if (!open) void dismiss()
      }}
      footerClassName="flex-row flex-wrap items-center gap-2 p-3"
      footer={
        edit && row && content ? (
          <>
            {error && (
              <p className="mr-auto text-destructive" role="alert">
                {error}
              </p>
            )}
            {preview ? (
              <Button variant="outline" onClick={() => setPreview(false)}>
                <ChevronLeft />
                返回编辑
              </Button>
            ) : (
              <>
                {!error && (
                  <span className="mr-auto hidden text-xs text-muted-foreground sm:block">
                    {working
                      ? "正在处理…"
                      : dirty
                        ? "有未保存的修改"
                        : "已保存 · 版本 " + row.revision}
                  </span>
                )}
                <Button
                  variant="outline"
                  aria-label="保存课件"
                  disabled={working || !dirty}
                  onClick={() =>
                    run(async () => {
                      await save()
                    })
                  }
                >
                  <Save />
                  <span className="hidden md:inline">保存</span>
                </Button>
                <Button
                  variant="outline"
                  aria-label="预览课件"
                  disabled={working}
                  onClick={() => setPreview(true)}
                >
                  <Eye />
                  <span className="hidden md:inline">预览</span>
                </Button>
                <Button
                  variant="outline"
                  aria-label="下载 ZIP"
                  disabled={working}
                  onClick={() => run(() => pack(true))}
                >
                  <Download />
                  <span className="hidden md:inline">下载 ZIP</span>
                </Button>
              </>
            )}
            <Button disabled={working} onClick={() => run(() => pack(false))}>
              {working ? "处理中…" : "使用课件"}
            </Button>
          </>
        ) : undefined
      }
    >
      {error && !edit && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
      {!row && mode === "new" && (
        <Generate title={title} run={run} working={working} onCreated={load} />
      )}
      {!row && mode === "history" && (
        <div className="divide-y">
          {!history.length && !error && (
            <p className="py-10 text-center text-muted-foreground">
              暂无生成记录
            </p>
          )}
          {history.map((v) => (
            <button
              type="button"
              key={v.id}
              className="flex w-full items-center justify-between gap-4 rounded-md px-2 py-4 text-left hover:bg-muted"
              onClick={() => run(() => load(v.id))}
            >
              <span className="min-w-0">
                <b className="block truncate">{v.title}</b>
                <small className="text-muted-foreground">
                  {new Date(v.updatedAt).toLocaleString()}
                </small>
              </span>
              <span className="shrink-0 text-primary">
                {busy(v)
                  ? v.progress + "%"
                  : v.status === "ready"
                    ? "编辑"
                    : v.status === "cancelled"
                      ? "已取消"
                      : "生成失败"}
              </span>
            </button>
          ))}
          {!!history.length && history.length % 30 === 0 && (
            <Button
              variant="ghost"
              onClick={() =>
                run(async () => {
                  const more = await request<RecordItem[]>(
                    base + "?before=" + history.at(-1)?.id,
                    {}
                  )
                  if (!more.length) throw Error("已到最后一条")
                  setHistory([...history, ...more])
                })
              }
            >
              加载更多
            </Button>
          )}
        </div>
      )}
      {row && !edit && (
        <div className="grid gap-4 py-4">
          <b className="text-base">{row.title}</b>
          {pending && (
            <progress
              className="w-full accent-primary"
              max={100}
              value={row.progress}
            />
          )}
          <p role="status">
            {row.activity} {pending && row.progress + "%"}
          </p>
          {pending && (
            <p className="text-muted-foreground">
              关闭窗口后仍会继续生成，可从「生成记录」查看。
            </p>
          )}
          <div className="flex flex-wrap justify-end gap-2">
            {content && !pending && (
              <Button variant="outline" onClick={() => setEditing(true)}>
                返回原稿
              </Button>
            )}
            {pending && (
              <Button
                variant="outline"
                disabled={working}
                onClick={() =>
                  run(async () => {
                    await post("/" + id + "/cancel", {})
                    await load(row.id)
                  })
                }
              >
                取消生成
              </Button>
            )}
            {row.status === "failed" && (
              <Button
                disabled={working}
                onClick={() =>
                  run(async () => {
                    await post("/" + id + "/retry", {})
                    await load(row.id)
                  })
                }
              >
                重试
              </Button>
            )}
            <Button variant={pending ? "default" : "outline"} onClick={close}>
              {pending ? "后台运行" : "关闭"}
            </Button>
          </div>
        </div>
      )}
      {edit &&
        row &&
        content &&
        (preview ? (
          <Preview key="full" id={row.id} content={content} index={-1} />
        ) : (
          <div className="grid min-h-0 flex-1 grid-rows-[auto_minmax(0,1fr)] lg:grid-cols-[205px_minmax(0,1fr)_320px] lg:grid-rows-1">
            <nav
              className="flex min-w-0 gap-1 overflow-auto border-b p-2 lg:flex-col lg:border-r lg:border-b-0"
              aria-label="课件页面"
            >
              {[
                "封面",
                ...content.pages.map((p) => p.title || kinds[p.kind]),
              ].map((v, i) => (
                <button
                  type="button"
                  disabled={working}
                  key={i}
                  onClick={() => setIndex(i - 1)}
                  className={cn(
                    "flex min-h-10 shrink-0 items-center gap-2 rounded-md px-3 text-left hover:bg-muted",
                    i === index + 1 &&
                      "bg-primary text-primary-foreground hover:bg-primary"
                  )}
                >
                  <span className="text-xs tabular-nums">
                    {String(i).padStart(2, "0")}
                  </span>
                  <span className="max-w-40 truncate">{v}</span>
                </button>
              ))}
              <Button
                variant="ghost"
                disabled={working || content.pages.length >= 40}
                onClick={() => {
                  const pages = [...content.pages]
                  pages.splice(index + 1, 0, {
                    kind: "article",
                    id: crypto.randomUUID(),
                    text: "",
                    title: "",
                    items: [],
                  })
                  update({ pages })
                  setIndex(index + 1)
                }}
              >
                <Plus />
                添加页面
              </Button>
            </nav>
            <div className="min-h-0 min-w-0 overflow-auto lg:col-span-2 lg:grid lg:grid-cols-[minmax(0,1fr)_320px]">
              <div className="h-[45dvh] min-h-64 bg-muted p-2 lg:h-full lg:p-4">
                <Preview id={row.id} index={index} content={content} />
              </div>
              <fieldset
                disabled={working}
                className="grid min-w-0 content-start gap-4 overflow-auto p-4 lg:border-l"
              >
                <PageFields
                  key={content.pages[index]?.id ?? "cover"}
                  content={content}
                  index={index}
                  update={update}
                  upload={(f) =>
                    run(async () => {
                      const ref = await request<string>(
                        base + "/" + id + "/image",
                        { method: "POST", body: f },
                        60000
                      )
                      if (index < 0) update({ cover: ref })
                      else
                        update({
                          pages: content.pages.map((v, i) =>
                            i === index ? { ...v, image: ref } : v
                          ),
                        })
                    })
                  }
                  rewrite={(instruction) =>
                    run(async () => {
                      const revision = await save()
                      await post("/" + id + "/rewrite", {
                        revision,
                        instruction,
                        page: content.pages[index].id,
                        key: crypto.randomUUID(),
                      })
                      await load(row.id)
                    })
                  }
                  remove={async () => {
                    if (
                      await dialog.confirm({
                        content: "确认删除当前页？",
                        destructive: true,
                      })
                    ) {
                      update({
                        pages: content.pages.filter((_, i) => index !== i),
                      })
                      setIndex(index - 1)
                    }
                  }}
                  move={(d) => {
                    const pages = [...content.pages]
                    const [moved] = pages.splice(index, 1)
                    pages.splice(index + d, 0, moved)
                    update({ pages })
                    setIndex(index + d)
                  }}
                />
              </fieldset>
            </div>
          </div>
        ))}
    </ProjectDialog>
  )
}
