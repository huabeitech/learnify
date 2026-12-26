import { useActivity, draftStep, LiveDraft } from "@/components/agent-activity"
import { useCallback, useEffect, useEffectEvent, useRef, useState } from "react"
import { History, SquarePen, PanelLeftOpen, LoaderCircle } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { errorMessage, request } from "@/api/client"
import { cn } from "@/lib/utils"
import type { ScormPackage } from "../api"
import { base, busy, post, preparePackage, type RecordItem } from "./data"
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet"
import { dialog } from "@/components/dialog"
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu"
import { Ellipsis, Pencil, Trash2 } from "lucide-react"
import { Conversation } from "./Conversation"
import { Preview } from "./Preview"

export type Apply = (
  pkg: ScormPackage,
  graded: boolean,
  subtitle: string
) => void | Promise<void>
export type Draft = {
  input: string
  files: File[]
  keep?: number[]
  key?: string
}
function group(row: RecordItem) {
  const now = new Date()
  now.setHours(0, 0, 0, 0)
  const day = Math.ceil((now.getTime() - Date.parse(row.updatedAt)) / 86400000)
  return day <= 0
    ? "今天"
    : day === 1
      ? "昨天"
      : day <= 7
        ? "过去 7 天"
        : "更早"
}

export function Workbench({
  initial = 0,
  apply,
  title = "",
  choosing = false,
}: {
  initial?: number
  apply: Apply
  title?: string
  choosing?: boolean
}) {
  const [selected, select] = useState(initial)
  const [drawer, setDrawer] = useState(false)
  const [records, setRecords] = useState<RecordItem[]>([])
  const [historyError, setHistoryError] = useState("")
  const [renaming, rename] = useState<number>()
  const [more, setMore] = useState(false)
  const [reload, refresh] = useState(0)
  const [loading, setLoading] = useState(false)
  const [drafts] = useState(() => new Map<number, Draft>())
  const [draft, setDraft] = useState<Draft>({
    input: initial ? "" : title,
    files: [],
  })
  const query = useRef<AbortController | null>(null)
  const load = useCallback(async (before = 0) => {
    query.current?.abort()
    const controller = new AbortController()
    query.current = controller
    const { signal } = controller
    setLoading(true)
    setHistoryError("")
    try {
      const data = await request<RecordItem[]>(base + "?before=" + before, {
        signal,
      })
      if (signal.aborted) return
      setRecords((list) => (before ? [...list, ...data] : data))
      setMore(data.length === 30)
    } catch (e) {
      if (!signal.aborted) setHistoryError(errorMessage(e, "加载记录失败"))
    } finally {
      if (!signal.aborted) setLoading(false)
    }
  }, [])
  useEffect(() => {
    const timer = setTimeout(() => void load(), 0)
    return () => {
      clearTimeout(timer)
      query.current?.abort()
    }
  }, [load, reload])
  function open(id: number, created = false) {
    if (id !== selected || created) {
      if (created) {
        drafts.delete(0)
        refresh((x) => x + 1)
      } else drafts.set(selected, draft)
      setDraft(drafts.get(id) ?? { input: "", files: [] })
      select(id)
    }
    rename(undefined)
    setDrawer(false)
  }
  function remove(row: RecordItem) {
    void dialog.confirm({
      title: "删除创作记录？",
      type: "danger",
      content:
        "将删除「" +
        row.title +
        "」的对话、参考资料和全部版本。已使用的课件包及学习记录不受影响。",
      confirmText: "删除",
      loadingText: "正在删除…",
      onConfirm: async () => {
        await request(base + "/" + row.id, { method: "DELETE" })
        if (row.id === selected) {
          setDraft(drafts.get(0) ?? { input: "", files: [] })
          select(0)
        }
        drafts.delete(row.id)
        refresh((v) => v + 1)
      },
    })
  }
  const history = (
    <>
      <Button
        className="w-full shrink-0 justify-start"
        variant="outline"
        onClick={() => open(0)}
      >
        <SquarePen />
        新对话
      </Button>
      <div className="min-h-0 flex-1 overflow-auto pb-4">
        {records.map((v, i) => (
          <div key={v.id}>
            {(!i || group(records[i - 1]) !== group(v)) && (
              <div className="px-2 pt-4 pb-1.5 text-xs text-muted-foreground">
                {group(v)}
              </div>
            )}
            {renaming === v.id ? (
              <form
                className="flex items-center"
                onSubmit={async (e) => {
                  e.preventDefault()
                  const name = String(
                    new FormData(e.currentTarget).get("name")
                  ).trim()
                  if (!name) return
                  try {
                    await post("/" + v.id + "/rename", { name })
                    rename(undefined)
                    setRecords((list) =>
                      list.map((item) =>
                        item.id === v.id ? { ...item, title: name } : item
                      )
                    )
                  } catch (err) {
                    setHistoryError(errorMessage(err, "重命名失败"))
                  }
                }}
              >
                <input
                  name="name"
                  aria-label="记录名称"
                  className="min-w-0 flex-1 rounded-sm border bg-background p-2"
                  maxLength={100}
                  required
                  defaultValue={v.title}
                  autoFocus
                  onFocus={(e) => e.currentTarget.select()}
                  onKeyDown={(e) => {
                    if (e.key === "Escape") rename(undefined)
                  }}
                />
                <Button type="submit" size="sm" variant="ghost">
                  保存
                </Button>
              </form>
            ) : (
              <div
                className={cn(
                  "group flex items-center rounded-sm hover:bg-muted",
                  selected === v.id &&
                    "bg-(--nav-selected-bg) text-(--nav-selected-text) hover:bg-(--nav-selected-bg)"
                )}
              >
                <button
                  className={cn(
                    "flex h-10 min-w-0 flex-1 items-center gap-1 px-2 text-left max-md:h-11",
                    selected === v.id && "font-medium"
                  )}
                  onClick={() => open(v.id)}
                  aria-current={selected === v.id}
                  title={v.title}
                >
                  <span className="min-w-0 truncate">{v.title}</span>
                  {busy(v) && (
                    <LoaderCircle className="ml-auto size-3 shrink-0 animate-spin" />
                  )}
                </button>
                <DropdownMenu>
                  <DropdownMenuTrigger
                    render={
                      <Button
                        size="icon"
                        variant="ghost"
                        aria-label={"管理 " + v.title}
                        className="size-8 md:opacity-0 md:group-hover:opacity-100 md:focus:opacity-100 md:aria-expanded:opacity-100"
                      />
                    }
                  >
                    <Ellipsis />
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem onClick={() => rename(v.id)}>
                      <Pencil />
                      重命名
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      disabled={busy(v)}
                      onClick={() => remove(v)}
                      className="text-destructive"
                    >
                      <Trash2 />
                      删除记录
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            )}
          </div>
        ))}
        {loading ? (
          <p className="p-2 text-muted-foreground">正在加载…</p>
        ) : historyError ? (
          <Button variant="ghost" onClick={() => refresh((x) => x + 1)}>
            {historyError} · 重试
          </Button>
        ) : more ? (
          <Button variant="ghost" onClick={() => load(records.at(-1)?.id)}>
            加载更多
          </Button>
        ) : (
          !records.length && (
            <p className="p-2 text-muted-foreground">暂无创作记录</p>
          )
        )}
      </div>
    </>
  )
  return (
    <Desk
      key={selected}
      id={selected}
      choosing={choosing}
      history={history}
      drawer={drawer}
      setDrawer={setDrawer}
      open={open}
      draft={draft}
      patch={(v) => setDraft((d) => ({ ...d, ...v }))}
      apply={apply}
      refresh={() => refresh((x) => x + 1)}
    />
  )
}

