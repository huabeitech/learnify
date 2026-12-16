"use client"
import { MessageDialog } from "@/components/dialog"
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useReducer,
  useState,
} from "react"
import {
  ChevronDown,
  Grid2X2,
  ArrowRight,
  CloudCheck,
  PencilLine,
} from "lucide-react"
import { cn } from "@/lib/utils"
import { PaperPreview } from "./paper-import-preview"
import { ReviewItem, ReviewList } from "./paper-import-review-list"
import { ReviewPanelHeader, SourceView } from "./paper-import-source"
import { format } from "date-fns"
import { request } from "@/api/client"
import { SplitPanel } from "@/components/split-panel"
import {
  Popover,
  PopoverTrigger,
  PopoverContent,
} from "@/components/ui/popover"
import { useIsMobile } from "@/hooks/use-mobile"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { QuestionImages } from "./question-images"
import { EditQuestion } from "./questions"
import { useAction, useUnsavedChanges } from "./shared"
import { training, type KnowledgePoint } from "./api"
import {
  issue,
  summarize,
  importUrl,
  type ImportDraft,
  type ImportDetail,
  type ImportItem,
} from "./paper-import-types"

function revealNumber(button: HTMLButtonElement | null) {
  button?.scrollIntoView({ block: "nearest" })
}

