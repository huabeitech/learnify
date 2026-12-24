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
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import {
  LearnerPagination,
  LearnerSection,
  LearnerFilters,
  LearnerStatus,
  learnerEntryClass,
} from "../learner-section"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { EmptyState } from "@/components/empty-state"

import { formatCourseStats, type CourseStats } from "@/features/courses/api"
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
        <ul className="divide-y px-4 md:px-6">
          {paging.rows.map((row) => {
            const href = `/learn/courses/${library || row.library ? "library" : "learning"}/${row.id}`
            return (
              <li key={(row.library ? "library" : "learning") + row.id}>
                {library ? (
                  <div className="flex gap-3 py-4 md:gap-5">
                    <div className="relative w-24 shrink-0 md:w-36">
                      <CourseCover
                        source={row.coverUrl}
                        className="absolute inset-0 aspect-auto size-full"
                      />
                    </div>
                    <div className="flex min-h-14 min-w-0 flex-1 flex-col md:min-h-20">
                      <h3 className="font-semibold wrap-anywhere md:text-lg">
                        <Link
                          href={href}
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          {row.title}
                        </Link>
                      </h3>
                      {row.summary && (
                        <p className="line-clamp-2 text-sm break-words whitespace-pre-line text-muted-foreground">
                          {row.summary}
                        </p>
                      )}
                      <span className="mt-auto text-xs text-muted-foreground">
                        {row.standalone ? "互动课件" : row.lessonCount + " 节"}{" "}
                        · {formatCourseStats(row)}
                      </span>
                    </div>
                  </div>
                ) : (
                  <div className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-5 gap-y-3 py-5 lg:grid-cols-[minmax(0,1fr)_13rem_7.5rem] lg:gap-x-8">
                    <div className="col-span-2 grid min-w-0 gap-1.5 lg:col-span-1">
                      <div className="flex items-start gap-2">
                        <h3 className="min-w-0 font-semibold wrap-anywhere md:text-lg">
                          {row.title}
                        </h3>
                        {row.required && (
                          <LearnerStatus tone="active">必修</LearnerStatus>
                        )}
                        <LearnerStatus
                          tone={
                            row.completedAt
                              ? "success"
                              : row.startedAt
                                ? "active"
                                : undefined
                          }
                        >
                          {studyStatus(row)}
                        </LearnerStatus>
                        {!row.listed && <LearnerStatus>已下架</LearnerStatus>}
                      </div>
                      <span className="text-xs text-muted-foreground">
                        {row.required ? (
                          <span
                            className={
                              !row.completedAt && overdue(row.deadlineAt)
                                ? "text-destructive"
                                : undefined
                            }
                          >
                            {!row.completedAt && overdue(row.deadlineAt)
                              ? "已逾期 · "
                              : ""}
                            {dueLabel(row.deadlineAt, row.completedAt)}
                          </span>
                        ) : (
                          formatCourseStats(row)
                        )}
                        {row.startedAt &&
                          " · 已学习 " + duration(row.studySeconds)}
                      </span>
                    </div>
                    <div className="grid gap-2 text-xs tabular-nums">
                      <div className="flex flex-wrap items-baseline justify-between gap-x-1">
                        <span className="text-muted-foreground">
                          {row.standalone ? (
                            "课件进度"
                          ) : (
                            <>
                              {row.finalExam ? "章节进度" : "已完成"}{" "}
                              {row.completedChapterCount}/{row.lessonCount} 章
                            </>
                          )}
                        </span>
                        <span className="font-semibold">
                          {Math.floor(row.progress ?? 0)}%
                        </span>
                      </div>
                      <ProgressMeter
                        value={row.progress ?? 0}
                        complete={!!row.completedAt}
                      />
                    </div>
                    {row.listed && (
                      <Button
                        variant="secondary"
                        nativeButton={false}
                        render={<Link href={href} />}
                        className={cn(
                          "h-11 min-w-24 shrink-0 md:h-9 md:w-30",
                          learnerEntryClass
                        )}
                        aria-label={`查看课程 · ${row.title}`}
                      >
                        查看课程
                      </Button>
                    )}
                  </div>
                )}
              </li>
            )
          })}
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
