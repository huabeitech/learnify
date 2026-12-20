"use client"

import { Suspense, useEffect, useState, type ReactNode } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { ArrowRight, CircleAlert, History, Search } from "lucide-react"

import { useAccount } from "@/components/account-provider"
import { useIsMobile } from "@/hooks/use-mobile"
import { ExamRecords, type ExamRecord } from "./exam-record-grid"
import type { PracticeRecord } from "@/api/practices"
import { EmptyState } from "@/components/empty-state"
import { ListPagination } from "@/components/list-pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import {
  useResource,
  type PageResult,
  type useDashboardPagedList,
} from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"

const practiceStatuses = [
  { value: "all", label: "全部状态" },
  { value: "active", label: "进行中" },
  { value: "completed", label: "已完成" },
  { value: "stopped", label: "已停止作答" },
]

const examStatuses = [
  { value: "all", label: "全部状态" },
  { value: "in_progress", label: "考试中" },
  { value: "manual", label: "已交卷" },
  { value: "forced", label: "切屏强制交卷" },
  { value: "timeout", label: "已自动交卷" },
]
const clockFormat = new Intl.DateTimeFormat("zh-CN", {
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
})
function activityTime(r: PracticeRecord) {
  return r.lastAnsweredAt ?? r.startedAt
}
function dayGroups(items: PracticeRecord[]) {
  const groups = new Map<string, PracticeRecord[]>()
  for (const r of items) {
    const key = new Date(activityTime(r)).toDateString()
    const existing = groups.get(key)
    if (existing) existing.push(r)
    else groups.set(key, [r])
  }
  return groups
}
function DateHeading({ date }: { date: Date }) {
  const today = new Date(),
    yesterday = new Date(today)
  yesterday.setDate(today.getDate() - 1)
  const day = date.toDateString()
  const relative =
    day === today.toDateString()
      ? "今天"
      : day === yesterday.toDateString()
        ? "昨天"
        : ""
  const label = date.toLocaleDateString("zh-CN", {
    year: date.getFullYear() === today.getFullYear() ? undefined : "numeric",
    month: "long",
    day: "numeric",
  })
  return (
    <h2 className="flex min-h-9 items-center gap-3 rounded-sm bg-muted px-3 text-sm font-semibold">
      {relative || label}
      <span className="text-xs font-normal text-muted-foreground">
        {relative
          ? label
          : date.toLocaleDateString("zh-CN", { weekday: "long" })}
      </span>
    </h2>
  )
}

function positiveNumber(value: string | null, fallback: number, max: number) {
  const number = Number(value)
  return Number.isSafeInteger(number) && number >= 1 && number <= max
    ? number
    : fallback
}

function replaceFilters(values: Record<string, string>) {
  const url = new URL(window.location.href)
  for (const [name, value] of Object.entries(values)) {
    if (value) url.searchParams.set(name, value)
    else url.searchParams.delete(name)
  }
  if (url.href !== window.location.href)
    window.history.replaceState(null, "", url)
}

export function LearnerRecords({ exam }: { exam: boolean }) {
  const { profile } = useAccount()
  const compact = useIsMobile(1023)
  const grid = exam && !compact
  return (
    <section
      className={cn(
        "flex min-h-80 min-w-0 flex-col rounded-md bg-background p-3 md:px-6 md:py-5",
        grid && "flex-1"
      )}
    >
      <h1 className="sr-only">{exam ? "考试" : "练习"}记录</h1>
      <Suspense
        key={profile?.id ?? profile?.username}
        fallback={<RecordsSkeleton />}
      >
        {exam ? (
          <Records<ExamRecord>
            exam
            grid={grid}
            renderList={(list) => <ExamRecords grid={grid} list={list} />}
          />
        ) : (
          <Records<PracticeRecord>
            exam={false}
            renderList={(list) => <PracticeRecordList list={list} />}
          />
        )}
      </Suspense>
    </section>
  )
}