export function PaperImportReview({
  initial,
  close,
  published,
}: {
  initial: ImportDetail
  close: () => void
  published: (id: number, row: ImportDetail) => void
}) {
  const first =
    initial.draft.items.find(issue) ??
    initial.draft.items.find((it) => !it.excluded) ??
    initial.draft.items[0]
  const compact = useIsMobile(959)
  const [preview, setPreview] = useState(false)
  const [saved, setSaved] = useState(initial),
    [draft, setDraft] = useState(initial.draft),
    [selected, setSelected] = useState(first?.key)
  const [block, setBlock] = useState(
      first?.sources?.[0] ?? initial.blocks[0]?.id
    ),
    [mobile, setMobile] = useState("review")
  const [editing, edit] = useState<ImportItem>(),
    [dialog, setDialog] = useState<"discard" | "publish" | "info">()
  const [error, setError] = useState("")
  const points = useResource<KnowledgePoint[]>(training + "/knowledge-points"),
    { run, busy } = useAction()
  const dirty = saved.draft !== draft
  useUnsavedChanges(dirty)
  const { items } = draft
  const { kept, total, problems } = summarize(draft)
  const active = items.find((it) => it.key === selected)
  const [jumpRevision, requestJump] = useReducer((n: number) => n + 1, 0)
  const [info, setInfo] = useState({ title: "" })
  function showInfo() {
    setInfo({ title: draft.title })
    setDialog("info")
  }
  function exit() {
    if (busy) return
    if (!dirty) return close()
    void run(
      async () => {
        await persist()
        close()
      },
      undefined,
      () => setDialog("discard")
    )
  }
  function update(changes: Partial<ImportDraft>) {
    setError("")
    setDraft((d) => ({ ...d, ...changes }))
  }
  const modify = useCallback((key: string, change: Partial<ImportItem>) => {
    setError("")
    setDraft((d) => ({
      ...d,
      items: d.items.map((it) => (it.key === key ? { ...it, ...change } : it)),
    }))
  }, [])
  const move = useCallback((index: number, offset: number) => {
    setDraft((d) => {
      const items = [...d.items]
      const [item] = items.splice(index, 1)
      items.splice(index + offset, 0, item)
      return { ...d, items }
    })
  }, [])
  const activate = useCallback((item: ImportItem) => {
    setSelected(item.key)
    setBlock(item.sources?.[0] ?? 0)
  }, [])
  function select(it: ImportItem) {
    activate(it)
    requestJump()
    setError("")
    setMobile("review")
    setDialog(undefined)
    setPreview(false)
  }
  const latest = useRef(draft)
  const committed = useRef(initial)
  const saving = useRef<Promise<ImportDetail> | null>(null)
  const [saveError, setSaveError] = useState("")
  useLayoutEffect(() => {
    latest.current = draft
  }, [draft])

  // Serialize revisions and drain edits made while a request was in flight.
  const persist = useCallback(() => {
    if (saving.current) return saving.current
    setSaveError("")
    async function flush() {
      while (latest.current !== committed.current.draft) {
        const snapshot = latest.current
        const previous = committed.current
        const unchanged = new Map(
          previous.draft.items.map((it) => [it.key, it])
        )
        const data = await request<ImportDetail>(
          importUrl + "/" + initial.id + "/draft",
          {
            method: "PATCH",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              revision: previous.revision,
              order: snapshot.items.map((it) => it.key),
              draft: {
                title: snapshot.title,
                items: snapshot.items
                  .filter((it) => it !== unchanged.get(it.key))
                  .map((it) => ({ ...it, problem: undefined })),
              },
            }),
          },
          60000
        )
        committed.current = data
        setSaved(data)
        if (latest.current === snapshot) {
          latest.current = data.draft
          setDraft(data.draft)
        }
      }
      return committed.current
    }
    saving.current = flush()
      .catch((err: unknown) => {
        setSaveError(err instanceof Error ? err.message : "自动保存失败")
        throw err
      })
      .finally(() => {
        saving.current = null
      })
    return saving.current
  }, [initial.id])

  useEffect(() => {
    if (!dirty || saveError) return
    const timer = window.setTimeout(() => {
      void persist().catch(() => {})
    }, 600)
    return () => window.clearTimeout(timer)
  }, [dirty, draft, persist, saveError])

  function openPreview() {
    void run(
      async () => {
        const data = await persist()
        const summary = summarize(data.draft)
        if (!data.draft.title.trim()) return showInfo()
        if (!summary.kept.length || summary.kept.length > 1000)
          return setError("请保留 1 至 1000 道题")
        if (summary.problems.length) return select(summary.problems[0])
        setError("")
        setPreview(true)
      },
      undefined,
      setError
    )
  }
  function prepare() {
    setError("")
    if (!draft.title.trim()) {
      setPreview(false)
      showInfo()
      return
    }
    if (!kept.length || kept.length > 1000) {
      setPreview(false)
      setError("请保留 1 至 1000 道题")
      return
    }
    if (problems.length) {
      select(problems[0])
      return
    }
    setDialog("publish")
  }
  const sourcePanel = (
    <section
      className={cn(
        "min-h-0 min-w-0",
        compact && mobile !== "source" && "hidden"
      )}
    >
      <SourceView
        initial={initial}
        active={initial.blocks.find((b) => b.id === block)}
        highlights={active?.sources ?? []}
        visible={!compact || mobile === "source"}
        choose={(b) => setBlock(b.id)}
      />
    </section>
  )
  return (
    <QuestionImages value={initial.images}>
      <ProjectDialog
        open
        defaultFullscreen
        allowFullscreen
        size="xxl"
        title="校对试卷"
        headerClassName="flex-row flex-wrap items-center gap-x-4 border-b pl-4"
        headerActions={
          <>
            <button
              className="flex min-w-0 flex-1 items-center gap-2 text-left font-medium disabled:cursor-default"
              type="button"
              onClick={showInfo}
              disabled={busy || preview}
            >
              <span className="truncate">{draft.title || "填写卷名"}</span>
              {!preview && (
                <PencilLine className="size-4 shrink-0 text-muted-foreground" />
              )}
            </button>
            <div className="flex items-center gap-3 text-muted-foreground max-sm:w-full">
              <span>{kept.length} 题</span>
              <span className="border-l pl-3">{total} 分</span>
            </div>
          </>
        }
        bodyScrollable={false}
        contentClassName="h-[90dvh] sm:max-w-7xl"
        bodyClassName="flex min-h-0 flex-col [background:var(--page-background)]"
        onOpenChange={(o, details) => {
          if (!o && details.reason !== "outside-press") exit()
        }}
      >
        {(saveError || error) && (
          <div
            role="alert"
            className="flex items-center gap-2 bg-background p-3 text-sm text-destructive"
          >
            {saveError || error}
            {saveError && (
              <Button
                variant="outline"
                size="sm"
                disabled={busy}
                onClick={() => {
                  setError("")
                  void persist().catch(() => {})
                }}
              >
                重试保存
              </Button>
            )}
          </div>
        )}
        {preview ? (
          <PaperPreview
            saved={saved}
            busy={busy}
            back={(it) => {
              if (it) select(it)
              else setPreview(false)
              setError("")
            }}
            publish={prepare}
          />
        ) : (
          <>
            <div className="flex gap-1 min-[960px]:hidden">
              {["review", "source"].map((v) => (
                <Button
                  className="h-11 flex-1"
                  key={v}
                  variant={mobile === v ? "outline" : "ghost"}
                  aria-pressed={mobile === v}
                  onClick={() => setMobile(v)}
                >
                  {v === "review" ? "校对" : "原文"}
                </Button>
              ))}
            </div>
            <div inert={busy} className="min-h-0 flex-1">
              <SplitPanel
                left={compact ? null : sourcePanel}
                resizeLabel="调整原文与校对面板宽度"
                minWidth={360}
                maxWidthRatio={0.6}
                className="min-h-0 min-w-0 overflow-hidden bg-background"
              >
                {compact && sourcePanel}
                <section
                  className={cn(
                    "flex min-h-0 min-w-0 flex-col",
                    compact && mobile !== "review" && "hidden"
                  )}
                >
                  <QuestionNavigation
                    items={items}
                    active={active}
                    problems={problems}
                    select={select}
                    expiresAt={saved.expiresAt}
                  />
                  <ReviewList
                    items={items}
                    selected={selected}
                    jumpRevision={jumpRevision}
                    onActive={activate}
                  >
                    {items.map((item, i) => (
                      <ReviewItem
                        key={item.key}
                        item={item}
                        index={i}
                        current={item.key === selected}
                        onMove={move}
                        last={i === items.length - 1}
                        onActivate={activate}
                        onEdit={edit}
                        onModify={modify}
                      />
                    ))}
                  </ReviewList>
                  <footer className="flex flex-wrap gap-2 border-t p-3 md:p-4">
                    <span
                      role="status"
                      className="flex items-center gap-2 text-xs text-muted-foreground"
                    >
                      {!dirty && <CloudCheck className="size-4" />}
                      {saveError
                        ? "保存失败"
                        : dirty
                          ? "保存中…"
                          : "已自动保存"}
                    </span>
                    <Button
                      className="ml-auto max-md:h-11"
                      disabled={busy}
                      onClick={openPreview}
                    >
                      预览试卷
                      <ArrowRight />
                    </Button>
                  </footer>
                </section>
              </SplitPanel>
            </div>
          </>
        )}
        {dialog === "discard" && (
          <MessageDialog
            title="保存失败，是否重试？"
            type="error"
            content="放弃修改会丢失未保存的内容。下次可从「导入记录」继续处理这份试卷。"
            error={saveError}
            onDiscard={close}
            confirmText="保存并退出"
            loadingText="正在保存…"
            onCancel={() => setDialog(undefined)}
            onConfirm={async () => {
              await persist()
              close()
            }}
          />
        )}
        {dialog === "publish" && (
          <MessageDialog
            title="发布试卷？"
            wide
            content={`《${draft.title}》共 ${kept.length} 道题，总分 ${total} 分，已排除 ${items.length - kept.length} 道题。发布时将为每道保留题创建新试题。发布后可在试卷管理中选用，学员不会收到考试通知。`}
            confirmText="确认发布"
            loadingText="正在发布…"
            onCancel={() => setDialog(undefined)}
            onConfirm={async () => {
              const id = await request<number>(
                importUrl + "/" + initial.id + "/publish",
                {
                  method: "POST",
                  headers: { "Content-Type": "application/json" },
                  body: JSON.stringify({ revision: saved.revision }),
                },
                60000
              )
              published(id, saved)
            }}
          />
        )}
      </ProjectDialog>
      {dialog === "info" && (
        <ProjectDialog
          title="试卷信息"
          open
          onOpenChange={(o) => {
            if (!o) setDialog(undefined)
          }}
          footer={
            <>
              <Button variant="outline" onClick={() => setDialog(undefined)}>
                取消
              </Button>
              <Button
                disabled={!info.title.trim()}
                onClick={() => {
                  update(info)
                  setDialog(undefined)
                }}
              >
                应用
              </Button>
            </>
          }
        >
          <label className="grid gap-2 text-sm">
            试卷名称
            <Input
              value={info.title}
              onChange={(e) => setInfo({ ...info, title: e.target.value })}
            />
          </label>
          <details className="text-sm">
            <summary className="cursor-pointer">
              导入资料（{initial.materials.length}）
            </summary>
            {initial.materials.map((m) => {
              const blocks = new Set(
                initial.blocks
                  .filter((b) => b.materialKey === m.key)
                  .map((b) => b.id)
              )
              const counts = (
                [
                  "sources",
                  "answerSources",
                  "explanationSources",
                  "gradingSources",
                ] as const
              )
                .map((field, i) => {
                  const count = items.filter((it) =>
                    it[field]?.some((id) => blocks.has(id))
                  ).length
                  return count
                    ? ["题目", "答案", "解析", "评分要点"][i] + " " + count
                    : ""
                })
                .filter(Boolean)
              return (
                <div key={m.key} className="mt-2 wrap-anywhere">
                  {m.name}
                  <div className="text-muted-foreground">
                    {counts.join(" · ") || "未采用"}
                  </div>
                </div>
              )
            })}
          </details>
        </ProjectDialog>
      )}
      {editing && (
        <EditQuestion
          question={editing.question}
          points={points.data ?? []}
          onClose={() => edit(undefined)}
          onDraft={(question) =>
            modify(editing.key, { question, problem: undefined })
          }
          onSave={() => {}}
        />
      )}
    </QuestionImages>
  )
}

