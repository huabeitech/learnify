"use client"

import { Permission } from "@/src/generated/permissions"

import {
  AgentActivity,
  useActivity,
  draftStep,
  LiveDraft,
} from "@/components/agent-activity"
import { useEffect, useLayoutEffect, useRef, useState } from "react"
import {
  ArrowUp,
  History,
  SquarePen,
  BookOpen,
  Paperclip,
  Clipboard,
  Square,
  Undo2,
  Settings2,
  Plus,
  X,
  FileText,
  Pencil,
  FilePenLine,
} from "lucide-react"
import { errorMessage, request } from "@/api/client"
import { useDashboardAccount } from "@/components/dashboard-account"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { DashboardContent } from "@/components/dashboard-content"
import { SplitPanel } from "@/components/split-panel"
import { Button } from "@/components/ui/button"
import { Textarea } from "@/components/ui/textarea"
import { Input } from "@/components/ui/input"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { toast } from "@/components/ui/toast"
import { cn } from "@/lib/utils"
import { useChatScroll } from "@/hooks/use-chat-scroll"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  Prompt,
  Reply,
  ReplySummary,
  CopyMessage,
} from "@/features/courses/courseware/Message"
import { EditQuestion } from "../questions"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { write, training, type KnowledgePoint } from "../api"
import { base, Item, Studio, labels, Targets } from "./types"
import { Chapters, Publish, Records, Settings } from "./Forms"
import { Paper } from "./Paper"

export function PaperStudioButton({ reload }: { reload: () => void }) {
  const [open, set] = useState(false)
  return (
    <>
      <Button variant="outline" onClick={() => set(true)}>
        <FilePenLine />
        AI 出题
      </Button>
      {open && (
        <QuestionStudio paperDialog={{ reload, close: () => set(false) }} />
      )}
    </>
  )
}