function Desk({
  choosing,
  id,
  history,
  drawer,
  setDrawer,
  open,
  draft,
  patch,
  apply,
  refresh,
}: {
  id: number
  choosing: boolean
  history: React.ReactNode
  drawer: boolean
  setDrawer: (v: boolean) => void
  open: (id: number, created?: boolean) => void
  draft: Draft
  patch: (v: Partial<Draft>) => void
  apply: Apply
  refresh: () => void
}) {
  const [record, setRecord] = useState<RecordItem>()
  const [error, setError] = useState("")
  const [lock, lockUI] = useState(false)
  const [mobile, setMobile] = useState(false)
  const [publishing, setPublishing] = useState<"download" | "create">()
  const [snapshot, setSnapshot] = useState<number>()
  const [retry, fetchAgain] = useState(0)
  const active = useRef(false)
  const run = async (fn: () => Promise<void>) => {
    if (active.current) return
    active.current = true
    lockUI(true)
    setError("")
    try {
      await fn()
    } catch (e) {
      setError(errorMessage(e, "操作失败，请重试"))
    } finally {
      active.current = false
      lockUI(false)
    }
  }
  const sync = useEffectEvent(refresh)
  const pending = !!record && busy(record)
  const feed = useActivity(
    record && !record.legacy ? base + "/" + record.id : "",
    pending,
    () => fetchAgain((v) => v + 1)
  )
  const live = pending ? draftStep(feed) : undefined
  const hasPreview =
    record &&
    !record.legacy &&
    !!(record.revision || record.draftId || live?.draft?.length)
  const revision = snapshot ?? (record?.draftId ? 0 : (record?.revision ?? 0))
  const initialPreview = useEffectEvent((row: RecordItem) => {
    if (
      !record ||
      (row.revision === record.revision && row.draftId === record.draftId)
    )
      return
    setSnapshot(undefined)
    if (!draft.input && !draft.files.length && !row.draftIssue) setMobile(true)
  })
  useEffect(() => {
    if (!id) return
    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout>
    async function load() {
      try {
        const row = await request<RecordItem>(base + "/" + id, {
          signal: controller.signal,
        })
        if (controller.signal.aborted) return
        setRecord(row)
        initialPreview(row)
        if (busy(row)) timer = setTimeout(load, 6000)
        else sync()
      } catch (e) {
        if (!controller.signal.aborted)
          setError(errorMessage(e, "加载课件失败"))
      }
    }
    void load()
    return () => {
      controller.abort()
      clearTimeout(timer)
    }
  }, [id, retry])
  function reload() {
    setError("")
    fetchAgain((v) => v + 1)
    refresh()
  }
  function view(revision: number) {
    setSnapshot(revision)
    setMobile(true)
  }
  function stop() {
    void run(async () => {
      await post("/" + id + "/cancel", {})
      reload()
    })
  }
  function publish(download: boolean) {
    if (!record || !revision || revision !== record.revision || record.issue)
      return
    void run(async () => {
      setPublishing(download ? "download" : "create")
      try {
        const pkg = await preparePackage(
          id,
          record.revision,
          download,
          record.courseTitle || record.title
        )
        if (!download) await apply(pkg, true, record.subtitle ?? "")
      } finally {
        setPublishing(undefined)
      }
    })
  }
  return (
    <div className="@container flex size-full min-h-0 flex-col overflow-hidden bg-background text-sm">
      <Sheet open={drawer} onOpenChange={setDrawer}>
        <SheetContent side="left" className="w-72 gap-0 px-3">
          <SheetTitle className="flex h-14 items-center pl-2 text-sm">
            历史对话
          </SheetTitle>
          {history}
        </SheetContent>
      </Sheet>
      {hasPreview && (
        <div className="flex shrink-0 justify-center gap-2 border-b py-0.5 @min-[800px]:hidden">
          {[false, true].map((v) => (
            <Button
              size="sm"
              key={String(v)}
              className="h-11 px-5"
              variant={mobile === v ? "secondary" : "ghost"}
              aria-pressed={mobile === v}
              onClick={() => setMobile(v)}
            >
              {v ? "预览" : "对话"}
            </Button>
          ))}
        </div>
      )}
      <div className="flex min-h-0 flex-1">
        <section
          className={cn(
            "min-h-0 w-full min-w-0 shrink-0 flex-col",
            hasPreview &&
              "@min-[800px]:flex @min-[800px]:w-[clamp(340px,34cqw,460px)] @min-[800px]:border-r",
            hasPreview && mobile ? "hidden" : "flex"
          )}
        >
          <div
            className={cn(
              "flex h-12 shrink-0 items-center justify-end gap-1 px-2",
              id && "justify-between border-b"
            )}
          >
            <Button
              variant="ghost"
              size="sm"
              className="max-md:h-11"
              disabled={lock}
              onClick={() => setDrawer(true)}
            >
              <History />
              历史对话
            </Button>
            {!!id && (
              <Button
                variant="ghost"
                size="sm"
                className="max-md:h-11"
                disabled={lock}
                onClick={() => open(0)}
              >
                <SquarePen />
                新对话
              </Button>
            )}
          </div>
          <Conversation
            feed={feed}
            {...{
              record,
              draft,
              patch,
              lock,
              revision,
              run,
              open,
              reload,
              stop,
              view,
              error,
              loading: !!id && !record,
            }}
          />
        </section>
        {hasPreview && (
          <div
            className={cn(
              "min-h-0 min-w-0 flex-1 flex-col @min-[800px]:flex",
              mobile ? "flex" : "hidden"
            )}
          >
            {error && (
              <div
                role="alert"
                className="p-2 text-destructive @min-[800px]:hidden"
              >
                {error}
              </div>
            )}
            {live?.draft?.length ? (
              <LiveDraft step={live} />
            ) : (
              <Preview
                {...{
                  record,
                  revision,
                  view,
                  lock,
                  publish,
                  publishing,
                  choosing,
                }}
              />
            )}
          </div>
        )}
      </div>
    </div>
  )
}
export function CoursewareLauncher({
  pkg,
  disabled,
  apply,
  title,
}: {
  pkg?: ScormPackage
  disabled: boolean
  apply: Apply
  title: string
}) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button
        type="button"
        variant="outline"
        disabled={disabled}
        onClick={() => setOpen(true)}
      >
        <PanelLeftOpen />
        {pkg?.coursewareId ? "编辑或更换课件" : "从 AI 课件制作中选用"}
      </Button>
      {open && (
        <ProjectDialog
          open
          defaultFullscreen
          backdropProps={nestedDialogBackdrop}
          title="AI 课件制作"
          bodyScrollable={false}
          bodyClassName="flex min-h-0 flex-col p-0"
          onOpenChange={setOpen}
        >
          <Workbench
            choosing
            initial={pkg?.coursewareId}
            title={title}
            apply={async (...args) => {
              await apply(...args)
              setOpen(false)
            }}
          />
        </ProjectDialog>
      )}
    </>
  )
}
