"use client"
import { useLearningRefresh } from "../use-learning-refresh"
import { useState } from "react"
import {
  LearningStateSelect,
  CourseFilter,
  ProgressMeter,
  studyStatus,
  duration,
} from "@/features/courses/LearningProgress"
import { dueLabel, overdue } from "@/features/courses/assignment"
import type { Progress } from "@/features/courses/api"
import {
  ArrowRight,
  BookOpen,
  CalendarDays,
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
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { EmptyState } from "@/components/empty-state"

import type { CourseStats } from "@/features/courses/api"
import { CourseCover } from "@/features/courses/media"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import {
  PortalTaskAccess,
  PortalTaskError,
  PortalTaskLoading,
} from "../task-access"

type Item = Progress &
  CourseStats & {
    id: number
    title: string
    listed: boolean
    required: boolean
    library?: boolean
    deadlineAt?: string
    standalone?: boolean
    lessonCount: number
    coverUrl?: string
    summary?: string
  }

function CourseCard({ row, library }: { row: Item; library: boolean }) {
  const href = `/learn/courses/${library || row.library ? "library" : "learning"}/${row.id}`
  const available = library || row.listed
  const late = !row.completedAt && overdue(row.deadlineAt)
  const progress = row.progress ?? 0
  return (
    <li
      className={cn(
        "group relative flex min-w-0 flex-col overflow-hidden rounded-[12px] border border-(--learner-border) bg-card shadow-xs transition duration-200 motion-reduce:transition-none",
        available &&
          "focus-within:ring-2 focus-within:ring-ring hover:border-primary/25 hover:shadow-md motion-safe:hover:-translate-y-0.5"
      )}
    >
      <div className="relative">
        <CourseCover
          source={row.coverUrl}
          className="aspect-[2/1] w-full rounded-none"
        />
        {!library && (row.required || !row.listed) && (
          <div className="absolute top-2.5 left-2.5 flex gap-1.5">
            {row.required && (
              <LearnerStatus className="bg-slate-900/75 text-white">
                必修
              </LearnerStatus>
            )}
            {!row.listed && <LearnerStatus>已下架</LearnerStatus>}
          </div>
        )}
      </div>
      <div className="flex flex-1 flex-col gap-2.5 p-4">
        <h3 className="text-base leading-6 font-semibold wrap-anywhere">
          {available ? (
            <Link
              className="group-hover:text-primary after:absolute after:inset-0 after:z-10 focus-visible:outline-none"
              href={href}
              target={library ? "_blank" : undefined}
              rel={library ? "noopener noreferrer" : undefined}
              aria-label={library ? undefined : `查看课程 · ${row.title}`}
            >
              {row.title}
            </Link>
          ) : (
            row.title
          )}
        </h3>
        {library ? (
          row.summary && (
            <p className="line-clamp-2 text-sm wrap-anywhere whitespace-pre-line text-muted-foreground">
              {row.summary}
            </p>
          )
        ) : (
          <div className="mt-auto grid gap-2 text-[13px] tabular-nums">
            <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
              <span
                className={cn(
                  "font-medium",
                  row.completedAt
                    ? "text-success"
                    : row.startedAt && "text-primary"
                )}
              >
                {studyStatus(row)}
              </span>
              <span className="text-muted-foreground">
                {row.standalone
                  ? "课件进度"
                  : `${row.finalExam ? "章节进度 " : ""}${row.completedChapterCount ?? 0}/${row.lessonCount} 章`}
              </span>
              <span
                className={cn(
                  "ml-auto font-semibold",
                  row.completedAt ? "text-success" : "text-primary"
                )}
              >
                {Math.floor(progress)}%
              </span>
            </div>
            <ProgressMeter value={progress} complete={!!row.completedAt} />
          </div>
        )}
        <div
          className={cn(
            "flex items-center justify-between gap-2 border-t border-(--learner-border) pt-3 text-[13px] leading-5 text-muted-foreground",
            library ? "mt-auto" : "sm:min-h-[57px]"
          )}
        >
          <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 wrap-anywhere [&_span]:inline-flex [&_span]:items-center [&_span]:gap-1 [&_svg]:size-3.5 [&_svg]:shrink-0">
            {library && (
              <span>
                <BookOpen aria-hidden />
                {row.standalone ? "互动课件" : row.lessonCount + " 节"}
              </span>
            )}
            {!library && row.required ? (
              <span className={late ? "text-destructive" : undefined}>
                <CalendarDays aria-hidden />
                {late && "已逾期 · "}
                {dueLabel(row.deadlineAt, row.completedAt)}
              </span>
            ) : (
              <>
                <span>
                  <Eye aria-hidden />
                  {row.viewCount} 次查看
                </span>
                <span>
                  <UsersRound aria-hidden />
                  {row.learnerCount} 人报名
                </span>
              </>
            )}
            {!library && row.startedAt && (
              <span className="w-full">
                <Clock3 aria-hidden />
                已学习 {duration(row.studySeconds)}
              </span>
            )}
          </div>
          {available && (
            <ArrowRight
              aria-hidden
              className="size-4 shrink-0 group-hover:text-primary"
            />
          )}
        </div>
      </div>
    </li>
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
    `/courses?group=${group}&state=${state}&kind=${kind}&keyword=${encodeURIComponent(keyword)}${categoryId ? "&categoryId=" + encodeURIComponent(categoryId) : ""}`
  )
  useLearningRefresh(paging.reload, "/courses")
  const library = group === "library"
  const title = library ? "开放课程" : "我的课程"
  return (
    <>
      {paging.error ? (
        <PortalTaskError error={paging.error} retry={paging.reload} />
      ) : paging.loading ? (
        <PortalTaskLoading label={title} />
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
        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {paging.rows.map((row) => (
            <CourseCard
              key={(row.library ? "library" : "learning") + row.id}
              row={row}
              library={library}
            />
          ))}
        </ul>
      )}
      <LearnerPagination
        label={title}
        page={paging.page}
        total={paging.total}
        pageSize={paging.size}
        loading={paging.loading}
        onPageChange={paging.setPage}
        onPageSizeChange={paging.setSize}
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
        required={params.get("kind") === "required"}
        categoryId={params.get("categoryId") || ""}
        keyword={params.get("q") || ""}
      />
    </PortalTaskAccess>
  )
}

function CourseNavigation({
  required,
  library,
  categoryId,
  keyword,
}: {
  library: boolean
  required: boolean
  categoryId: string
  keyword: string
}) {
  const [state, setState] = useState("")
  const [kind, setKind] = useState(required ? "required" : "")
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
    "flex min-h-12 items-center border-b-2 border-transparent text-base font-semibold text-muted-foreground aria-[current=page]:border-primary aria-[current=page]:text-foreground md:min-h-[55px] md:text-lg"
  return (
    <>
      <h1 className="sr-only">课程</h1>
      <LearnerSection
        unboxed
        title="课程列表"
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
            <div className="grid grid-cols-2 gap-2 pt-2 pb-3 md:py-0">
              <CourseFilter
                label="课程类型"
                options={[
                  { value: "", label: "全部类型" },
                  { value: "required", label: "必修课程" },
                  { value: "optional", label: "选修课程" },
                ]}
                value={kind}
                onChange={setKind}
                className="min-h-11 w-full md:min-h-9 md:w-34"
              />
              <LearningStateSelect
                value={state}
                onChange={setState}
                className="min-h-11 w-full md:min-h-9 md:w-34"
              />
            </div>
          )
        }
      >
        {library && categories.error && (
          <PortalTaskError error={categories.error} retry={categories.reload} />
        )}
        {library ? (
          <Group group="library" categoryId={categoryId} keyword={keyword} />
        ) : (
          <Group group="mine" state={state} kind={kind} />
        )}
      </LearnerSection>
    </>
  )
}