function QuestionNavigation({
  items,
  active,
  problems,
  select,
  expiresAt,
}: {
  items: ImportItem[]
  active?: ImportItem
  problems: ImportItem[]
  select: (item: ImportItem) => void
  expiresAt: ImportDetail["expiresAt"]
}) {
  const [open, setOpen] = useState(false)
  const [pendingOnly, setPendingOnly] = useState(false)
  const current = active ? items.indexOf(active) + 1 : 0
  function nextProblem() {
    const next = items.slice(current).find(issue) ?? problems[0]
    if (next) select(next)
  }
  return (
    <ReviewPanelHeader>
      <Popover
        open={open}
        onOpenChange={(value) => {
          setOpen(value)
          if (value) setPendingOnly(false)
        }}
      >
        <PopoverTrigger render={<Button variant="outline" size="sm" />}>
          <Grid2X2 className="max-sm:hidden" />
          题目导航
          <ChevronDown />
        </PopoverTrigger>
        <PopoverContent
          align="start"
          aria-label="题目导航"
          className="max-h-[min(30rem,var(--available-height))] w-[min(22rem,calc(100vw-2rem))] p-3"
        >
          <div className="flex gap-1">
            <Button
              size="sm"
              variant={pendingOnly ? "ghost" : "secondary"}
              aria-pressed={!pendingOnly}
              onClick={() => setPendingOnly(false)}
            >
              全部题目 {items.length}
            </Button>
            <Button
              size="sm"
              variant={pendingOnly ? "secondary" : "ghost"}
              aria-pressed={pendingOnly}
              onClick={() => setPendingOnly(true)}
            >
              待处理 {problems.length}
            </Button>
          </div>
          <div
            key={String(pendingOnly)}
            className="grid min-h-0 [scrollbar-width:thin] grid-cols-6 gap-2 overflow-y-auto overscroll-contain p-1"
          >
            {items.map((item, index) => {
              const problem = issue(item)
              if (pendingOnly && !problem) return null
              const status = item.excluded ? "已排除" : problem
              return (
                <button
                  type="button"
                  key={item.key}
                  aria-current={item === active || undefined}
                  ref={item === active ? revealNumber : undefined}
                  aria-label={`第 ${index + 1} 题${status ? " " + status : ""}`}
                  title={status || item.label}
                  onClick={() => {
                    setOpen(false)
                    select(item)
                  }}
                  className={cn(
                    "relative h-9 rounded-sm bg-muted text-sm hover:ring-1 hover:ring-ring",
                    item.excluded && "line-through opacity-60",
                    active === item && "bg-primary text-primary-foreground"
                  )}
                >
                  {index + 1}
                  {problem && (
                    <span className="absolute top-1 right-1 size-1.5 rounded-full bg-destructive" />
                  )}
                </button>
              )
            })}
            {pendingOnly && !problems.length && (
              <p className="col-span-full py-4 text-center text-muted-foreground">
                暂无待处理题目
              </p>
            )}
          </div>
          <div className="flex items-center gap-3 border-t pt-2 text-xs text-muted-foreground">
            <span className="rounded-sm bg-primary px-1.5 py-1 text-primary-foreground">
              当前题
            </span>
            <span className="flex items-center gap-1">
              <span className="size-1.5 rounded-full bg-destructive" />
              待处理
            </span>
            <span className="line-through">已排除</span>
          </div>
          <p className="text-xs text-muted-foreground">
            草稿保留至 {format(new Date(expiresAt), "yyyy-MM-dd")}
          </p>
        </PopoverContent>
      </Popover>
      <span className="ml-1 text-xs text-muted-foreground tabular-nums">
        第 {current}/{items.length} 题
      </span>
      <Button
        className="ml-auto enabled:text-destructive"
        size="sm"
        variant="ghost"
        disabled={!problems.length}
        onClick={nextProblem}
        title="跳到下一道待处理题目"
      >
        待处理 {problems.length}
      </Button>
    </ReviewPanelHeader>
  )
}
