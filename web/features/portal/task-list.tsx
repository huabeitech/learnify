"use client"

import { useCallback, useEffect, useRef, useState, type ReactNode } from "react"
import Link from "next/link"
import { FileText, LoaderCircle } from "lucide-react"
import { errorMessage, request } from "@/api/client"
import { EmptyState } from "@/components/empty-state"
import { LearnerSection, LearnerStatus } from "./learner-section"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { useLearningRefresh } from "./use-learning-refresh"
import type { PageResult } from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"
import { Skeleton } from "@/components/ui/skeleton"
import { PortalTaskError } from "./task-access"

const pageSize = 10
type TaskIdentity = { id: string | number }

// Tasks can move between groups. On return, refresh all previously visible pages.
async function fetchTasks<T extends TaskIdentity>(
  url: string,
  signal: AbortSignal,
  depth: number,
  previous?: PageResult<T>
) {
  const rows = new Map(previous?.items.map((row) => [row.id, row]))
  let page = previous ? depth + 1 : 1
  while (true) {
    const result = await request<PageResult<T>>(`${url}&page=${page}`, {
      signal,
      cache: "no-store",
    })
    signal.throwIfAborted()
    for (const row of result.items) rows.set(row.id, row)
    const hasMore = result.items.length > 0 && page * pageSize < result.total
    if (page >= depth || !hasMore)
      return { items: [...rows.values()], total: result.total, hasMore, page }
    page++
  }
}

function useTaskGroup<T extends TaskIdentity>(
  path: string,
  group: "active" | "other"
) {
  const url = `${path}?group=${group}&pageSize=${pageSize}`
  const controller = useRef<AbortController | null>(null)
  const depth = useRef(1)
  const [data, setData] = useState<PageResult<T> & { hasMore: boolean }>()
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState("")
  const [moreError, setMoreError] = useState("")
  const load = useCallback(
    (previous?: PageResult<T>) => {
      controller.current?.abort()
      const current = new AbortController()
      controller.current = current
      void fetchTasks(url, current.signal, depth.current, previous)
        .then((result) => {
          if (current.signal.aborted) return
          depth.current = result.page
          setError("")
          setMoreError("")
          setData(result)
        })
        .catch((cause) => {
          if (current.signal.aborted) return
          const report = previous ? setMoreError : setError
          report(errorMessage(cause, "加载失败，请重试"))
        })
        .finally(() => {
          if (!current.signal.aborted) {
            controller.current = null
            setLoadingMore(false)
          }
        })
    },
    [url]
  )
  const reload = useCallback(() => void load(), [load])
  useLearningRefresh(
    reload,
    path === "/practices" ? "/practice-records" : "/exam-records"
  )
  useEffect(() => {
    reload()
    return () => controller.current?.abort()
  }, [reload])

  return {
    first: { data, loading: !data && !error, error, reload },
    rows: data?.items ?? [],
    hasMore: data?.hasMore,
    loadedMore: !!data && data.items.length > pageSize,
    loadingMore,
    error: moreError,
    loadMore: () => {
      if (controller.current || !data) return
      setLoadingMore(true)
      setMoreError("")
      void load(data)
    },
  }
}

function TaskGroup<T extends TaskIdentity>({
  title,
  list,
  renderRow,
}: {
  title: string
  list: ReturnType<typeof useTaskGroup<T>>
  renderRow: (row: T, groupTitle: string) => ReactNode
}) {
  if (!list.first.loading && !list.first.error && !list.rows.length) return null

  return (
    <LearnerSection title={title}>
      {list.first.loading ? (
        <div
          role="status"
          aria-label={`正在加载${title}`}
          className="flex min-h-20 items-center justify-between gap-4 px-4 md:px-5"
        >
          <div className="grid flex-1 gap-2">
            <Skeleton className="h-4 w-1/3" />
            <Skeleton className="h-3 w-1/2" />
          </div>
          <Skeleton className="h-8 w-22" />
        </div>
      ) : list.first.error ? (
        <div className="p-4">
          <PortalTaskError error={list.first.error} retry={list.first.reload} />
        </div>
      ) : (
        <ul
          className="divide-y divide-(--list-line) px-3.5 md:px-5"
          aria-busy={list.loadingMore}
        >
          {list.rows.map((row) => (
            <li key={row.id}>{renderRow(row, title)}</li>
          ))}
        </ul>
      )}
      {(list.hasMore || list.loadedMore) && !list.first.error && (
        <>
          <Separator className="bg-(--learner-border)" />
          <div className="flex min-h-14 flex-wrap items-center justify-center gap-3 px-3.5 py-3 md:min-h-18">
            {list.error && (
              <p role="alert" className="text-sm text-destructive">
                {list.error}
              </p>
            )}
            {list.hasMore ? (
              <Button
                variant="outline"
                aria-disabled={list.loadingMore || undefined}
                onClick={list.loadMore}
                className={cn(
                  "learner-action w-full border-(--learner-control-border) text-(--learner-accent) md:h-11 md:w-36",
                  list.loadingMore &&
                    "bg-(--answer-feedback) text-(--learner-muted)"
                )}
              >
                {list.loadingMore && (
                  <LoaderCircle
                    data-icon="inline-start"
                    className="motion-safe:animate-spin"
                  />
                )}
                {list.loadingMore
                  ? "加载中…"
                  : list.error
                    ? "重试"
                    : "加载更多"}
              </Button>
            ) : (
              <p role="status" className="text-sm text-(--learner-muted)">
                已加载全部
              </p>
            )}
          </div>
        </>
      )}
    </LearnerSection>
  )
}

