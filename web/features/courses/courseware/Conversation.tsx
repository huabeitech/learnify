import { useRef, useEffect, useLayoutEffect, useState } from "react"
import {
  ArrowUp,
  Square,
  Paperclip,
  X,
  FileText,
  LoaderCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { request } from "@/api/client"
import { cn } from "@/lib/utils"
import { base, busy, type RecordItem } from "./data"
import { Prompt, Reply, Process, CopyMessage } from "./Message"
import type { Draft } from "./Workbench"

type Props = {
  record?: RecordItem
  draft: Draft
  patch: (v: Partial<Draft>) => void
  lock: boolean
  run: (fn: () => Promise<void>) => Promise<void>
  open: (id: number, created?: boolean) => void
  reload: () => void
  stop: () => void
  revision: number
  view: (v: number) => void
  error: string
  loading: boolean
}
export function Conversation(props: Props) {
  const { record, lock, view, error, loading, reload } = props
  const list = useRef<HTMLDivElement>(null)
  const follow = useRef(true)
  const latest = useRef<HTMLDivElement>(null)
  const pending = record && busy(record)
  const welcome = !record && !loading
  const failed = record && ["failed", "cancelled"].includes(record.status)
  useEffect(() => {
    const el = list.current
    if (!el) return
    const observer = new ResizeObserver(() => {
      if (follow.current && el.clientHeight) el.scrollTop = el.scrollHeight
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [])
  useLayoutEffect(() => {
    const el = list.current
    if (!el || !follow.current || !el.clientHeight) return
    // Keep the beginning of a long answer in view when streaming ends.
    el.scrollTop = latest.current
      ? latest.current.offsetTop - 20
      : el.scrollHeight
    follow.current = el.scrollHeight - el.scrollTop - el.clientHeight < 64
  }, [
    record?.turns?.length,
    record?.activity,
    record?.partial,
    record?.activities?.length,
    record?.status,
    error,
  ])
  return (
    <div
      className={cn(
        "flex min-h-0 flex-1 flex-col",
        welcome && "justify-center overflow-y-auto pb-[8vh]"
      )}
    >
      {welcome ? (
        <h2 className="mb-5 px-4 text-center text-xl font-semibold @min-[600px]:mb-7 @min-[600px]:text-2xl">
          今天想制作什么课件？
        </h2>
      ) : (
        <div
          ref={list}
          className="relative min-h-0 flex-1 overflow-y-auto overscroll-contain"
          onScroll={(e) => {
            const el = e.currentTarget
            if (el.clientHeight)
              follow.current =
                el.scrollHeight - el.scrollTop - el.clientHeight < 64
          }}
        >
          <div className="mx-auto w-full max-w-3xl space-y-6 px-4 py-5 leading-relaxed">
            {loading && !error && (
              <p className="text-center text-muted-foreground">正在读取对话…</p>
            )}
            {record?.turns?.map((t, i, turns) => (
              <div
                className="space-y-3"
                key={t.id}
                ref={
                  !pending && !failed && i === turns.length - 1
                    ? latest
                    : undefined
                }
              >
                {t.prompt && <Prompt text={t.prompt} files={t.files} />}
                <Process
                  activities={t.activities?.filter((v) => v !== t.reply)}
                />
                <Reply text={t.reply} />
                <div className="-mt-1.5 flex items-center gap-1 text-xs text-muted-foreground">
                  <CopyMessage text={t.reply} />
                  {!record.legacy &&
                    (!!t.revision || record.draftId === t.id) && (
                      <Button
                        size="sm"
                        variant="ghost"
                        disabled={lock || pending}
                        onClick={() => view(t.revision)}
                      >
                        {t.revision ? "版本 " + t.revision : "预览草稿"}
                        {!!t.revision && t.revision === record.revision
                          ? " · 当前"
                          : ""}
                      </Button>
                    )}
                </div>
              </div>
            ))}
            {(pending || failed) && !record.legacy && (
              <div className="space-y-4" aria-live="polite">
                <Prompt text={record.prompt || ""} files={record.files} />
                <Process
                  activities={record.activities}
                  stage={pending ? record.activity : undefined}
                  partial={pending ? record.partial : undefined}
                />
                {failed && (
                  <p className="text-muted-foreground">
                    {record.status === "cancelled"
                      ? "已停止生成"
                      : record.activity}
                  </p>
                )}
              </div>
            )}
            {record?.legacy && (
              <p className="text-muted-foreground">
                这是旧版课件，仅可查看历史对话。已发布的课件可以继续使用。
              </p>
            )}
          </div>
        </div>
      )}
      <div className="mx-auto w-full max-w-3xl shrink-0 px-3 pb-3">
        {error && (
          <div role="alert" className="mb-2 text-sm text-destructive">
            {error}{" "}
            <Button size="sm" variant="ghost" onClick={reload}>
              刷新
            </Button>
          </div>
        )}
        {!record?.legacy && !loading && (
          <Composer
            {...props}
            submitted={() => {
              follow.current = true
            }}
          />
        )}
      </div>
    </div>
  )
}

function Composer({
  record,
  draft,
  patch,
  run,
  lock,
  open,
  reload,
  stop,
  revision,
  submitted,
}: Props & { submitted: () => void }) {
  const upload = useRef<HTMLInputElement>(null)
  const textarea = useRef<HTMLTextAreaElement>(null)
  useEffect(() => {
    if (window.matchMedia("(pointer: fine)").matches)
      textarea.current?.focus({ preventScroll: true })
  }, [])
  const [error, setError] = useState("")
  const { input, files } = draft
  const pending = record && busy(record)
  const sources = record?.sources || []
  const retained = draft.keep ?? sources.map((s) => s.id)
  const message = input.trim()
  const empty = !message && !files.length && !retained.length
  const change = (v: Partial<Draft>) => patch({ ...v, key: undefined })
  function add(incoming: File[]) {
    if (incoming.length + files.length + retained.length > 5)
      return setError("每次最多添加 5 份资料")
    if (incoming.some((f) => !f.size || f.size > 10 * 1024 * 1024))
      return setError("文件不能为空，每份最大 10 MiB")
    if (incoming.some((f) => !/\.(png|jpe?g|pdf|docx|txt)$/i.test(f.name)))
      return setError("仅支持 PNG、JPEG、PDF、DOCX、TXT")
    setError("")
    change({ files: [...files, ...incoming] })
  }
  function send() {
    if (lock || empty || pending) return
    submitted()
    textarea.current?.focus({ preventScroll: true })
    void run(async () => {
      const key = draft.key ?? crypto.randomUUID()
      patch({ key })
      const body = new FormData()
      files.forEach((f) => body.append("files", f))
      if (record?.turns?.length) {
        body.set(
          "message",
          JSON.stringify({
            key,
            revision: record.revision,
            turnId: record.turns.at(-1)?.id,
            baseRevision: revision,
            instruction: message || "请结合本轮附件继续",
          })
        )
        await request(
          base + "/" + record.id + "/chat",
          { method: "POST", body },
          120000
        )
      } else {
        body.set("key", key)
        body.set("prompt", message)
        if (record) {
          body.set("restart", String(record.id))
          retained.forEach((v) => body.append("keep", String(v)))
        }
        const row = await request<{ id: number }>(
          base,
          { method: "POST", body },
          120000
        )
        if (!record) {
          open(row.id, true)
          return
        }
      }
      setError("")
      change({ input: "", files: [], keep: undefined })
      reload()
    })
  }
  const items = [
    ...sources
      .filter((s) => retained.includes(s.id))
      .map((s) => ({
        name: s.name,
        remove: () => change({ keep: retained.filter((v) => v !== s.id) }),
      })),
    ...files.map((f, i) => ({
      name: f.name,
      remove: () => change({ files: files.filter((_, j) => i !== j) }),
    })),
  ]
  return (
    <div
      className="rounded-[16px] border border-input bg-background p-2 shadow-sm focus-within:border-ring"
      onDragOver={(e) => e.preventDefault()}
      onDrop={(e) => {
        e.preventDefault()
        if (!lock) add(Array.from(e.dataTransfer.files))
      }}
    >
      {error && (
        <p role="alert" className="px-2 py-1 text-xs text-destructive">
          {error}
        </p>
      )}
      <div className="max-h-24 space-y-1 overflow-auto">
        {items.map((item, i) => (
          <button
            key={i}
            disabled={lock}
            aria-label={"移除 " + item.name}
            className="flex w-full items-center gap-2 rounded-md bg-muted px-2 py-1.5 text-left text-xs"
            onClick={() => {
              setError("")
              item.remove()
            }}
          >
            <FileText className="size-4" />
            <span className="flex-1 truncate">{item.name}</span>
            <X className="size-3.5" />
          </button>
        ))}
      </div>
      <textarea
        ref={textarea}
        aria-label="课件需求"
        maxLength={3000}
        readOnly={lock}
        value={input}
        className="field-sizing-content max-h-[22vh] min-h-16 w-full resize-none px-2 py-1.5 text-base outline-none placeholder:text-muted-foreground md:text-sm"
        placeholder={
          pending
            ? "可以先写下一个要求…"
            : !record
              ? "描述你的想法，或粘贴、上传参考资料…"
              : revision && revision !== record.revision
                ? "询问、修改或恢复正在查看的 V" + revision + "…"
                : record.draftId && !revision
                  ? "继续讨论或调整这份草稿…"
                  : "继续对话，告诉我你的想法…"
        }
        onChange={(e) => change({ input: e.target.value })}
        onPaste={(e) => {
          const f = Array.from(e.clipboardData.files)
          if (f.length) {
            e.preventDefault()
            add(f)
          }
        }}
        onKeyDown={(e) => {
          if (
            e.key === "Enter" &&
            !e.shiftKey &&
            !e.nativeEvent.isComposing &&
            e.keyCode !== 229
          ) {
            e.preventDefault()
            send()
          }
        }}
      />
      <div className="flex items-center gap-1">
        <input
          type="file"
          hidden
          multiple
          ref={upload}
          accept=".txt,.pdf,.docx,.jpg,.jpeg,.png"
          onChange={(e) => {
            add(Array.from(e.target.files ?? []))
            e.target.value = ""
          }}
        />
        <Button
          size="icon"
          disabled={lock}
          className="size-8 rounded-full max-md:size-11"
          variant="ghost"
          aria-label="添加资料"
          title="添加 TXT、PDF、DOCX 或图片，每份最大 10 MiB"
          onClick={() => upload.current?.click()}
        >
          <Paperclip />
        </Button>
        <Button
          size="icon"
          className="ml-auto size-8 rounded-full max-md:size-11"
          disabled={lock || (!pending && empty)}
          aria-label={pending ? "停止生成" : "发送"}
          title={pending ? "停止生成" : "发送（Enter），换行（Shift + Enter）"}
          onClick={() => (pending ? stop() : send())}
        >
          {lock ? (
            <LoaderCircle className="animate-spin" />
          ) : pending ? (
            <Square className="fill-current" />
          ) : (
            <ArrowUp />
          )}
        </Button>
      </div>
    </div>
  )
}
