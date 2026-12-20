"use client"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { Search } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { EmptyState } from "@/components/empty-state"
import { Pager } from "@/components/dashboard/list/list-feedback"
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

type Item = CourseStats & {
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
  const paging = useDashboardPagedList<Item>(
    `/courses?group=${group}&keyword=${encodeURIComponent(keyword)}${categoryId ? "&categoryId=" + encodeURIComponent(categoryId) : ""}`
  )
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
                      <h3 className="font-semibold md:text-lg">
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
                    </div>
                    {row.listed && (
                      <Button
                        variant="outline"
                        nativeButton={false}
                        render={<Link href={href} />}
                        className="min-h-11 shrink-0"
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
      {paging.total > paging.size && <Pager paging={paging} compact />}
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
    { id: "", name: "全部分类" },
    ...(categories.data ?? []).map(({ id, name }) => ({
      id: String(id),
      name,
    })),
  ]
  const selected = choices.find((item) => item.id === categoryId)
  const tabClass =
    "flex min-h-11 items-center border-b-2 border-transparent text-base font-semibold text-muted-foreground aria-[current=page]:border-primary aria-[current=page]:text-foreground md:min-h-18 md:text-lg"
  return (
    <section className="overflow-hidden rounded-md border bg-card">
      <h1 className="sr-only">课程</h1>
      <header className="mx-4 flex flex-col gap-2 border-b md:mx-6 md:flex-row md:items-center md:justify-between">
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
        {library && (
          <div className="flex min-w-0 gap-2 pb-3 md:w-1/2 md:max-w-108 md:pb-0">
            {(choices.length > 1 || categoryId) && (
              <select
                aria-label="课程分类"
                value={categoryId}
                onChange={(e) =>
                  window.history.pushState(
                    null,
                    "",
                    libraryPath(e.target.value, keyword)
                  )
                }
                className="h-11 w-2/5 max-w-36 min-w-0 truncate rounded-md border border-input bg-background px-2 text-sm md:h-9"
              >
                {categoryId && !selected && (
                  <option value={categoryId}>当前分类</option>
                )}
                {choices.map(({ id, name }) => (
                  <option key={id} value={id}>
                    {name}
                  </option>
                ))}
              </select>
            )}
            <div className="relative min-w-0 flex-1">
              <Search
                aria-hidden="true"
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
              />
              <Input
                aria-label="搜索课程"
                placeholder="搜索课程"
                type="search"
                value={keyword}
                onChange={(e) =>
                  window.history.replaceState(
                    null,
                    "",
                    libraryPath(categoryId, e.target.value)
                  )
                }
                className="h-11 pl-9 text-base md:h-9 md:text-sm"
              />
            </div>
          </div>
        )}
      </header>
      {library && categories.error && (
        <PortalTaskError error={categories.error} retry={categories.reload} />
      )}
      {library ? (
        <Group group="library" categoryId={categoryId} keyword={keyword} />
      ) : (
        <Group group="mine" />
      )}
    </section>
  )
}
