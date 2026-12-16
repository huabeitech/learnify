"use client"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { BookOpenCheck, Folder, LibraryBig } from "lucide-react"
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
  categoryName,
  onSearch,
}: {
  group: "library" | "mine"
  categoryId?: string
  categoryName?: string
  keyword?: string
  onSearch?: (keyword: string) => void
}) {
  const paging = useDashboardPagedList<Item>(
    `/courses?group=${group}&keyword=${encodeURIComponent(keyword)}${categoryId ? "&categoryId=" + encodeURIComponent(categoryId) : ""}`
  )
  const library = group === "library"
  const title = library ? categoryName || "开放课程" : "我的课程"
  return (
    <section className="overflow-hidden rounded-md border-(--learner-border) bg-card">
      <header className="flex items-center justify-between gap-3 border-b px-4 py-3 md:px-6">
        <h2 className="flex min-w-0 items-center gap-2 text-lg font-semibold">
          <span className="h-4 w-1 rounded-sm bg-primary" />
          <span className="truncate">{title}</span>
        </h2>
        {onSearch && (
          <Input
            aria-label="搜索课程"
            placeholder="搜索课程"
            value={keyword}
            onChange={(e) => onSearch(e.target.value)}
            className="w-1/2 max-w-72 min-w-0 max-md:min-h-11"
          />
        )}
      </header>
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
              <Button variant="outline" onClick={() => onSearch?.("")}>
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
    </section>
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
    { id: "", name: "全部课程" },
    ...(categories.data ?? []).map(({ id, name }) => ({
      id: String(id),
      name,
    })),
  ]
  const selected = choices.find((item) => item.id === categoryId)
  const menuClass =
    "flex min-h-11 items-center justify-center rounded-md px-2.5 text-sm md:justify-start md:gap-2"
  return (
    <div className="grid items-start gap-2.5 xl:grid-cols-[260px_minmax(0,1fr)]">
      <nav
        aria-label="课程"
        className="portal-user-nav grid min-w-0 grid-cols-2 gap-1 rounded-md bg-background px-2 py-1.5 md:p-2.5 xl:grid-cols-1"
      >
        <Link
          href={libraryPath("", keyword)}
          aria-current={library && !categoryId ? "page" : undefined}
          className={menuClass}
        >
          <LibraryBig className="hidden size-4 md:block" aria-hidden="true" />
          全部课程
        </Link>
        <Link
          href={coursesPath + "?tab=mine"}
          aria-current={!library ? "page" : undefined}
          className={menuClass}
        >
          <BookOpenCheck
            className="hidden size-4 md:block"
            aria-hidden="true"
          />
          我的课程
        </Link>
        {!!categories.data?.length && <hr className="my-1 hidden xl:block" />}
        {categories.data?.map(({ id, name }) => (
          <Link
            key={id}
            href={libraryPath(String(id), keyword)}
            aria-current={
              library && String(id) === categoryId ? "page" : undefined
            }
            className="hidden min-h-11 min-w-0 items-center gap-2 rounded-md px-2.5 text-sm xl:flex"
            title={name}
          >
            <Folder className="size-4 shrink-0" aria-hidden="true" />
            <span className="truncate">{name}</span>
          </Link>
        ))}
      </nav>
      <section
        aria-label={library ? "课程库" : "我的课程"}
        className="grid min-w-0 content-start gap-4"
      >
        {library ? (
          <>
            {categories.error && (
              <PortalTaskError
                error={categories.error}
                retry={categories.reload}
              />
            )}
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
                className="h-11 w-full min-w-0 rounded-md border border-input bg-background px-3 text-sm xl:hidden"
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
            <Group
              group="library"
              categoryId={categoryId}
              categoryName={
                categoryId ? selected?.name || "当前分类" : undefined
              }
              keyword={keyword}
              onSearch={(q) =>
                window.history.replaceState(
                  null,
                  "",
                  libraryPath(categoryId, q)
                )
              }
            />
          </>
        ) : (
          <Group group="mine" />
        )}
      </section>
    </div>
  )
}
