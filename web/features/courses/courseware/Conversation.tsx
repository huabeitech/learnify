import { useRef, useEffect, useState } from "react"
import {
  ArrowUp,
  Square,
  Paperclip,
  X,
  FileText,
  MessageCircleQuestion,
  LoaderCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { request } from "@/api/client"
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
  control: (action: string) => void
  view: (v: number) => void
  error: string
  loading: boolean
}
export function Conversation(props: Props) {
  const { record, lock, patch, view, error, control, loading, reload } = props
  const list = useRef<HTMLDivElement>(null)
  const follow = useRef(true)
  const pending = record && busy(record)
  const proposal = record?.proposal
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
  useEffect(() => {
    if (list.current && follow.current)
      list.current.scrollTop = list.current.scrollHeight
  }, [
    record?.turns?.length,
    record?.activity,
    record?.partial,
    record?.activities?.length,
    proposal?.id,
    error,
  ])
  return (
    <>
      <div
        ref={list}
        className="min-h-0 flex-1 space-y-6 overflow-y-auto overscroll-contain px-4 py-5 leading-relaxed"
        onScroll={(e) => {
          const el = e.currentTarget
          if (el.clientHeight)
            follow.current =
              el.scrollHeight - el.scrollTop - el.clientHeight < 64
        }}
      >
        {loading && !error && (
          <p className="text-center text-muted-foreground">正在读取对话…</p>
        )}
        {!record && !loading && (
          <div className="grid h-full content-center gap-2 px-3 pb-6 text-center">
            <h2 className="text-lg font-semibold">想做一份什么课件？</h2>
            <p className="text-sm text-muted-foreground">
              告诉我主题、学员和你的想法，
              <br />
              也可以直接上传参考资料。
            </p>
          </div>
        )}
        {record?.turns?.map((t, i) => (
          <div className="space-y-3" key={i}>
            {t.prompt && <Prompt text={t.prompt} files={t.files} />}
            <Process activities={t.activities?.filter((v) => v !== t.reply)} />
            <Reply text={t.reply} />
            <div className="-mt-1.5 flex items-center gap-1 text-xs text-muted-foreground">
              <CopyMessage text={t.reply} />
              {!!t.revision && !record.legacy && (
                <Button
                  size="sm"
                  variant="ghost"
                  disabled={lock || pending || !!proposal}
                  onClick={() => view(t.revision)}
                >
                  版本 {t.revision}
                  {t.revision === record.revision ? " · 当前" : ""}
                </Button>
              )}
            </div>
          </div>
        ))}
        {proposal && (
          <div className="space-y-3">
            <Prompt text={proposal.prompt} files={proposal.files} />
            <Process
              activities={proposal.activities?.filter(
                (v) => v !== proposal.reply
              )}
            />
            <Reply text={proposal.reply} />
          </div>
        )}
        {(pending || failed) && !record.legacy && (
          <div className="space-y-4" aria-live="polite">
            <Prompt text={record.prompt || ""} files={record.files} />
            <Process
              activities={record.activities}
              stage={pending ? record.activity : undefined}
              partial={pending ? record.partial : undefined}
            />
            {failed && (
              <div className="space-y-1">
                <p className="text-muted-foreground">
                  {record.status === "cancelled"
                    ? "已停止生成"
                    : record.activity}
                </p>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={lock}
                  onClick={() =>
                    patch({
                      input: record.prompt,
                      ask: record.ask,
                      key: undefined,
                    })
                  }
                >
                  重新编辑
                </Button>
                {record.retryable && (
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={lock}
                    onClick={() => control("retry")}
                  >
                    重试
                  </Button>
                )}
              </div>
            )}
          </div>
        )}
        {record?.legacy && (
          <p className="text-muted-foreground">
            这是旧版课件，仅可查看历史对话。已发布的课件可以继续使用。
          </p>
        )}
      </div>
      {error && (
        <div role="alert" className="mx-4 mb-2 text-sm text-destructive">
          {error}{" "}
          <Button size="sm" variant="ghost" onClick={reload}>
            刷新
          </Button>
        </div>
      )}
      {record?.legacy ? (
        <Button variant="outline" className="m-4" onClick={() => props.open(0)}>
          开始新对话
        </Button>
      ) : proposal ? (
        <div className="mx-4 mb-4 rounded-md border p-3 text-sm text-muted-foreground">
          请先在预览中确认本次修改。
          <Button
            variant="link"
            className="ml-1 h-auto p-0 @min-[800px]:hidden"
            onClick={() => view(record.revision)}
          >
            查看预览
          </Button>
        </div>
      ) : (
        !loading && (
          <Composer
            {...props}
            submitted={() => {
              follow.current = true
            }}
          />
        )
      )}
    </>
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
  control,
  submitted,
}: Props & { submitted: () => void }) {
  const upload = useRef<HTMLInputElement>(null)
  const [error, setError] = useState("")
  const { input, files, ask } = draft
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
    void run(async () => {
      const key = draft.key ?? crypto.randomUUID()
      patch({ key })
      const body = new FormData()
      files.forEach((f) => body.append("files", f))
      if (record?.revision) {
        body.set(
          "message",
          JSON.stringify({
            key,
            revision: record.revision,
            instruction:
              message || (ask ? "请分析本轮附件" : "请根据本轮附件修改课件"),
            ask,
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
      change({ input: "", files: [], ask: false, keep: undefined })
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
      className="mx-3 mt-1 mb-3 shrink-0 rounded-[16px] border border-input bg-background p-2 shadow-xs focus-within:border-ring"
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
        aria-label="课件需求"
        maxLength={3000}
        disabled={lock}
        value={input}
        className="field-sizing-content max-h-[22vh] min-h-16 w-full resize-none px-2 py-1.5 text-base outline-none placeholder:text-muted-foreground md:text-sm"
        placeholder={
          pending
            ? "可以先写下一个要求…"
            : record?.revision
              ? ask
                ? "询问这份课件的内容…"
                : "描述想调整的内容或样式…"
              : "描述需求，或粘贴、上传资料…"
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
        {!!record?.revision && (
          <Button
            size="sm"
            className="rounded-full text-xs max-md:min-h-11"
            disabled={lock}
            aria-pressed={!!ask}
            variant={ask ? "secondary" : "ghost"}
            title="只回答问题，不更改课件"
            onClick={() => change({ ask: !ask })}
          >
            <MessageCircleQuestion />
            {ask ? "仅提问中" : "仅提问"}
          </Button>
        )}
        <Button
          size="icon"
          className="ml-auto size-8 rounded-full max-md:size-11"
          disabled={lock || (!pending && empty)}
          aria-label={pending ? "停止生成" : "发送"}
          title={pending ? "停止生成" : "发送（Enter），换行（Shift + Enter）"}
          onClick={() => (pending ? control("cancel") : send())}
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
