"use client"
import { useLearningRefresh } from "../use-learning-refresh"

import {
  LearningStateSelect,
  learningStates,
  CourseFilter,
  ProgressMeter,
  studyStatus,
  duration,
} from "@/features/courses/LearningProgress"
import { dueLabel, overdue } from "@/features/courses/assignment"
import type { CourseStats, Progress } from "@/features/courses/api"
import {
  ArrowRight,
  ChevronRight,
  BookOpen,
  CalendarDays,
  CheckCircle2,
  Clock3,
  Eye,
  UsersRound,
} from "lucide-react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import {
  LearnerPagination,
  LearnerSection,
  LearnerFilters,
  LearnerStatus,
} from "../learner-section"
import { Skeleton } from "@/components/ui/skeleton"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { EmptyState } from "@/components/empty-state"

import { DefaultCourseCover } from "./default-cover"
import { CourseCover } from "@/features/courses/media"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { PortalTaskAccess, PortalTaskError } from "../task-access"

type Item = Progress &
  CourseStats & {
    courseId?: number
    id: number
    title: string
    listed: boolean
    required: boolean
    library?: boolean
    deadlineAt?: string
    lessonCount: number
    coverUrl?: string
    summary?: string
  }

const defaultPageSize = 12
const gridClass =
  "grid gap-3 md:gap-4 @min-[30rem]/list:grid-cols-2 @min-[50rem]/list:grid-cols-3"
const mobileCoverHeight = "max-sm:h-[clamp(110px,calc(20vw+44px),135px)]"
const cardClass = "min-w-0 overflow-hidden rounded-[10px] bg-card"
const compactNumber = new Intl.NumberFormat("zh-CN", {
  notation: "compact",
  useGrouping: true,
  maximumFractionDigits: 1,
})

function CourseCounts({ row }: { row: Item }) {
  return (
    <>
      <span
        className={row.viewCount ? "inline-flex" : "hidden md:inline-flex"}
        title={`${row.viewCount} 次查看`}
      >
        <Eye aria-hidden />
        <span aria-hidden>{compactNumber.format(row.viewCount)}</span>
        <span className="sr-only">{row.viewCount} 次查看</span>
      </span>
      <span
        className={row.learnerCount ? "inline-flex" : "hidden md:inline-flex"}
        title={`${row.learnerCount} 人报名`}
      >
        <UsersRound aria-hidden />
        <span aria-hidden>{compactNumber.format(row.learnerCount)}</span>
        <span className="sr-only">{row.learnerCount} 人报名</span>
      </span>
    </>
  )
}

function CourseProgress({ row }: { row: Item }) {
  if (row.completedAt)
    return (
      <div className="flex items-center gap-1.5 text-[13px] text-success">
        <CheckCircle2 className="size-4" aria-hidden />
        {studyStatus(row)}
      </div>
    )
  const progress = row.progress ?? 0
  const studying =
    row.startedAt && (!row.finalExam || row.finalExam.state === "locked")
  return (
    <div
      className={cn(
        "grid gap-2 text-[13px] leading-5 tabular-nums",
        !row.startedAt && !progress && "max-md:[&_[role=progressbar]]:hidden",
        !row.listed && "grayscale"
      )}
    >
      <div className="flex items-baseline justify-between gap-2">
        <span className="text-muted-foreground">
          {studying && !row.standalone
            ? `已学 ${row.completedChapterCount ?? 0} / ${row.lessonCount} 章`
            : studyStatus(row)}
        </span>
        <span
          className={cn(
            "font-medium text-(--learner-accent)",
            !row.startedAt && !progress && "max-md:hidden"
          )}
        >
          {Math.floor(progress)}%
        </span>
      </div>
      <ProgressMeter value={progress} complete={false} />
    </div>
  )
}