function Records<T>({
  exam,
  grid = false,
  renderList,
}: {
  exam: boolean
  grid?: boolean
  renderList: (list: ReturnType<typeof useDashboardPagedList<T>>) => ReactNode
}) {
  const statuses = exam ? examStatuses : practiceStatuses
  const kind = exam ? "考试" : "练习"
  const section = exam ? "exam-records" : "practice-records"
  const params = useSearchParams()
  const keyword = (params.get("keyword") ?? "").trim()
  const status =
    statuses.find(({ value }) => value === params.get("status")) ?? statuses[0]
  const page = positiveNumber(params.get("page"), 1, 2147483647)
  const size = positiveNumber(params.get("pageSize"), 10, 100)
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(size),
  })
  if (keyword) query.set("keyword", keyword)
  if (status.value !== "all") query.set("status", status.value)

  const [input, setInput] = useState({ keyword, draft: keyword })
  if (input.keyword !== keyword) setInput({ keyword, draft: keyword })
  const draft = input.draft

  useEffect(() => {
    if (draft.trim() === keyword) return
    const timer = window.setTimeout(
      () => replaceFilters({ keyword: draft.trim(), page: "" }),
      300
    )
    return () => window.clearTimeout(timer)
  }, [draft, keyword])

  const { data, error, loading, reload } = useResource<PageResult<T>>(
    `/${section}?${query}`
  )
  useEffect(() => {
    if (!exam) return
    function refreshOnReturn() {
      if (document.visibilityState === "visible") reload()
    }
    document.addEventListener("visibilitychange", refreshOnReturn)
    return () =>
      document.removeEventListener("visibilitychange", refreshOnReturn)
  }, [exam, reload])
  const total = data?.total ?? 0
  const last = Math.max(1, Math.ceil(total / size))
  const outOfRange = !loading && Boolean(data) && page > last
  useEffect(() => {
    if (outOfRange) replaceFilters({ page: last === 1 ? "" : String(last) })
  }, [last, outOfRange])

  useEffect(() => {
    if (loading || outOfRange || !data) return
    const state = window.history.state
    if (typeof state?.learnerRecordsScroll !== "number") return
    window.scrollTo({ top: state.learnerRecordsScroll, behavior: "instant" })
    window.history.replaceState({ ...state, learnerRecordsScroll: null }, "")
  }, [data, loading, outOfRange])

  const list: ReturnType<typeof useDashboardPagedList<T>> = {
    data,
    error,
    loading,
    reload,
    rows: data?.items ?? [],
    total,
    page,
    size,
    last,
    setPage: (value) =>
      replaceFilters({ page: value === 1 ? "" : String(value) }),
    setSize: (value) =>
      replaceFilters({
        page: "",
        pageSize: value === 10 ? "" : String(value),
      }),
  }
  const filtered = Boolean(keyword || status.value !== "all")

  return (
    <>
      <header className="flex min-w-0 gap-2 pb-4 max-[375px]:flex-col md:pb-5">
        <form
          role="search"
          className="relative min-w-0 flex-1 md:max-w-74"
          onSubmit={(event) => {
            event.preventDefault()
            if (draft.trim() !== keyword)
              replaceFilters({ keyword: draft.trim(), page: "" })
          }}
        >
          <Search
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <Input
            aria-label={`搜索${kind}名称`}
            type="search"
            placeholder={`搜索${kind}名称`}
            value={draft}
            onChange={(event) =>
              setInput({ keyword, draft: event.target.value })
            }
            className="h-11 pl-8 text-base md:h-9 md:text-sm"
          />
        </form>
        <Select
          value={status.value}
          onValueChange={(value) =>
            replaceFilters({
              status: value === "all" ? "" : (value ?? ""),
              page: "",
            })
          }
        >
          <SelectTrigger
            aria-label={`${kind}状态`}
            className="min-h-11 min-w-24 md:min-h-9"
          >
            <SelectValue>{status.label}</SelectValue>
          </SelectTrigger>
          <SelectContent align="end" alignItemWithTrigger={false}>
            <SelectGroup>
              {statuses.map(({ value, label }) => (
                <SelectItem
                  className="min-h-11 md:min-h-8"
                  key={value}
                  value={value}
                >
                  {label}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      </header>
      <div
        className={cn(
          "min-w-0",
          grid && "min-h-60 flex-1",
          grid && Boolean(data?.items.length) && "[contain:size]"
        )}
      >
        {!grid && (loading || outOfRange) ? (
          <RecordsSkeleton />
        ) : error ? (
          <EmptyState
            text={<span role="alert">{kind}记录加载失败</span>}
            icon={
              <CircleAlert
                className="size-5 text-destructive"
                aria-hidden="true"
              />
            }
            action={
              <Button
                variant="outline"
                className="min-h-11 md:min-h-9"
                onClick={reload}
              >
                重试
              </Button>
            }
            className="min-h-70 bg-transparent"
          />
        ) : !loading && !outOfRange && !data?.items.length ? (
          <EmptyState
            text={filtered ? "没有符合条件的记录" : `还没有${kind}记录`}
            icon={
              filtered ? (
                <Search className="size-5" aria-hidden="true" />
              ) : (
                <History className="size-5" aria-hidden="true" />
              )
            }
            action={
              filtered ? (
                <Button
                  variant="outline"
                  className="min-h-11 md:min-h-9"
                  onClick={() => {
                    setInput({ keyword, draft: "" })
                    replaceFilters({ keyword: "", status: "", page: "" })
                  }}
                >
                  清除筛选
                </Button>
              ) : (
                <Button
                  variant="outline"
                  className="min-h-11 md:min-h-9"
                  nativeButton={false}
                  render={
                    <Link href={exam ? "/learn/exams" : "/learn/practice"} />
                  }
                >
                  前往{kind}
                  <ArrowRight data-icon="inline-end" aria-hidden="true" />
                </Button>
              )
            }
            className="min-h-70 bg-transparent"
          />
        ) : (
          renderList(list)
        )}
      </div>
      {!grid && !loading && !error && !outOfRange && last > 1 && (
        <footer
          aria-label={kind + "记录分页"}
          className="border-t py-4 max-[375px]:[&_[data-slot=select-trigger]]:w-full max-lg:[&_button]:min-h-11"
        >
          <ListPagination
            page={page}
            total={total}
            pageSize={size}
            onPageChange={list.setPage}
            onPageSizeChange={list.setSize}
          />
        </footer>
      )}
    </>
  )
}

function PracticeRecordList({
  list,
}: {
  list: ReturnType<typeof useDashboardPagedList<PracticeRecord>>
}) {
  const { rows } = list
  return (
    <>
      {Array.from(dayGroups(rows), ([day, items]) => (
        <section key={day} className="mb-2">
          <DateHeading date={new Date(activityTime(items[0]))} />
          <ul className="divide-y">
            {items.map((r) => (
              <RecordRow key={r.id} record={r} />
            ))}
          </ul>
        </section>
      ))}
    </>
  )
}
function RecordRow({ record: r }: { record: PracticeRecord }) {
  const active = !r.completed && r.canAnswer
  const status = r.completed
    ? "已完成"
    : active
      ? "进行中"
      : r.expired
        ? "已截止"
        : "已停止作答"
  const iteration = `第 ${r.round} 轮${r.completed && r.expired ? " · 已截止" : ""}`
  const action = r.completed
    ? "查看结果"
    : active
      ? "继续练习"
      : r.answered
        ? "回看作答"
        : ""
  const href = `/learn/practice/${r.id}?mode=answer`
  const result = (
    <div className="w-48 max-w-full">
      <div className="flex flex-wrap items-center gap-x-2">
        <span className="font-medium text-foreground">
          已答 {r.answered} / {r.count} 题
        </span>
        {r.completed && (
          <span className="text-xs text-success">首次答对 {r.correct} 题</span>
        )}
      </div>
      <progress
        aria-label="作答进度"
        value={r.answered}
        max={Math.max(1, r.count)}
        className={cn(
          "mt-2 block h-1 w-full appearance-none overflow-hidden rounded-md bg-muted [&::-moz-progress-bar]:bg-current [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:bg-current",
          r.completed
            ? "text-success"
            : active
              ? "text-primary"
              : "text-muted-foreground"
        )}
      />
    </div>
  )

  const time = activityTime(r)
  return (
    <li className="grid min-h-33 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-3 py-3 text-sm lg:min-h-[83px] lg:grid-cols-[76px_minmax(0,1.3fr)_minmax(0,1fr)_100px] lg:px-2">
      <time
        dateTime={time}
        className="col-start-2 row-start-1 self-start justify-self-end text-xs whitespace-nowrap text-muted-foreground tabular-nums lg:col-start-1 lg:self-center lg:justify-self-start"
      >
        <span className="sr-only">
          {r.lastAnsweredAt ? "最近作答 " : "开始练习 "}
        </span>
        {clockFormat.format(new Date(time))}
      </time>
      <div className="col-start-1 row-start-1 min-w-0 lg:col-start-2">
        <h3 className="text-base font-semibold wrap-anywhere">{r.title}</h3>
        <div className="mt-1.5 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <Badge
            variant="secondary"
            className={cn(
              "rounded-sm",
              active && "bg-(--nav-selected-bg) text-(--nav-selected-text)",
              r.completed && "bg-success/10 text-success"
            )}
          >
            {status}
          </Badge>
          {iteration}
        </div>
      </div>
      <div className="col-start-1 row-start-2 text-sm text-muted-foreground tabular-nums lg:col-start-3 lg:row-start-1">
        {result}
      </div>
      {action && (
        <Button
          nativeButton={false}
          variant={active ? "default" : "secondary"}
          className="col-start-2 row-start-2 h-11 min-w-23 justify-self-end lg:col-start-4 lg:row-start-1 lg:h-9 lg:w-full"
          aria-label={`${action}：${r.title}，${iteration}`}
          render={
            <Link
              href={href}
              onNavigate={() =>
                window.history.replaceState(
                  {
                    ...window.history.state,
                    learnerRecordsScroll: window.scrollY,
                  },
                  ""
                )
              }
            />
          }
        >
          {action}
        </Button>
      )}
    </li>
  )
}
function RecordsSkeleton() {
  return (
    <div role="status" aria-label="正在加载记录" className="space-y-4">
      <Skeleton className="h-9 w-full" />
      {[1, 2, 3].map((i) => (
        <div
          key={i}
          className="flex min-h-20 items-center justify-between border-b"
        >
          <Skeleton className="h-5 w-2/5" />
          <Skeleton className="h-9 w-23" />
        </div>
      ))}
    </div>
  )
}
