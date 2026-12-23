import { Prompt, Reference, Reply, CopyMessage } from "./Message"
import { Pencil, RefreshCw, BookOpen, ChevronRight, Quote } from "lucide-react"
import { useEffect, useLayoutEffect, useRef, useState } from "react"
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
import { ThemePicker } from "./ThemePicker"
import type { Draft } from "./Workbench"

const ideas = [
  [
    "入职安全",
    "制作新员工入职安全培训。先找办公室里的隐患，再识别可疑邮件、接待临时访客、完成离岗检查。",
  ],
  [
    "客户沟通",
    "新客服的售后沟通实训，用情境对话和对比辨析学习倾听，再按顺序处理工单。",
  ],
  [
    "垃圾分类",
    "以办公室垃圾分类为主题，设计分类投放、常见误区翻卡和物品配对练习。",
  ],
  ["参数实验", "用滑块模拟设置一场会议的时间预算，再对会议准备流程进行排序。"],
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
  send: (v: string, reference?: string, files?: File[]) => Promise<void>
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
  const saved = useRef(draft.scroll)
  const follow = useRef(true)
  useLayoutEffect(() => {
    const el = scroll.current
    if (!el || versions) return
    if (saved.current !== undefined) {
      el.scrollTop = saved.current
      saved.current = undefined
    } else if (follow.current) el.scrollTop = el.scrollHeight
  }, [
    record?.turns?.length,
    record?.activity,
    record?.partial,
    record?.revision,
    versions,
    pending,
  ])
  function change(values: Partial<Draft>) {
    patch(values)
    renew(crypto.randomUUID())
  }
  const [fileError, setFileError] = useState("")
  function add(incoming: File[]) {
    const next = [...files, ...incoming]
    if (next.length > 5) return setFileError("每次最多添加 5 份资料")
    if (incoming.some((f) => !f.size || f.size > 10 * 1024 * 1024))
      return setFileError("文件不能为空，每份最大 10 MiB")
    if (incoming.some((f) => !/\.(png|jpe?g|pdf|docx|txt)$/i.test(f.name)))
      return setFileError("仅支持 PNG、JPEG、PDF、DOCX、TXT")
    setFileError("")
    change({ files: next })
  }
  const blocked = disabled || (!prompt && !files.length)
  function submit() {
    if (blocked) return
    follow.current = true
    void run(async () => {
      if (id) {
        await send(prompt || "请根据本轮附件修改课件", focus, files)
        change({ input: "", files: [] })
        setFileError("")
        return
      }
      const body = new FormData()
      body.set("key", key)
      body.set(
        "settings",
        JSON.stringify({
          title: (prompt || files[0].name).slice(0, 80),
          prompt: prompt || "根据上传资料制作培训课程",
          strict: !!files.length && draft.strict,
          theme: draft.theme,
          images: draft.images ?? true,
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
    <div className="rounded-md border bg-background p-3 shadow-sm focus-within:border-primary/60">
      {focus && <Reference text={focus} remove={() => choose("")} />}
      {fileError && (
        <div role="alert" className="mb-2 text-xs text-destructive">
          {fileError}
        </div>
      )}
      <div className="max-h-36 overflow-auto">
        {files.map((f, i) => (
          <button
            key={i}
            className="mb-1 flex w-full items-center gap-2 rounded-sm bg-muted p-2 text-left"
            aria-label={"移除 " + f.name}
            onClick={() => {
              setFileError("")
              change({ files: files.filter((_, j) => j !== i) })
            }}
          >
            {/\.(png|jpe?g)$/i.test(f.name) ? (
              <Thumbnail file={f} />
            ) : (
              <Paperclip className="size-4" />
            )}
            <span className="flex-1 truncate">{f.name}</span>
            <X className="size-4" />
          </button>
        ))}
      </div>
      <textarea
        onPaste={(e) => {
          const incoming = Array.from(e.clipboardData.files)
          if (!incoming.length) return
          e.preventDefault()
          add(incoming)
        }}
        ref={editor}
        className="field-sizing-content max-h-44 min-h-16 w-full resize-none bg-transparent p-1 text-base outline-none md:text-sm"
        aria-label="课件需求"
        placeholder={
          pending
            ? "可以先写下一个要求，完成后发送…"
            : id
              ? "描述修改，或粘贴图片、文件…"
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
        <>
          <input
            type="file"
            accept=".png,.jpg,.jpeg,.docx,.pdf,.txt"
            multiple
            hidden
            ref={upload}
            onChange={(e) => {
              add(Array.from(e.target.files ?? []))
              e.target.value = ""
            }}
          />
          <Button
            variant="ghost"
            size="sm"
            onClick={() => upload.current?.click()}
            title="可粘贴或选择 PNG、JPEG、PDF、DOCX、TXT"
          >
            <Paperclip />
            添加资料
          </Button>
          {!id && !!files.length && (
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
        {pending ? (
          <Button
            className="ml-auto rounded-sm"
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
            className="ml-auto rounded-sm"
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
          <div className="grid gap-3">
            {composer}
            <ThemePicker
              value={draft.theme}
              onChange={(theme) => change({ theme })}
            />
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={draft.images ?? true}
                onChange={(e) => change({ images: e.target.checked })}
              />
              AI 生成插画
              <span className="text-xs text-muted-foreground">
                最多 3 张，失败时使用内置素材
              </span>
            </label>
          </div>
          <div className="flex flex-wrap justify-center gap-2">
            {ideas.map(([name, text]) => (
              <Button
                key={name}
                variant="outline"
                className="rounded-sm"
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
        {record.turns
          ?.filter((t) => t.revision > 0)
          .reverse()
          .map(({ revision: rev, createdAt, reply }) => (
            <button
              key={rev}
              className="grid w-full gap-1 rounded-md p-3 text-left hover:bg-muted"
              onClick={() => preview(rev)}
            >
              <strong>
                版本 {rev} {rev === record.revision ? " · 当前" : ""}
              </strong>
              <time className="text-xs text-muted-foreground">
                {new Date(createdAt).toLocaleString("zh-CN")}
              </time>
              <span className="line-clamp-2 text-muted-foreground">
                {reply}
              </span>
            </button>
          ))}
      </div>
    )
  function preview(rev: number) {
    void run(async () =>
      showVersion(
        rev,
        await post<Content>("/" + id + "/snapshot", { revision: rev })
      )
    )
  }
  return (
    <>
      <div
        className="min-h-0 flex-1 overflow-auto"
        ref={scroll}
        onScroll={(e) => {
          const el = e.currentTarget
          follow.current = el.scrollHeight - el.clientHeight - el.scrollTop < 45
          patch({ scroll: follow.current ? undefined : el.scrollTop })
        }}
      >
        <div className="mx-auto grid max-w-2xl grid-cols-1 gap-5 p-4 leading-6 wrap-anywhere">
          {record.turns?.map((t, i) => (
            <div key={i} className="grid min-w-0 grid-cols-1 gap-3">
              {t.prompt && (
                <div className="min-w-0">
                  <Prompt text={t.prompt} focus={t.focus} files={t.files} />
                  <div className="mt-1 flex justify-end text-muted-foreground">
                    <CopyMessage text={t.prompt} />
                    <Button
                      variant="ghost"
                      size="icon"
                      className="size-7"
                      aria-label="编辑后重新发送"
                      title="编辑后重新发送"
                      disabled={disabled}
                      onClick={() => {
                        change({ input: t.prompt })
                        choose(t.focus ?? "")
                        editor.current?.focus()
                      }}
                    >
                      <Pencil />
                    </Button>
                  </div>
                </div>
              )}
              <div className="flex min-w-0 gap-2.5">
                <Sparkles className="mt-1 size-4 shrink-0 text-primary" />
                <div className="min-w-0 flex-1">
                  <Reply text={t.reply} />
                  {t.revision > 0 &&
                    t.revision === record.revision &&
                    record.content?.verification && (
                      <VerificationReport
                        report={record.content.verification}
                      />
                    )}
                  {!!t.revision && (
                    <button
                      className="mt-3 flex w-full items-center gap-2 rounded-md border px-3 py-2.5 text-left hover:bg-muted disabled:opacity-60"
                      disabled={disabled}
                      onClick={() => preview(t.revision)}
                    >
                      <BookOpen className="size-4 shrink-0 text-primary" />
                      <span className="flex-1 text-sm font-medium">
                        版本 {t.revision}
                        {t.revision === record.revision ? " · 当前" : ""}
                      </span>
                      <span className="text-xs text-muted-foreground">
                        {new Date(t.createdAt).toLocaleString("zh-CN", {
                          month: "numeric",
                          day: "numeric",
                          hour: "2-digit",
                          minute: "2-digit",
                        })}
                      </span>
                      <ChevronRight className="size-4" />
                    </button>
                  )}
                  <div className="mt-1 flex items-center text-muted-foreground">
                    <CopyMessage text={t.reply} />
                    {t.prompt && (
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-7"
                        disabled={disabled}
                        aria-label="重新生成"
                        title="按这条要求重新生成"
                        onClick={() => run(() => send(t.prompt, t.focus ?? ""))}
                      >
                        <RefreshCw />
                      </Button>
                    )}
                    {!!t.revision && (
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-7"
                        disabled={disabled}
                        aria-label="引用这个版本"
                        title="引用这个版本的说明"
                        onClick={() => {
                          choose(
                            "版本 " + t.revision + " · " + t.reply.slice(0, 500)
                          )
                          editor.current?.focus()
                        }}
                      >
                        <Quote />
                      </Button>
                    )}
                  </div>
                </div>
              </div>
            </div>
          ))}
          {record.prompt && (
            <Prompt
              text={record.prompt}
              focus={record.focus}
              files={record.files}
            />
          )}
          {pending && record.partial && <Reply text={record.partial} />}
          {pending && (
            <details className="rounded-md border p-3 text-xs text-muted-foreground">
              <summary className="cursor-pointer list-none">
                <span
                  role="status"
                  className="flex items-center gap-2 text-foreground"
                >
                  <LoaderCircle className="size-4 shrink-0 animate-spin text-primary" />
                  <span className="flex-1">
                    {record.activity.split(" · ")[0] || "正在准备"}
                  </span>
                  {record.progress}%{" "}
                  <ChevronRight className="size-3.5 in-[[open]]:rotate-90" />
                </span>
                <span className="mt-2 block h-1 overflow-hidden rounded-xs bg-muted">
                  <span
                    className="block h-full bg-primary transition-all"
                    style={{ width: record.progress + "%" }}
                  />
                </span>
              </summary>
              <p className="mt-2 leading-5">
                {record.activity.includes(" · ")
                  ? record.activity.split(" · ").slice(1).join(" · ")
                  : record.revision
                    ? "处理当前指令时仍可操作上个版本，完成后自动刷新预览。"
                    : "初稿生成后会自动显示预览，并在电脑和手机宽度下试学。"}
              </p>
            </details>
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
      {(!!record.revision || pending) && (
        <div className="mx-auto w-full max-w-2xl p-3">{composer}</div>
      )}
    </>
  )
}

function Thumbnail({ file }: { file: File }) {
  const ref = useRef<HTMLSpanElement>(null)
  useEffect(() => {
    const src = URL.createObjectURL(file)
    if (ref.current) ref.current.style.backgroundImage = "url(" + src + ")"
    return () => URL.revokeObjectURL(src)
  }, [file])
  return (
    <span
      aria-hidden
      ref={ref}
      className="size-10 shrink-0 rounded-sm bg-contain bg-center bg-no-repeat"
    />
  )
}

function VerificationReport({
  report,
}: {
  report: NonNullable<Content["verification"]>
}) {
  const repairs = report.repairs ?? []
  return (
    <details
      onToggle={(event) => {
        const panel = event.currentTarget
        if (panel.open) panel.scrollIntoView({ block: "nearest" })
      }}
      className="mt-3 scroll-m-3 rounded-md bg-muted/60 text-xs leading-5 text-muted-foreground"
    >
      <summary className="cursor-pointer rounded-md px-3 py-2 text-foreground focus-visible:ring-2 focus-visible:ring-ring">
        验证报告 · 双端通过
        {repairs.length > 0 && ` · 自动修复 ${repairs.length} 次`}
      </summary>
      <div className="grid gap-2 px-3 pb-3">
        <p>{report.goal}</p>
        <p>
          手机和桌面各完成 {report.steps} 步。
          {report.branches > 0
            ? `另执行 ${report.branches} 次分支操作。`
            : "未发现可供试操作的其他控件。"}
          已在模拟学习环境核对 SCORM 成绩、完成状态和断点续学。
        </p>
        <p>{report.visual}</p>
        {repairs.length > 0 && (
          <ol className="list-inside list-decimal">
            {repairs.map((v, i) => (
              <li key={i}>{v}</li>
            ))}
          </ol>
        )}
      </div>
    </details>
  )
}