function CourseCard({ row, library }: { row: Item; library: boolean }) {
  const href = `/learn/courses/${library || row.library ? "library" : "learning"}/${row.id}`
  const available = library || row.listed
  const late = !row.completedAt && overdue(row.deadlineAt)
  const coverClass = cn(
    "aspect-[2/1] w-full rounded-none",
    row.coverUrl ? "max-sm:h-[clamp(128px,34vw,150px)]" : mobileCoverHeight,
    !available && "opacity-65 grayscale"
  )
  const content = (
    <>
      <div className="relative -mx-3 md:-mx-4 md:mb-1">
        {row.coverUrl ? (
          <CourseCover source={row.coverUrl} className={coverClass} />
        ) : (
          <DefaultCourseCover
            id={row.courseId ?? row.id}
            className={coverClass}
          />
        )}
        {!library && (row.required || !row.listed) && (
          <div className="absolute top-2.5 left-2.5 flex gap-1.5">
            {row.required && (
              <LearnerStatus className="bg-black/65 text-white">
                必修
              </LearnerStatus>
            )}
            {!row.listed && <LearnerStatus>已下架</LearnerStatus>}
          </div>
        )}
      </div>
      <h3
        title={row.title}
        className={cn(
          "line-clamp-2 self-start text-[15px] leading-[22px] font-medium wrap-anywhere max-md:font-semibold",
          available
            ? "group-hover:text-(--learner-accent)"
            : "text-muted-foreground"
        )}
      >
        {row.title}
      </h3>
      {library ? (
        <p
          title={row.summary}
          className="line-clamp-2 self-start text-[13px] leading-5 wrap-anywhere whitespace-pre-line text-muted-foreground"
        >
          {row.summary}
        </p>
      ) : (
        <CourseProgress row={row} />
      )}
      <div className="mt-1 flex items-center justify-between gap-1 text-xs leading-5 text-muted-foreground">
        <div className="flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-1 max-md:gap-x-3.5 [&_svg]:size-3.5 [&_svg]:shrink-0 [&>span]:items-center [&>span]:gap-1">
          {library && (
            <span className="inline-flex">
              <BookOpen aria-hidden />
              {row.standalone ? "互动课件" : row.lessonCount + " 节"}
            </span>
          )}
          {!library && row.required ? (
            <span className={cn("inline-flex", late && "text-destructive")}>
              <CalendarDays aria-hidden />
              {late && "已逾期 · "}
              {dueLabel(row.deadlineAt, row.completedAt)}
            </span>
          ) : (
            <CourseCounts row={row} />
          )}
          {!library && row.startedAt && (
            <span
              className={cn(
                "min-w-0",
                row.studySeconds ? "inline-flex" : "hidden md:inline-flex"
              )}
            >
              <Clock3 aria-hidden />
              已学习 {duration(row.studySeconds)}
            </span>
          )}
        </div>
        {available && (
          <>
            <ArrowRight
              aria-hidden
              className="size-4 shrink-0 group-hover:text-(--learner-accent) max-md:hidden"
            />
            <ChevronRight aria-hidden className="size-4 shrink-0 md:hidden" />
          </>
        )}
      </div>
    </>
  )
  const bodyClass =
    "row-span-4 grid min-w-0 grid-rows-subgrid gap-y-1.5 px-3 pb-3 md:gap-y-2 md:px-4 md:pb-4"
  return (
    <li
      className={cn(
        cardClass,
        "row-span-4 grid grid-rows-subgrid",
        available &&
          "group transition-[background-color,border-color,box-shadow] focus-within:ring-2 focus-within:ring-ring hover:ring-1 hover:ring-(--learner-accent)/35 motion-reduce:transition-none"
      )}
    >
      {available ? (
        <Link
          href={href}
          target={library ? "_blank" : undefined}
          rel={library ? "noopener noreferrer" : undefined}
          className={cn(bodyClass, "focus-visible:outline-none")}
          aria-label={library ? undefined : `查看课程 · ${row.title}`}
        >
          {content}
        </Link>
      ) : (
        <div className={bodyClass}>{content}</div>
      )}
    </li>
  )
}

function CourseGridLoading({
  label,
  library,
}: {
  label: string
  library: boolean
}) {
  return (
    <div
      role="status"
      aria-label={`正在加载${label}`}
      className={cn(
        gridClass,
        "motion-reduce:[&_[data-slot=skeleton]]:animate-none"
      )}
    >
      {Array.from({ length: defaultPageSize }, (_, i) => (
        <div key={i} aria-hidden className={cardClass}>
          <Skeleton
            className={cn(
              "aspect-[2/1] w-full rounded-none",
              mobileCoverHeight
            )}
          />
          <div className="grid gap-3 p-4">
            <Skeleton className="h-5 w-3/4" />
            <Skeleton className={library ? "h-10" : "h-8"} />
            <Skeleton className="mt-1 h-5 w-2/3" />
          </div>
        </div>
      ))}
    </div>
  )
}

function Group({
  group,
  state = "",
  kind = "",
  keyword = "",
  categoryId = "",
}: {
  group: "library" | "mine"
  state?: string
  kind?: string
  categoryId?: string
  keyword?: string
}) {
  const paging = useDashboardPagedList<Item>(
    `/courses?group=${group}&state=${state}&kind=${kind}&keyword=${encodeURIComponent(keyword)}${categoryId ? "&categoryId=" + encodeURIComponent(categoryId) : ""}`,
    defaultPageSize
  )
  useLearningRefresh(paging.reload, "/courses")
  const library = group === "library"
  const title = library ? "开放课程" : "我的课程"
  return (
    <>
      <div>
        {paging.error ? (
          <PortalTaskError error={paging.error} retry={paging.reload} />
        ) : paging.loading ? (
          <CourseGridLoading label={title} library={library} />
        ) : !paging.rows.length ? (
          <EmptyState
            text={
              keyword
                ? "未找到匹配的课程"
                : categoryId
                  ? "该分类暂无开放课程"
                  : state || kind
                    ? "没有符合条件的课程"
                    : `暂无${title}`
            }
            action={
              keyword ? (
                <Button
                  variant="outline"
                  onClick={() =>
                    window.history.replaceState(
                      null,
                      "",
                      libraryPath(categoryId, "")
                    )
                  }
                >
                  清除搜索
                </Button>
              ) : undefined
            }
          />
        ) : (
          <ul className={gridClass}>
            {paging.rows.map((row) => (
              <CourseCard
                key={(row.library ? "library" : "learning") + row.id}
                row={row}
                library={library}
              />
            ))}
          </ul>
        )}
      </div>
      <LearnerPagination
        unboxed
        label={title}
        page={paging.page}
        total={paging.total}
        pageSize={paging.size}
        loading={paging.loading}
        onPageChange={paging.setPage}
      />
    </>
  )
}

