"use client"

import { Suspense, useEffect, useState } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { ArrowRight, CircleAlert, History, Search } from "lucide-react"

import { useAccount } from "@/components/account-provider"
import type { PracticeRecord } from "@/api/practices"
import { EmptyState } from "@/components/empty-state"

import {
  LearnerPagination,
  LearnerFilters,
  LearnerSection,
} from "../learner-section"
import { CourseFilter } from "@/features/courses/LearningProgress"
import { ExamRecordRow, PracticeRecordRow, type ExamRecord } from "./record-row"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { useResource, type PageResult } from "@/hooks/use-dashboard-paged-list"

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
type LearnerRecord = PracticeRecord | ExamRecord
function activityTime(r: LearnerRecord) {
  return "lastAnsweredAt" in r ? (r.lastAnsweredAt ?? r.startedAt) : r.startedAt
}
function dayGroups(items: LearnerRecord[]) {
  const groups = new Map<string, LearnerRecord[]>()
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
  return (
    <Suspense
      key={profile?.id ?? profile?.username}
      fallback={<RecordsSkeleton />}
    >
      <LearnerRecordList exam={exam} />
    </Suspense>
  )
}

function LearnerRecordList({ exam }: { exam: boolean }) {
  const statuses = exam ? examStatuses : practiceStatuses
  const kind = exam ? "考试" : "练习"
  const section = exam ? "exam-records" : "practice-records"
  const params = useSearchParams()
  const source = exam ? params.get("source") || "" : ""
  const keyword = (params.get("keyword") ?? "").trim()
  const status =
    statuses.find(({ value }) => value === params.get("status")) ?? statuses[0]
  const page = positiveNumber(params.get("page"), 1, 2147483647)
  const size = positiveNumber(params.get("pageSize"), 10, 100)
  const query = new URLSearchParams({
    page: String(page),
    pageSize: String(size),
  })
  if (source) query.set("source", source)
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

  const { data, error, loading, reload } = useResource<
    PageResult<LearnerRecord>
  >(`/${section}?${query}`)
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

  const filtered = Boolean(keyword || source || status.value !== "all")

  return (
    <LearnerSection
      heading="h1"
      title={kind + "记录"}
      filters={
        <div className="flex flex-wrap items-center gap-x-2 max-md:flex-col max-md:items-stretch">
          <LearnerFilters
            searchLabel={`搜索${kind}名称`}
            keyword={draft}
            onSearch={(draft) => setInput({ keyword, draft })}
            onSubmit={() => {
              if (draft.trim() !== keyword)
                replaceFilters({ keyword: draft.trim(), page: "" })
            }}
            filterLabel={kind + "状态"}
            choices={statuses}
            value={status.value}
            onFilter={(value) =>
              replaceFilters({ status: value === "all" ? "" : value, page: "" })
            }
          />
          {exam && (
            <CourseFilter
              label="考试来源"
              className="max-md:mb-3 max-md:h-11 max-md:w-full md:h-9"
              options={[
                { value: "", label: "全部来源" },
                { value: "course", label: "课程考核" },
                { value: "exam", label: "普通考试" },
              ]}
              value={source}
              onChange={(value) => replaceFilters({ source: value, page: "" })}
            />
          )}
        </div>
      }
    >
      <div className="px-4 pt-4 md:px-6">
        {loading || outOfRange ? (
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
        ) : !data?.items.length ? (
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
                    replaceFilters({
                      keyword: "",
                      status: "",
                      source: "",
                      page: "",
                    })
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
          Array.from(dayGroups(data.items), ([day, items]) => (
            <section key={day} className="mb-2">
              <DateHeading date={new Date(activityTime(items[0]))} />
              <ul className="divide-y">
                {items.map((r) =>
                  "examId" in r ? (
                    <ExamRecordRow key={r.id} record={r} />
                  ) : (
                    <PracticeRecordRow key={r.id} record={r} />
                  )
                )}
              </ul>
            </section>
          ))
        )}
      </div>
      {!loading && !error && !outOfRange && (
        <LearnerPagination
          label={kind + "记录"}
          page={page}
          total={total}
          pageSize={size}
          onPageChange={(value) =>
            replaceFilters({ page: value === 1 ? "" : String(value) })
          }
          onPageSizeChange={(value) =>
            replaceFilters({
              page: "",
              pageSize: value === 10 ? "" : String(value),
            })
          }
        />
      )}
    </LearnerSection>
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
