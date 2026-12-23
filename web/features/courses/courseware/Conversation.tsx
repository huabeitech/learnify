import { useEffect, useRef, useState } from "react"
import {
  ArrowUp,
  Paperclip,
  X,
  Sparkles,
  Square,
  LoaderCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { request } from "@/api/client"
import { base, busy, post, type Content, type RecordItem } from "./data"
import type { Draft } from "./Workbench"

const ideas = [
  [
    "探索地图",
    "为新员工制作一张可探索的园区地图，点击建筑办通行证、借设备、分类回收。完成任务后点亮地图并复盘。",
  ],
  [
    "参数实验",
    "做一个摄影实验室，调节光圈、快门和感光度，实时观察曝光变化，完成三种光线下的拍摄任务。",
  ],
  [
    "模拟操作",
    "模拟咖啡工作台，根据订单称豆、调整研磨、控制萃取，观察风味变化，根据反馈修正操作。",
  ],
]
export function Conversation({
  id,
  record,
  draft,
  patch,
  focus,
  choose,
  send,
  run,
  reload,
  open,
  versions,
  disabled,
  showVersion,
}: {
  id: number
  record?: RecordItem
  draft: Draft
  patch: (v: Partial<Draft>) => void
  focus: string
  choose: (v: string) => void
  send: (v: string) => Promise<void>
  run: (fn: () => Promise<void>) => Promise<void>
  reload: () => void
  open: (id: number, created: boolean) => void
  versions: boolean
  disabled: boolean
  showVersion: (rev: number, c: Content) => void
}) {
  const { input, files } = draft
  const [key, renew] = useState(() => crypto.randomUUID())
  const scroll = useRef<HTMLDivElement>(null)
  const editor = useRef<HTMLTextAreaElement>(null)
  const upload = useRef<HTMLInputElement>(null)
  const pending = record && busy(record)
  const prompt = input.trim()
  useEffect(() => {
    const el = scroll.current
    if (el && !versions) el.scrollTop = el.scrollHeight
  }, [record?.turns?.length, record?.activity, versions, pending])
  function change(values: Partial<Draft>) {
    patch(values)
    renew(crypto.randomUUID())
  }
  const blocked = disabled || (!prompt && !files.length)
  function submit() {
    if (blocked) return
    void run(async () => {
      if (id) {
        await send(prompt)
        change({ input: "" })
        return
      }
      if (
        files.length > 5 ||
        files.some((f) => !f.size || f.size > 10 * 1024 * 1024)
      )
        throw Error("最多 5 份非空资料，每份不超过 10 MiB")
      const body = new FormData()
      body.set("key", key)
      body.set(
        "settings",
        JSON.stringify({
          web: true,
          auto: true,
          title: (prompt || files[0].name).slice(0, 80),
          prompt: prompt || "根据上传资料制作培训课程",
          theme: "auto",
          minutes: 10,
          passing: 80,
          questions: 0,
          interactive: true,
          strict: !!files.length && draft.strict,
        })
      )
      files.forEach((f) => body.append("files", f))
      const r = await request<{ id: number }>(
        base,
        { method: "POST", body },
        120000
      )
      open(r.id, true)
    })
  }
  const composer = (
    <div className="rounded-2xl border bg-background p-3 shadow-sm focus-within:border-primary/60">
      {focus && (
        <button
          className="rounded mb-2 flex w-full items-center gap-1 bg-muted p-1 text-xs"
          onClick={() => choose("")}
        >
          <span className="truncate">已选元素 · {focus}</span>
          <X className="size-4 shrink-0" />
        </button>
      )}
      {files.map((f, i) => (
        <button
          key={i}
          className="rounded mb-1 flex w-full items-center gap-2 bg-muted p-2 text-left"
          onClick={() => change({ files: files.filter((_, j) => j !== i) })}
        >
          <span className="flex-1 truncate">{f.name}</span>
          <X className="size-4" />
        </button>
      ))}
      <textarea
        ref={editor}
        className="field-sizing-content max-h-44 min-h-16 w-full resize-none bg-transparent p-1 text-base outline-none md:text-sm"
        aria-label="课件需求"
        placeholder={
          id
            ? "描述修改，或先和 AI 讨论想法…"
            : "想教什么、给谁学？可以描述一个想让学员动手完成的任务…"
        }
        value={input}
        onChange={(e) => change({ input: e.target.value })}
        maxLength={id ? 1000 : 2000}
        onKeyDown={(e) => {
          if (
            e.key === "Enter" &&
            !e.shiftKey &&
            !e.nativeEvent.isComposing &&
            e.keyCode !== 229
          ) {
            e.preventDefault()
            submit()
          }
        }}
      />
      <div className="flex items-center gap-2">
        {!id && (
          <>
            <input
              type="file"
              accept=".docx,.pdf,.txt"
              multiple
              hidden
              ref={upload}
              onChange={(e) => {
                change({
                  files: [...files, ...Array.from(e.target.files ?? [])],
                })
                e.target.value = ""
              }}
            />
            <Button
              variant="ghost"
              size="sm"
              onClick={() => upload.current?.click()}
              title="PDF、DOCX、TXT"
            >
              <Paperclip />
              添加资料
            </Button>
            {!!files.length && (
              <label className="flex items-center gap-1 text-xs">
                <input
                  type="checkbox"
                  checked={!!draft.strict}
                  onChange={(e) => change({ strict: e.target.checked })}
                />
                仅依据资料
              </label>
            )}
          </>
        )}
        {pending ? (
          <Button
            className="ml-auto rounded-full"
            variant="secondary"
            onClick={() =>
              run(async () => {
                await post("/" + id + "/cancel", {})
                reload()
              })
            }
          >
            <Square />
            停止
          </Button>
        ) : (
          <Button
            size="icon"
            className="ml-auto rounded-full"
            disabled={blocked}
            aria-label="发送"
            onClick={submit}
          >
            <ArrowUp />
          </Button>
        )}
      </div>
    </div>
  )
  if (!id)
    return (
      <div className="flex flex-1 overflow-auto p-5">
        <div className="m-auto grid w-full max-w-xl min-w-0 gap-6">
          <h2 className="text-center text-2xl font-semibold">
            今天想做什么课件？
          </h2>
          {composer}
          <div className="flex flex-wrap justify-center gap-2">
            {ideas.map(([name, text]) => (
              <Button
                key={name}
                variant="outline"
                className="rounded-full"
                onClick={() => {
                  change({ input: text })
                  editor.current?.focus()
                }}
              >
                {name}
              </Button>
            ))}
          </div>
        </div>
      </div>
    )
  if (!record)
    return <div className="m-auto text-muted-foreground">正在读取对话…</div>
  if (versions)
    return (
      <div className="overflow-auto p-3">
        {Array.from(
          { length: record.revision },
          (_, i) => record.revision - i
        ).map((rev) => (
          <button
            key={rev}
            className="rounded-lg grid w-full gap-1 p-3 text-left hover:bg-muted"
            onClick={() =>
              run(async () =>
                showVersion(
                  rev,
                  await post<Content>("/" + id + "/snapshot", { revision: rev })
                )
              )
            }
          >
            <strong>
              版本 {rev} {rev === record.revision ? " · 当前" : ""}
            </strong>
            <span className="line-clamp-2 text-muted-foreground">
              {record.turns?.find((t) => t.revision === rev)?.reply}
            </span>
          </button>
        ))}
      </div>
    )
  const message = (text: string) =>
    text.startsWith("自动试学失败：") ? (
      <div className="text-xs text-muted-foreground">
        自动试学发现问题，已请求修复
      </div>
    ) : (
      <div className="rounded-2xl ml-auto w-fit max-w-[90%] rounded-br-sm bg-primary/10 px-4 py-3 whitespace-pre-wrap">
        {text}
      </div>
    )
  return (
    <>
      <div className="flex-1 overflow-auto" ref={scroll}>
        <div className="mx-auto grid max-w-2xl grid-cols-1 gap-5 p-5 leading-6 wrap-anywhere">
          {record.turns?.map((t, i) => (
            <div key={i} className="grid min-w-0 gap-4">
              {t.prompt && message(t.prompt)}
              <div className="flex gap-2">
                <Sparkles className="mt-1 size-4 shrink-0 text-primary" />
                <div className="whitespace-pre-wrap">{t.reply}</div>
              </div>
            </div>
          ))}
          {record.prompt && message(record.prompt)}
          {pending && (
            <div role="status">
              <LoaderCircle className="mr-2 inline size-4 animate-spin text-primary" />
              {record.activity || "正在准备"}
              <progress
                className="mt-3 block h-1 w-full accent-primary"
                value={record.progress}
                max={100}
              />
            </div>
          )}
          {["failed", "cancelled"].includes(record.status) && (
            <div className="grid justify-items-start gap-2">
              <span>{record.activity}</span>
              {record.status === "failed" ? (
                <Button
                  variant="outline"
                  disabled={disabled}
                  onClick={() =>
                    run(async () => {
                      await post("/" + id + "/retry", {})
                      reload()
                    })
                  }
                >
                  重新尝试
                </Button>
              ) : (
                !record.revision && (
                  <Button onClick={() => open(0, false)}>新建课件</Button>
                )
              )}
            </div>
          )}
        </div>
      </div>
      {!!record.revision && (
        <div className="mx-auto w-full max-w-2xl p-3">{composer}</div>
      )}
      {pending && !record.revision && (
        <Button
          className="m-4 self-center"
          variant="outline"
          onClick={() =>
            run(async () => {
              await post("/" + id + "/cancel", {})
              reload()
            })
          }
        >
          <Square />
          停止生成
        </Button>
      )}
    </>
  )
}
