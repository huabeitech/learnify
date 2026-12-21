"use client"
import { useState } from "react"
import { ProgressSummary } from "@/features/courses/CourseStudy"
import type { Progress } from "@/features/courses/api"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import {
  LearnerPagination,
  LearnerSection,
  LearnerFilters,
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
    lessonCount: number
    coverUrl?: string
    summary?: string
  }
function Group({
  group,
  keyword = "",
  categoryId = "",
}: {
  group: "library" | "mine"
  categoryId?: string
  keyword?: string
}) {
  const [state, setState] = useState("")
  const paging = useDashboardPagedList<Item>(
    `/courses?group=${group}&state=${state}&keyword=${encodeURIComponent(keyword)}${categoryId ? "&categoryId=" + encodeURIComponent(categoryId) : ""}`
  )
  const library = group === "library"
  const title = library ? "开放课程" : "我的课程"
  return (
    <>
      {!library && (
        <div className="flex gap-1 py-2">
          {[
            ["", "全部"],
            ["pending", "未开始"],
            ["active", "学习中"],
            ["done", "已完成"],
          ].map(([key, label]) => (
            <Button
              key={key}
              variant={state === key ? "secondary" : "ghost"}
              aria-pressed={state === key}
              onClick={() => setState(key)}
            >
              {label}
            </Button>
          ))}
        </div>
      )}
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
            const href = `/learn/courses/${library ? "library" : "learning"}/${row.id}`
            return (
              <li key={row.id}>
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
                        {row.lessonCount} 节 · {formatCourseStats(row)}
                      </span>
                    </div>
                  </div>
                ) : (
                  <div className="flex items-center justify-between gap-3 py-4">
                    <div className="grid min-w-0 gap-1">
                      <h3 className="font-semibold break-words md:text-lg">
                        {row.title}
                      </h3>
                      <span className="text-xs text-muted-foreground">
                        {row.lessonCount} 节 · {formatCourseStats(row)}
                        {!row.listed && " · 已下架"}
                      </span>
                      <ProgressSummary data={row} />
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
          library && (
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
          )
        }
      >
        {library && categories.error && (
          <PortalTaskError error={categories.error} retry={categories.reload} />
        )}
        {library ? (
          <Group group="library" categoryId={categoryId} keyword={keyword} />
        ) : (
          <Group group="mine" />
        )}
      </LearnerSection>
    </>
  )
}