export function LearnerTaskList<T extends TaskIdentity>({
  path,
  label,
  activeTitle,
  description,
  renderRow,
}: {
  path: string
  label: "练习" | "考试"
  activeTitle: string
  description?: string
  renderRow: (row: T, groupTitle: string) => ReactNode
}) {
  const active = useTaskGroup<T>(path, "active")
  const other = useTaskGroup<T>(path, "other")
  const empty = [active, other].every(
    ({ first }) => first.data && !first.error && !first.data.total
  )

  return (
    <div className="flex flex-col gap-3 md:gap-4">
      <h1 className="sr-only">我的{label}</h1>
      {empty ? (
        <EmptyState
          text={label === "考试" ? "暂无可参加的考试" : "暂无可查看的练习"}
          description={description}
          icon={<FileText aria-hidden="true" className="size-5" />}
          className="min-h-50 bg-card md:min-h-56 [&>div:first-child]:border-0 [&>div:first-child]:bg-(--learner-tint) [&>div:first-child]:text-(--learner-accent) [&>p:first-of-type]:text-lg [&>p:first-of-type]:font-semibold"
        />
      ) : (
        <>
          <TaskGroup title={activeTitle} list={active} renderRow={renderRow} />
          <TaskGroup
            title={`其他${label}`}
            list={other}
            renderRow={renderRow}
          />
        </>
      )}
    </div>
  )
}

export function learnerDate(value?: string | null) {
  if (!value) return { date: "长期有效", time: undefined }
  const date = new Date(value)
  return {
    date: `${date.getMonth() + 1} 月 ${date.getDate()} 日`,
    time: new Intl.DateTimeFormat("zh-CN", {
      hour: "2-digit",
      minute: "2-digit",
      hourCycle: "h23",
    }).format(date),
  }
}

export function LearnerTaskRow({
  href,
  newTab,
  highlightOnHover = true,
  title,
  status,
  tone,
  date,
  time,
  meta,
  progress,
  action,
  actionType = "entry",
}: {
  href?: string
  newTab?: boolean
  highlightOnHover?: boolean
  title: string
  status?: string
  tone?: "active" | "warning" | "success"
  date: string
  time?: string
  meta: string
  progress?: { value: number; total: number }
  action: string
  actionType?: "entry" | "primary" | "history"
}) {
  return (
    <div
      className={cn(
        "relative -mx-3.5 grid min-h-20 grid-cols-[minmax(0,1fr)_auto] items-start gap-x-2 gap-y-1 px-3.5 py-2.5 md:-mx-5 md:px-5 @2xl/list:grid-cols-[7.75rem_minmax(0,1fr)_auto_auto] @2xl/list:items-center @2xl/list:gap-x-[22px] @2xl/list:py-3",
        highlightOnHover && "hover:bg-(--list-hover)"
      )}
    >
      <div className="col-start-1 row-start-3 self-end text-xs text-(--learner-muted) @2xl/list:row-span-2 @2xl/list:row-start-1 @2xl/list:self-center @2xl/list:pr-3">
        <span className="@2xl/list:block @2xl/list:text-sm">{date}</span>
        {time && (
          <span className="ml-1.5 @2xl/list:mt-1 @2xl/list:ml-0 @2xl/list:block @2xl/list:text-[13px]">
            {time}
          </span>
        )}
      </div>
      <div className="col-start-1 row-span-2 row-start-1 flex min-w-0 flex-col gap-1 @2xl/list:col-start-2 @2xl/list:gap-2 @min-[54rem]/list:grid @min-[54rem]/list:grid-cols-[minmax(0,1fr)_minmax(13rem,42%)] @min-[54rem]/list:items-center">
        <h3 className="text-[15px] font-medium wrap-anywhere">{title}</h3>
        <div className="flex min-w-0 flex-wrap items-center gap-x-5 gap-y-1 text-[13px] text-(--learner-muted) @max-2xl/list:flex-col @max-2xl/list:items-start @min-[54rem]/list:flex-col @min-[54rem]/list:items-start">
          {meta}
          {progress && (
            <progress
              aria-label="作答进度"
              value={progress.value}
              max={Math.max(1, progress.total)}
              className="h-1.5 w-full max-w-44 appearance-none overflow-hidden rounded-md bg-muted [&::-moz-progress-bar]:bg-(--learner-accent) [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:rounded-md [&::-webkit-progress-value]:bg-(--learner-accent)"
            />
          )}
        </div>
      </div>
      {status && (
        <LearnerStatus
          tone={tone}
          className="col-start-2 row-start-1 justify-self-end @2xl/list:col-start-3 @2xl/list:row-span-2"
        >
          {status}
        </LearnerStatus>
      )}
      {href && (
        <Button
          variant={
            actionType === "primary"
              ? "default"
              : actionType === "entry"
                ? "outline"
                : "secondary"
          }
          nativeButton={false}
          render={
            <Link
              href={href}
              target={newTab ? "_blank" : undefined}
              rel={newTab ? "noopener noreferrer" : undefined}
            />
          }
          aria-label={`${action} · ${title}`}
          className="col-start-2 row-span-2 row-start-2 h-8 min-w-22 self-end px-3 text-[13px] leading-5 after:absolute after:inset-0 @2xl/list:col-start-4 @2xl/list:row-start-1 @2xl/list:w-26 @2xl/list:self-center md:@2xl/list:h-[34px]"
        >
          {action}
        </Button>
      )}
    </div>
  )
}
