import { useCallback, useEffect, useEffectEvent, useRef, useState } from "react"
import {
  History,
  Search,
  SquarePen,
  PanelLeftOpen,
  ArrowLeft,
  LoaderCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { errorMessage, request } from "@/api/client"
import { cn } from "@/lib/utils"
import type { ScormPackage } from "../api"
import { base, busy, type Content, type RecordItem } from "./data"
import { Layout } from "./Layout"
import { Studio } from "./Studio"
import { Conversation } from "./Conversation"
import { Application } from "./Application"

export type Apply = (
  pkg: ScormPackage,
  graded: boolean,
  content: Content
) => void | Promise<void>
export type Draft = {
  input: string
  files: File[]
  strict?: boolean
  state?: string
  revision?: number
  repair?: number
  selected?: string
  edit?: Content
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
}: {
  initial?: number
  apply: Apply
  title?: string
}) {
  const [selected, select] = useState(initial)
  const [drawer, setDrawer] = useState(false)
  const [records, setRecords] = useState<RecordItem[]>([])
  const [historyError, setHistoryError] = useState("")
  const [search, searchFor] = useState("")
  const [more, setMore] = useState(false)
  const [reload, refresh] = useState(0)
  const [loading, setLoading] = useState(false)
  const [drafts] = useState(() => new Map<number, Draft>())
  const [draft, setDraft] = useState<Draft>({
    input: initial ? "" : title,
    files: [],
  })
  const query = useRef<AbortController | null>(null)
  const load = useCallback(async (term: string, before = 0) => {
    query.current?.abort()
    const controller = new AbortController()
    query.current = controller
    const { signal } = controller
    setLoading(true)
    setHistoryError("")
    try {
      const data = await request<RecordItem[]>(
        base + "?before=" + before + "&keyword=" + encodeURIComponent(term),
        { signal }
      )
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
    const timer = setTimeout(() => void load(search), search ? 250 : 0)
    return () => {
      clearTimeout(timer)
      query.current?.abort()
    }
  }, [load, search, reload])
  function open(id: number, created = false) {
    if (id !== selected || created) {
      if (created) {
        drafts.delete(0)
        searchFor("")
        refresh((x) => x + 1)
      } else drafts.set(selected, draft)
      setDraft(drafts.get(id) ?? { input: "", files: [] })
      select(id)
    }
    setDrawer(false)
  }
  const history = (
    <>
      <Button
        className="w-full shrink-0 justify-start"
        variant="outline"
        onClick={() => open(0)}
      >
        <SquarePen />
        新建课件
      </Button>
      <label className="my-2 flex shrink-0 items-center gap-2 rounded-md px-2 py-2 text-muted-foreground focus-within:ring-1 focus-within:ring-primary">
        <Search className="size-4 shrink-0" />
        <input
          type="search"
          className="min-w-0 flex-1 bg-transparent text-base text-foreground outline-none md:text-sm"
          value={search}
          placeholder="搜索创作记录"
          aria-label="搜索创作记录"
          onChange={(e) => searchFor(e.target.value)}
        />
      </label>
      <div className="min-h-0 flex-1 overflow-auto pb-4">
        {records.map((v, i) => (
          <div key={v.id}>
            {(!i || group(records[i - 1]) !== group(v)) && (
              <div className="px-2 pt-4 pb-1.5 text-xs text-muted-foreground">
                {group(v)}
              </div>
            )}
            <button
              className={cn(
                "flex h-10 w-full items-center gap-1 rounded-md px-2 text-left hover:bg-muted",
                selected === v.id &&
                  "bg-primary/10 font-medium text-primary hover:bg-primary/10"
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
          </div>
        ))}
        {loading ? (
          <p className="p-2 text-muted-foreground">正在加载…</p>
        ) : historyError ? (
          <Button variant="ghost" onClick={() => refresh((x) => x + 1)}>
            加载失败，重试
          </Button>
        ) : more ? (
          <Button
            variant="ghost"
            onClick={() => load(search, records.at(-1)?.id)}
          >
            加载更多
          </Button>
        ) : (
          !records.length && (
            <p className="p-2 text-muted-foreground">
              {search ? "找不到相关作品" : "暂无创作记录"}
            </p>
          )
        )}
      </div>
    </>
  )
  return (
    <Desk
      key={selected}
      id={selected}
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
  const [legacy, setLegacy] = useState(true)
  const [versions, setVersions] = useState(false)
  const [snapshot, setSnapshot] = useState<{
    content: Content
    revision: number
  }>()
  const [focus, setFocus] = useState(draft.selected ?? "")
  const [retry, fetchAgain] = useState(0)
  const active = useRef(false)
  const generated = useRef(false)
  const [editing, setEditing] = useState(draft.edit)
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
        if (busy(row)) generated.current = true
        setRecord((old) =>
          old && old.revision === row.revision
            ? { ...row, content: old.content ?? row.content }
            : row
        )
        if (busy(row)) timer = setTimeout(load, 1300)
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
  function choose(v: string) {
    patch({ selected: v })
    setFocus(v)
  }
  function edit(v?: Content) {
    patch({ edit: v })
    setEditing(v)
  }
  const pending = !!record && busy(record)
  const c = record?.content
  const send = async (instruction: string) => {
    if (!record || pending) return
    await postChat(id, record.revision, instruction, focus)
    choose("")
    setRecord({
      ...record,
      status: "queued",
      prompt: instruction,
      activity: "正在理解修改要求",
      progress: 0,
    })
    reload()
  }
  const shown = snapshot?.content ?? editing ?? c
  const disabled = lock || pending || !!snapshot || !!editing
  const panel =
    shown?.app && record ? (
      <Application
        key={snapshot ? "v" + snapshot.revision : record.revision}
        id={id}
        content={shown}
        revision={snapshot?.revision ?? record.revision}
        patch={patch}
        currentRevision={record.revision}
        draft={draft}
        snapshot={!!snapshot}
        editing={!!editing}
        pending={pending || lock}
        apply={apply}
        focus={choose}
        edit={edit}
        back={() => setMobile(false)}
        closeSnapshot={() => setSnapshot(undefined)}
        reload={reload}
        run={run}
        repair={(message) => {
          if (
            disabled ||
            !generated.current ||
            draft.repair === record.revision ||
            !record.revision ||
            record.status !== "ready" ||
            record.turns?.at(-1)?.prompt?.startsWith("自动试学失败")
          )
            return
          generated.current = false
          patch({ repair: record.revision + 1 })
          void run(() => send("自动试学失败：" + message))
        }}
      />
    ) : null
  return (
    <>
      <Layout
        history={history}
        drawer={drawer}
        setDrawer={setDrawer}
        preview={panel}
        showPreview={mobile}
      >
        {(opener, compact) => (
          <>
            <div className="flex h-14 shrink-0 items-center gap-1 border-b px-3">
              {opener}
              <h1 className="min-w-0 flex-1 truncate px-1 text-base font-semibold">
                {versions
                  ? "历史版本"
                  : record?.title || (id ? "加载中…" : "新建课件")}
              </h1>
              {id > 0 && (
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label="新建课件"
                  onClick={() => open(0)}
                >
                  <SquarePen />
                </Button>
              )}
              {!!record?.revision && !!c?.app && (
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={versions ? "返回对话" : "历史版本"}
                  disabled={!!editing || pending}
                  onClick={() => {
                    setVersions(!versions)
                    setSnapshot(undefined)
                  }}
                >
                  {versions ? <ArrowLeft /> : <History />}
                </Button>
              )}
              {compact && panel && (
                <Button variant="secondary" onClick={() => setMobile(true)}>
                  预览
                </Button>
              )}
            </div>
            {error && (
              <div
                role="alert"
                className="flex items-center justify-between gap-2 p-3 text-destructive"
              >
                {error}
                <Button variant="outline" onClick={reload}>
                  刷新
                </Button>
              </div>
            )}
            {c && !c.app && record?.revision ? (
              <Button className="m-auto" onClick={() => setLegacy(true)}>
                编辑分页课件
              </Button>
            ) : (
              <Conversation
                {...{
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
                }}
                showVersion={(rev, content) => {
                  setSnapshot({ revision: rev, content })
                  setMobile(true)
                }}
              />
            )}
          </>
        )}
      </Layout>
      {legacy && !!record?.revision && c && !c.app && (
        <Studio
          sourceID={id}
          apply={apply}
          close={() => {
            setLegacy(false)
            reload()
          }}
        />
      )}
    </>
  )
}

import { post } from "./data"
function postChat(
  id: number,
  revision: number,
  instruction: string,
  page: string
) {
  return post("/" + id + "/chat", {
    revision,
    instruction,
    page,
    key: crypto.randomUUID(),
  })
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
          bodyClassName="flex min-h-0 flex-col"
          onOpenChange={setOpen}
        >
          <Workbench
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