const coursesPath = "/learn/courses"

function libraryPath(category: string, keyword: string) {
  const query = new URLSearchParams()
  if (category) query.set("categoryId", category)
  if (keyword) query.set("q", keyword)
  return query.size ? coursesPath + "?" + query : coursesPath
}

export function CourseList() {
  const params = useSearchParams()
  return (
    <PortalTaskAccess
      path={params.size ? coursesPath + "?" + params : coursesPath}
      label="课程"
    >
      <CourseNavigation
        library={params.get("tab") !== "mine"}
        categoryId={params.get("categoryId") || ""}
        keyword={params.get("q") || ""}
      />
    </PortalTaskAccess>
  )
}

function CourseNavigation({
  library,
  categoryId,
  keyword,
}: {
  library: boolean
  categoryId: string
  keyword: string
}) {
  const params = useSearchParams()
  const state =
    learningStates.find((item) => item.value === params.get("state"))?.value ??
    ""
  const type = params.get("kind")
  const kind = type === "required" || type === "optional" ? type : ""
  function changeFilter(key: "state" | "kind", value: string) {
    const url = new URL(location.href)
    if (value) url.searchParams.set(key, value)
    else url.searchParams.delete(key)
    window.history.replaceState(null, "", url)
  }
  const categories = useResource<{ id: number; name: string }[]>(
    "/courses/categories"
  )
  const choices = [
    { value: "", label: "全部分类" },
    ...(categories.data ?? []).map(({ id, name }) => ({
      value: String(id),
      label: name,
    })),
  ]
  const tabClass =
    "flex min-h-11 md:min-h-12 items-center border-b-2 border-transparent text-sm md:text-[15px] font-medium text-muted-foreground hover:text-foreground aria-[current=page]:border-primary aria-[current=page]:font-semibold aria-[current=page]:text-(--learner-accent)"
  return (
    <LearnerSection
      unboxed
      headerClassName="course-toolbar md:@max-[40rem]/list:flex-col md:@max-[40rem]/list:items-start md:@max-[40rem]/list:pb-3"
      heading="h1"
      title="课程"
      tabs={
        <nav aria-label="课程" className="flex gap-6">
          <Link
            href={libraryPath("", keyword)}
            aria-current={library ? "page" : undefined}
            className={tabClass}
          >
            全部课程
          </Link>
          <Link
            href={coursesPath + "?tab=mine"}
            aria-current={!library ? "page" : undefined}
            className={tabClass}
          >
            我的课程
          </Link>
        </nav>
      }
      filters={
        library ? (
          <LearnerFilters
            mobileSearchBar
            searchLabel="搜索课程"
            keyword={keyword}
            onSearch={(value) =>
              window.history.replaceState(
                null,
                "",
                libraryPath(categoryId, value)
              )
            }
            filterLabel="课程分类"
            choices={choices}
            value={categoryId}
            onFilter={(value) =>
              window.history.pushState(null, "", libraryPath(value, keyword))
            }
          />
        ) : (
          <div className="course-filters grid grid-cols-2 gap-2 pt-1 pb-2.5 md:py-0">
            <CourseFilter
              label="课程类型"
              options={[
                { value: "", label: "全部类型" },
                { value: "required", label: "必修课程" },
                { value: "optional", label: "选修课程" },
              ]}
              value={kind}
              onChange={(value) => changeFilter("kind", value)}
              className={cn(
                "min-h-9 w-full text-[13px] leading-5 md:min-h-[34px] md:w-34",
                kind && "max-md:text-(--learner-accent)"
              )}
            />
            <LearningStateSelect
              value={state}
              onChange={(value) => changeFilter("state", value)}
              className={cn(
                "min-h-9 w-full text-[13px] leading-5 md:min-h-[34px] md:w-34",
                state && "max-md:text-(--learner-accent)"
              )}
            />
          </div>
        )
      }
    >
      {library && categories.error && (
        <div className="px-3 pt-3 md:px-5 md:pt-4">
          <PortalTaskError error={categories.error} retry={categories.reload} />
        </div>
      )}
      {library ? (
        <Group group="library" categoryId={categoryId} keyword={keyword} />
      ) : (
        <Group group="mine" state={state} kind={kind} />
      )}
    </LearnerSection>
  )
}