type Attachment = { name: string; file?: File; chapter?: number }
export function QuestionStudio({
  paperDialog,
}: {
  paperDialog?: { reload: () => void; close: () => void }
}) {
  const paper = !!paperDialog
  const { profile } = useDashboardAccount()
  const [id, open] = useState(0),
    [reading, read] = useState(0),
    [modal, setModal] = useState(""),
    [editing, edit] = useState<Item>(),
    [preview, show] = useState(false),
    [wide, expand] = useState(false),
    [focus, setFocus] = useState(""),
    [selected, select] = useState(""),
    [busy, setBusy] = useState(false),
    [error, fail] = useState("")
  const [targets, setTargets] = useState<Targets>()
  const [text, setText] = useState(""),
    [attachments, attach] = useState<Attachment[]>([]),
    [key, renew] = useState(() => crypto.randomUUID())
  const upload = useRef<HTMLInputElement>(null),
    input = useRef<HTMLTextAreaElement>(null)
  const { list: chat, onScroll, resume, scrollToLatest } = useChatScroll()
  const {
    data,
    loading,
    error: loadError,
    reload: refresh,
  } = useResource<Studio>(
    id ? base + "/" + id + (reading ? "?revision=" + reading : "") : ""
  )
  const knowledge = useResource<KnowledgePoint[]>(
    editing ? training + "/knowledge-points" : ""
  )
  const question = editing && data?.editable?.[data.items.indexOf(editing)]
  const matches = knowledge.data?.filter(
    (point) => point.name === editing?.topic
  )
  const suggested =
    question && question.knowledgePointIds == null && matches?.length !== 1
      ? editing?.topic
      : undefined
  const running = data?.status === "generating",
    published = data?.status === "published",
    locked =
      busy || running || published || !!reading || (!!id && (!data || loading))
  const feed = useActivity(
    data && !reading ? base + "/" + id : "",
    running,
    refresh
  )
  const live = running ? draftStep(feed) : undefined
  const idx = data?.items.findIndex((q) => q.key === focus) ?? -1
  const turns = data?.turns
  const versions = turns?.filter((t) => t.revision).reverse() ?? []
  useEffect(() => {
    if (running && !loading && !loadError) {
      const t = setTimeout(refresh, 6000)
      return () => clearTimeout(t)
    }
  }, [loading, running, refresh, loadError])
  useLayoutEffect(() => {
    if (!data?.id) return
    resume()
    scrollToLatest()
  }, [resume, scrollToLatest, data?.id, turns?.length, running])
  useLayoutEffect(() => {
    if (running) scrollToLatest()
  }, [running, scrollToLatest, feed?.events.length])
  function dialog(name = "") {
    fail("")
    setModal(name)
  }
  function reset(next: number) {
    open(next)
    read(0)
    select("")
    setFocus("")
    show(false)
    expand(false)
    dialog()
    setText("")
    setTargets(undefined)
    attach([])
    renew(crypto.randomUUID())
  }
  async function run(work: () => Promise<void>) {
    if (busy) return
    setBusy(true)
    fail("")
    try {
      await work()
    } catch (e) {
      fail(errorMessage(e, "操作失败，请重试"))
    } finally {
      setBusy(false)
    }
  }
  function change(op: string, values: object = {}) {
    return run(async () => {
      await write(base + "/" + id + "/" + op, {
        revision: data?.revision,
        ...values,
      })
      if (op === "publish") {
        paperDialog?.reload()
        toast.add({ title: "试题已入库", type: "success" })
      }
      dialog()
      read(0)
      refresh()
    })
  }
  function send() {
    if (locked) return
    if (!text.trim() && !attachments.length) {
      fail("请描述出题要求，或添加参考资料")
      input.current?.focus()
      return
    }
    const form = new FormData()
    form.set(
      "message",
      JSON.stringify({
        id,
        key,
        prompt: text.trim(),
        counts: targets?.counts,
        total: targets?.total,
        focus,
        revision: data?.revision ?? 0,
        chapters: attachments.flatMap((a) => (a.chapter ? [a.chapter] : [])),
      })
    )
    for (const a of attachments) if (a.file) form.append("files", a.file)
    void run(async () => {
      const res = await request<{ id: number }>(
        base,
        { method: "POST", body: form },
        90000
      )
      setText("")
      setTargets(undefined)
      attach([])
      renew(crypto.randomUUID())
      setFocus("")
      open(res.id)
      refresh()
    })
  }
  function add(files: Attachment[]) {
    if (
      files.length + attachments.length + (data?.sources?.length ?? 0) > 5 ||
      files.some((a) => a.file && a.file.size > 10 * 1024 * 1024)
    ) {
      fail("最多 5 份资料，单份不超过 10 MiB")
      return
    }
    attach([...attachments, ...files])
    renew(crypto.randomUUID())
    dialog()
  }
  function locate(k: string) {
    select(k)
    show(true)
    requestAnimationFrame(() =>
      document
        .getElementById("studio-" + k)
        ?.scrollIntoView({ block: "center" })
    )
  }
  function restore(n: number) {
    return change("edit", { restore: n })
  }
  function ask(k: string) {
    setFocus(k)
    select(k)
    show(false)
    expand(false)
    renew(crypto.randomUUID())
    requestAnimationFrame(() => input.current?.focus())
  }
  const selection = data?.items[idx]
  const left = (
    <section className="flex h-full min-h-0 min-w-0 flex-col">
      <div className="flex h-12 shrink-0 items-center gap-1 border-b px-3">
        <h2 className="mr-auto text-sm font-medium">对话</h2>
        <Button
          variant="ghost"
          size="sm"
          disabled={busy}
          onClick={() => dialog("出题记录")}
        >
          <History />
          出题记录
        </Button>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="新对话"
          disabled={busy}
          onClick={() => reset(0)}
        >
          <SquarePen />
        </Button>
      </div>
      <div
        ref={chat}
        onScroll={onScroll}
        className="min-h-0 flex-1 space-y-5 overflow-auto px-5 py-4 leading-6"
      >
        {!id && (
          <div className="mt-12 space-y-4">
            <h2 className="text-lg font-semibold">想出一份什么样的试卷？</h2>
            <p className="text-muted-foreground">
              描述考查内容，或添加资料。生成后可以继续对话修改。
            </p>
            {[
              "给新员工出一份客户沟通测试，五种题型各 1 道，共 100 分。",
              "请围绕 Go 语言并发编程，出 5 道单选和 2 道问答题。",
            ].map((t) => (
              <Button
                key={t}
                variant="outline"
                className="h-auto w-full justify-start p-3 text-left leading-6 whitespace-normal"
                onClick={() => {
                  setText(t)
                  renew(crypto.randomUUID())
                  input.current?.focus()
                }}
              >
                {t}
              </Button>
            ))}
          </div>
        )}
        {turns?.map((t, i) => (
          <div key={i} className="space-y-3">
            {(t.prompt || t.files) && (
              <Prompt
                text={t.prompt}
                files={t.files ? [t.files] : []}
                focus={data?.items.find((q) => q.key === t.focus)?.stem}
              />
            )}
            {!running && i === turns.length - 1 && (
              <AgentActivity feed={feed} />
            )}
            {t.reply && <Reply text={t.reply} />}
            {t.revision && (
              <Button
                variant="outline"
                className="w-full justify-start"
                onClick={() => {
                  read(t.revision === data?.revision ? 0 : t.revision!)
                  if (t.focus) locate(t.focus)
                  else show(true)
                }}
              >
                <FileText />
                版本 {t.revision}
                {t.revision === data?.revision ? " · 当前版本" : ""}
              </Button>
            )}
            {t.reply && (
              <div className="flex items-center gap-1">
                <CopyMessage text={t.reply} />
                {!locked &&
                  t.revision &&
                  t.revision === data?.revision &&
                  t.revision > 1 && (
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => restore(t.revision! - 1)}
                    >
                      <Undo2 />
                      撤销修改
                    </Button>
                  )}
              </div>
            )}
          </div>
        ))}
        {running && (
          <AgentActivity
            active
            feed={feed}
            fallback="正在生成，可稍后从出题记录查看"
          />
        )}
        {data?.status === "failed" && (
          <Button
            variant="outline"
            onClick={() => {
              setText(turns?.at(-1)?.prompt ?? "")
              setTargets(undefined)
              renew(crypto.randomUUID())
              input.current?.focus()
            }}
          >
            重新填写上次要求
          </Button>
        )}
      </div>
      <div className="m-3 mt-0 space-y-2">
        {published ? (
          <p className="text-muted-foreground">已入库 · 此对话只读</p>
        ) : (
          <div className="rounded-md border border-input p-2 focus-within:border-ring">
            {selection && (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setFocus("")}
              >
                第 {idx + 1} 题 · {labels[selection.kind]}题<X />
              </Button>
            )}
            {attachments.map((a, i) => (
              <Button
                key={i}
                variant="secondary"
                size="sm"
                className="max-w-full"
                onClick={() => {
                  attach(attachments.filter((_, j) => j !== i))
                  renew(crypto.randomUUID())
                }}
              >
                <span className="truncate">{a.name}</span>
                <X />
              </Button>
            ))}
            <Textarea
              ref={input}
              className="max-h-40 resize-none border-0 shadow-none focus-visible:ring-0 dark:bg-transparent"
              aria-label="出题要求"
              maxLength={8000}
              value={text}
              placeholder={
                reading
                  ? "正在查看旧版"
                  : id
                    ? "继续修改试卷，或引用试题…"
                    : "描述出题要求，或添加资料…"
              }
              disabled={locked}
              onChange={(e) => {
                setText(e.target.value)
                if (targets && !e.target.value.includes(targets.description))
                  setTargets(undefined)
                renew(crypto.randomUUID())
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
                ref={upload}
                hidden
                accept=".pdf,.docx,.txt,.png,.jpg,.jpeg"
                multiple
                onChange={(e) => {
                  add(
                    Array.from(e.target.files ?? [], (file) => ({
                      file,
                      name: file.name,
                    }))
                  )
                  e.target.value = ""
                }}
              />
              <DropdownMenu>
                <DropdownMenuTrigger
                  render={
                    <Button
                      variant="ghost"
                      size="icon"
                      disabled={locked}
                      aria-label="添加资料"
                    />
                  }
                >
                  <Plus />
                </DropdownMenuTrigger>
                <DropdownMenuContent side="top">
                  <DropdownMenuItem onClick={() => upload.current?.click()}>
                    <Paperclip />
                    上传文件
                  </DropdownMenuItem>
                  {(profile?.isOrgAdmin ||
                    profile?.permissions?.includes(
                      Permission.CourseManage
                    )) && (
                    <DropdownMenuItem onClick={() => dialog("选择图文章节")}>
                      <BookOpen />
                      选择课程
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuItem onClick={() => dialog("粘贴文本")}>
                    <Clipboard />
                    粘贴文本
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
              <Button
                variant="ghost"
                size="sm"
                disabled={locked}
                onClick={() => dialog("出题设置")}
              >
                <Settings2 />
                出题设置
              </Button>
              <Button
                size="icon"
                className="ml-auto max-md:size-11"
                aria-label={running ? "停止" : "发送"}
                disabled={running ? busy : locked}
                onClick={() => (running ? change("cancel") : send())}
              >
                {running ? <Square /> : <ArrowUp />}
              </Button>
            </div>
          </div>
        )}
        <p className="text-center text-xs text-muted-foreground">
          {data?.sources?.length
            ? "依据 " + data.sources.length + " 份资料生成"
            : "内容会发送至已配置的模型，请核实答案"}
        </p>
      </div>
    </section>
  )
  const actions = (
    <div className="flex min-w-0 items-center gap-1">
      {data && (
        <Button
          variant="ghost"
          className="hidden min-w-0 shrink sm:inline-flex @max-[620px]/preview:size-7 @max-[620px]/preview:p-0"
          aria-label={`修改试卷名称：${data.title}`}
          disabled={locked}
          onClick={() => dialog("试卷名称")}
        >
          <span className="max-w-[34vw] truncate @max-[620px]/preview:hidden">
            {data.title}
          </span>
          <Pencil />
        </Button>
      )}
      <Button
        variant="ghost"
        size="icon"
        aria-label="版本记录"
        disabled={!versions.length || busy}
        onClick={() => dialog("版本记录")}
      >
        <History />
      </Button>
      <Button
        disabled={locked || !data?.items.some((q) => !q.excluded)}
        onClick={() => dialog("确认使用")}
      >
        {published ? "已入库" : paper ? "生成试卷" : "加入题库"}
      </Button>
    </div>
  )
  const content = (
    <>
      {(loadError || (error && !modal)) && (
        <div
          role="alert"
          className="flex items-center justify-between border-b px-4 py-2 text-destructive"
        >
          {loadError || error}
          <Button
            variant="ghost"
            onClick={() => {
              fail("")
              refresh()
            }}
          >
            刷新
          </Button>
        </div>
      )}
      {!!reading && (
        <div className="flex items-center justify-between border-b px-3 py-2">
          版本 {reading}
          <Button variant="ghost" onClick={() => read(0)}>
            返回最新
          </Button>
          {!published && (
            <Button
              disabled={!data || busy || running}
              onClick={() => restore(reading)}
            >
              恢复此版
            </Button>
          )}
        </div>
      )}
      <div className="flex items-center justify-center gap-2 border-b px-3 py-1 @min-[851px]/studio:hidden">
        {["对话", "试卷"].map((s, i) => (
          <Button
            key={s}
            variant={preview === !!i ? "secondary" : "ghost"}
            onClick={() => show(!!i)}
          >
            {s}
          </Button>
        ))}
        {!paper && <div className="ml-auto min-w-0">{actions}</div>}
      </div>
      <div className="min-h-0 flex-1">
        <SplitPanel
          resizeLabel="调整对话宽度"
          minWidth={330}
          left={left}
          className={cn(
            "@max-[851px]/studio:grid-cols-1! @max-[851px]/studio:grid-rows-[minmax(0,1fr)]! @max-[851px]/studio:[&>div[role=separator]]:hidden",
            preview
              ? "@max-[851px]/studio:[&>div:first-child]:hidden"
              : "@max-[851px]/studio:[&>section]:hidden",
            wide &&
              "@min-[851px]/studio:grid-cols-1! @min-[851px]/studio:[&>div]:hidden"
          )}
        >
          {live?.draft?.length ? (
            <LiveDraft step={live} />
          ) : (
            <Paper
              actions={!paper && actions}
              draft={data}
              selection={selected}
              select={select}
              ask={ask}
              edit={edit}
              toggle={(q) =>
                change("edit", { item: { ...q, excluded: !q.excluded } })
              }
              readonly={locked}
              wide={wide}
              expand={() => expand(!wide)}
              locate={locate}
            />
          )}
        </SplitPanel>
      </div>
      {editing &&
        (question && knowledge.data ? (
          <EditQuestion
            question={{
              ...question,
              knowledgePointIds:
                question.knowledgePointIds ??
                (matches?.length === 1 ? [matches[0].id] : []),
            }}
            points={knowledge.data}
            score={editing.points}
            suggestedTopic={suggested}
            nested={paper}
            onDraft={async (value, points) => {
              await write(base + "/" + id + "/edit", {
                revision: data?.revision,
                key: editing.key,
                points,
                question: {
                  ...value,
                  knowledgePointIds:
                    suggested && !value.knowledgePointIds.length
                      ? null
                      : value.knowledgePointIds,
                },
              })
            }}
            onSave={refresh}
            onClose={() => edit(undefined)}
          />
        ) : (
          <ProjectDialog
            open
            title="编辑试题"
            onOpenChange={(open) => {
              if (!open) edit(undefined)
            }}
          >
            {!question ? (
              <p role="alert">无法读取试题，请刷新后重试</p>
            ) : knowledge.error ? (
              <ReadError error={knowledge.error} retry={knowledge.reload} />
            ) : (
              <p role="status">正在加载知识点…</p>
            )}
          </ProjectDialog>
        ))}
      {modal && (
        <ProjectDialog
          title={modal}
          open
          backdropProps={paper ? nestedDialogBackdrop : undefined}
          onOpenChange={(v) => {
            if (!v && !busy) dialog()
          }}
        >
          {error && (
            <p role="alert" className="text-destructive">
              {error}
            </p>
          )}
          {modal === "确认使用" && data && (
            <Publish
              record={data}
              disabled={busy}
              paper={paper}
              save={(v) => change("publish", v)}
            />
          )}
          {modal === "出题记录" && <Records choose={reset} />}
          {modal === "选择图文章节" && (
            <Chapters choose={(chapter, name) => add([{ chapter, name }])} />
          )}
          {modal === "出题设置" && (
            <Settings
              apply={(v) => {
                const prompt = targets
                  ? text.replace(targets.description, "")
                  : text
                setText((prompt.trim() + " " + v.description).trim())
                setTargets(v)
                renew(crypto.randomUUID())
                dialog()
              }}
            />
          )}
          {modal === "版本记录" &&
            versions.map((t) => (
              <Button
                key={t.revision}
                className="w-full justify-start"
                variant="outline"
                onClick={() => {
                  read(t.revision === data?.revision ? 0 : t.revision!)
                  dialog()
                  show(true)
                }}
              >
                版本 {t.revision}
                <ReplySummary text={t.reply} />
              </Button>
            ))}
          {modal === "试卷名称" && (
            <form
              onSubmit={(e) => {
                e.preventDefault()
                void change("edit", {
                  title: new FormData(e.currentTarget).get("title"),
                })
              }}
            >
              <Input
                name="title"
                aria-label="试卷名称"
                required
                maxLength={120}
                defaultValue={data?.title}
              />
              <Button className="mt-4" type="submit" disabled={busy}>
                保存名称
              </Button>
            </form>
          )}
          {modal === "粘贴文本" && (
            <form
              onSubmit={(e) => {
                e.preventDefault()
                const v = String(new FormData(e.currentTarget).get("text"))
                if (v.trim())
                  add([
                    {
                      name: "参考资料.txt",
                      file: new File([v], "参考资料.txt", {
                        type: "text/plain",
                      }),
                    },
                  ])
              }}
            >
              <Textarea
                name="text"
                required
                aria-label="参考资料"
                placeholder="粘贴参考资料…"
                maxLength={50000}
              />
              <Button className="mt-4" type="submit">
                添加资料
              </Button>
            </form>
          )}
        </ProjectDialog>
      )}
    </>
  )
  if (paperDialog) {
    return (
      <ProjectDialog
        open
        defaultFullscreen
        bodyScrollable={false}
        closeOnEsc={false}
        title="AI 出题"
        headerClassName="flex-row items-center justify-between gap-1 border-b px-3 py-2 pr-12"
        bodyClassName="@container/studio flex flex-col text-sm"
        onOpenChange={(v) => {
          if (!v && !busy) paperDialog.close()
        }}
        headerActions={actions}
      >
        {content}
      </ProjectDialog>
    )
  }
  return (
    <DashboardContent
      layout="flush"
      className="@container/studio flex flex-col text-sm"
    >
      {content}
    </DashboardContent>
  )
}
