"use client"
import { dialog } from "@/components/dialog"
import { useWorkbenchAction } from "@/hooks/use-workbench-action"
import { makeCover } from "./courseware/cover"
import { Studio } from "./courseware/Studio"
import { Sparkles, ChevronDown, Plus, Search } from "lucide-react"
import { useState } from "react"

import { useDashboardAccount } from "@/components/dashboard-account"
import { DashboardAccessNotice } from "@/components/dashboard-access-notice"
import { courses, canOpenDashboardPage } from "@/lib/dashboard-menu"
import { SplitPanel } from "@/components/split-panel"
import {
  Popover,
  PopoverTrigger,
  PopoverContent,
} from "@/components/ui/popover"
import { Empty, EmptyTitle } from "@/components/ui/empty"
import { useIsMobile } from "@/hooks/use-mobile"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { ProjectDialog } from "@/components/project-dialog"
import { OptionCombobox } from "@/components/option-combobox"
import { CourseListRow, type CourseAction } from "./CourseListRow"
import { CourseListPagination } from "./CourseListPagination"

import { write } from "@/features/exams/api"
import { toast } from "@/components/ui/toast"
import { errorMessage } from "@/api/client"
import { AssignmentForm } from "./AssignmentForm"
import { CourseEditor } from "./CourseEditor"
import { CoursePreview } from "./CoursePreview"
import { CourseCategorySidebar } from "./CourseCategories"
import {
  courseCategoriesURL,
  coursesURL,
  courseStatusLabels,
  courseDraftURL,
  setCourseListed,
  type ScormPackage,
  type Course,
  type CourseStats,
  type CourseCategory,
  type CourseCategoryOverview,
  type SavedCourseDraft,
  type CourseDetail,
} from "./api"

export function Reader({
  url,
  stats,
  headerHost,
}: {
  url: string
  stats: CourseStats
  headerHost: HTMLElement | null
}) {
  const result = useResource<CourseDetail>(url)
  return result.error ? (
    <ReadError error={result.error} retry={result.reload} />
  ) : result.data ? (
    <CoursePreview
      key={url}
      course={result.data}
      stats={stats}
      headerHost={headerHost}
    />
  ) : (
    <p role="status">正在加载课程…</p>
  )
}
function DraftDialog({
  action,
  categories,
  close,
  reload,
}: {
  action: CourseAction
  categories?: CourseCategory[]
  close: () => void
  reload: () => void
}) {
  const { course, mode } = action
  const edit = mode === "edit"
  const result = useResource<SavedCourseDraft>(
    coursesURL + "/" + course.id + "/editable"
  )
  if (result.data)
    return (
      <CourseEditor
        categories={categories}
        initialDraft={result.data}
        stats={course}
        initialPreview={!edit}
        onClose={close}
        onSaved={reload}
      />
    )
  return (
    <ProjectDialog
      open
      defaultFullscreen
      title={edit ? "编辑课程" : "发布前预览"}
      onOpenChange={(open) => {
        if (!open) close()
      }}
    >
      {result.error ? (
        <ReadError error={result.error} retry={result.reload} />
      ) : (
        <p role="status">正在加载课程…</p>
      )}
    </ProjectDialog>
  )
}

function CourseList() {
  const options = useResource<{ enabled: boolean }>("/training/scorm-options")
  const [studio, showStudio] = useState<"new" | "history">()
  const [seed, setSeed] = useState<{
    pkg?: ScormPackage
    graded?: boolean
    cover?: File
    summary?: string
  }>()

  const [previewHeader, setPreviewHeader] = useState<HTMLDivElement | null>(
    null
  )
  const [keyword, setKeyword] = useState(""),
    [action, setAction] = useState<CourseAction | "new">()
  useWorkbenchAction((action) => {
    if (action === "new") setAction((current) => current ?? "new")
  })
  const [status, setStatus] = useState("")
  const [savingListing, setSavingListing] = useState(false)
  const [selectedCategory, setSelectedCategory] = useState<number | null>(null)
  const compact = useIsMobile(850)
  const [categoryOpen, setCategoryOpen] = useState(false)
  const categories = useResource<CourseCategoryOverview>(courseCategoriesURL)
  const categoriesById = new Map(
    categories.data?.categories.map(({ id, name }) => [id, name])
  )
  const query = new URLSearchParams({ keyword: keyword.trim(), status })

  if (selectedCategory !== null)
    query.set("categoryId", String(selectedCategory))
  const list = useDashboardPagedList<Course>(coursesURL + "?" + query)
  function reload() {
    list.reload()
    categories.reload()
  }
  const close = () => {
    setSeed(undefined)
    setAction(undefined)
  }
  async function toggleListing(course: Course) {
    if (savingListing) return
    setSavingListing(true)
    try {
      await setCourseListed(course.id, course.status !== "listed")
      list.reload()
      toast.add({
        title: course.status === "listed" ? "课程已下架" : "课程已上架",
        type: "success",
      })
    } finally {
      setSavingListing(false)
    }
  }
  function handleAction(next: CourseAction) {
    const { course, mode } = next
    if (mode === "relist") {
      void dialog.confirm({
        title: "重新上架课程？",
        content: `学员将看到「${course.title}」上次发布的内容，未发布的修改会保留在草稿中。`,
        confirmText: "重新上架",
        loadingText: "正在上架…",
        onConfirm: () => toggleListing(course),
      })
    } else if (mode === "delete" || mode === "discard") {
      const discard = mode === "discard"
      void dialog.confirm({
        title: discard ? "放弃课程修改？" : "删除课程？",
        type: "danger",
        content: discard
          ? `「${course.title}」尚未发布的修改将永久删除，已发布的内容保持不变。`
          : course.status === "draft"
            ? `将删除「${course.title}」的草稿。`
            : `删除后，「${course.title}」将从课程管理和学员的「我的课程」中移除。`,
        confirmText: discard ? "放弃修改" : "删除课程",
        loadingText: discard ? "正在放弃修改…" : "正在删除…",
        onConfirm: async () => {
          if (discard)
            await write(
              courseDraftURL(course.id),
              { updatedAt: course.updatedAt },
              "delete"
            )
          else await write(`${coursesURL}/${course.id}`, undefined, "delete")
          reload()
          toast.add({
            type: "success",
            title: discard ? "已放弃修改" : "课程已删除",
          })
        },
      })
    } else setAction(next)
  }
  const categorySidebar = (
    <CourseCategorySidebar
      resource={categories}
      selected={selectedCategory}
      onSelect={(id) => {
        setSelectedCategory(id)
        setCategoryOpen(false)
      }}
    />
  )
  const emptyText =
    keyword || status
      ? "没有匹配的课程"
      : selectedCategory !== null
        ? "此分类下暂无课程"
        : "暂无课程"
  const filters = (
    <>
      <div className="relative min-w-0 basis-full sm:flex-1 md:max-w-[276px]">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          className="h-11 pl-9 md:h-9"
          type="search"
          aria-label="搜索课程名称"
          placeholder="搜索课程名称"
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
        />
      </div>
      <div className="w-[110px] shrink-0 md:w-[132px] [&_button]:h-11 md:[&_button]:h-9">
        <label className="sr-only" htmlFor="course-status">
          课程状态
        </label>
        <OptionCombobox
          id="course-status"
          placeholder="课程状态"
          value={status || "all"}
          onChange={(v) => setStatus(v === "all" ? "" : v)}
          options={[
            { value: "all", label: "课程状态" },
            ...Object.entries(courseStatusLabels).map(([value, label]) => ({
              value,
              label,
            })),
          ]}
        />
      </div>
    </>
  )
  return (
    <>
      <SplitPanel
        left={compact ? null : categorySidebar}
        resizeLabel="调整课程分类宽度"
        minWidth={176}
        maxWidthRatio={0.3}
      >
        <section
          aria-label="课程管理"
          className="flex min-h-0 min-w-0 flex-col px-3 md:px-4"
        >
          <div className="flex shrink-0 flex-wrap items-center gap-2 border-b py-3 md:py-4">
            {compact && (
              <Popover open={categoryOpen} onOpenChange={setCategoryOpen}>
                <PopoverTrigger
                  render={
                    <Button
                      variant="outline"
                      className="h-11 min-w-0 flex-1 justify-between font-normal"
                    />
                  }
                  aria-label="选择课程分类"
                >
                  <span className="truncate">
                    {selectedCategory === null
                      ? "全部课程"
                      : selectedCategory === 0
                        ? "未分类"
                        : categoriesById.get(selectedCategory)}
                  </span>
                  <ChevronDown />
                </PopoverTrigger>
                <PopoverContent
                  align="start"
                  aria-label="课程分类"
                  className="h-[min(24rem,var(--available-height))] max-w-[calc(100vw-2rem)] p-0"
                >
                  {categorySidebar}
                </PopoverContent>
              </Popover>
            )}
            <div
              className={
                compact
                  ? "order-last flex w-full min-w-0 flex-wrap items-center gap-2"
                  : "flex min-w-0 flex-1 items-center gap-2"
              }
            >
              {filters}
            </div>
            {options.data?.enabled ? (
              <div className="ml-auto flex gap-2">
                <Button onClick={() => showStudio("new")}>
                  <Sparkles />
                  AI 生成课程
                </Button>
                <Popover>
                  <PopoverTrigger render={<Button variant="outline" />}>
                    新建课程
                    <ChevronDown />
                  </PopoverTrigger>
                  <PopoverContent className="grid w-44 gap-1 p-1">
                    <Button variant="ghost" onClick={() => setAction("new")}>
                      普通课程
                    </Button>
                    <Button
                      variant="ghost"
                      onClick={() => {
                        setSeed({})
                        setAction("new")
                      }}
                    >
                      导入 SCORM 课程
                    </Button>
                    <Button
                      variant="ghost"
                      onClick={() => showStudio("history")}
                    >
                      AI 创作记录
                    </Button>
                  </PopoverContent>
                </Popover>
              </div>
            ) : (
              <Button className="ml-auto" onClick={() => setAction("new")}>
                <Plus />
                新建课程
              </Button>
            )}
          </div>
          <div
            key={JSON.stringify([query.toString(), list.page, list.size])}
            className="min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain"
            aria-busy={list.loading}
          >
            {list.error ? (
              <ReadError error={list.error} retry={list.reload} />
            ) : list.rows.length ? (
              <ul aria-label="课程列表" className="px-0.5 md:px-3">
                {list.rows.map((course) => (
                  <CourseListRow
                    key={course.id}
                    course={course}
                    category={
                      selectedCategory === null
                        ? course.categoryId
                          ? categoriesById.get(course.categoryId)
                          : "未分类"
                        : undefined
                    }
                    onAction={handleAction}
                    onToggleListing={(course) =>
                      void toggleListing(course).catch((e) =>
                        toast.add({
                          title: errorMessage(e, "保存失败"),
                          type: "error",
                        })
                      )
                    }
                    listingBusy={savingListing}
                  />
                ))}
              </ul>
            ) : (
              <Empty role="status" className="h-full">
                <EmptyTitle className="text-muted-foreground">
                  {list.loading ? "正在加载课程…" : emptyText}
                </EmptyTitle>
              </Empty>
            )}
          </div>
          {!list.error && <CourseListPagination list={list} />}
        </section>
      </SplitPanel>
      {studio && (
        <Studio
          title=""
          disabled={false}
          mode={studio}
          close={() => showStudio(undefined)}
          apply={async (pkg, graded, content) => {
            setSeed({
              pkg,
              graded,
              summary: Array.from(content.subtitle).slice(0, 200).join(""),
              cover: await makeCover(content),
            })
            setAction("new")
          }}
        />
      )}
      {action && action !== "new" && action.mode === "assign" ? (
        <AssignmentForm course={action.course} close={close} saved={reload} />
      ) : action === "new" ? (
        <CourseEditor
          categories={categories.data?.categories}
          seed={seed}
          initialCategoryId={selectedCategory ?? 0}
          onSaved={reload}
          onClose={close}
        />
      ) : (
        action &&
        (action.mode === "edit" || action.mode === "publish" ? (
          <DraftDialog
            key={action.mode + action.course.id}
            action={action}
            categories={categories.data?.categories}
            reload={reload}
            close={close}
          />
        ) : (
          <ProjectDialog
            open
            defaultFullscreen
            title={
              <span className="flex min-w-0 items-center gap-2">
                <span className="truncate" title={action.course.title}>
                  {action.course.title}
                </span>
                <Badge variant="secondary">
                  {courseStatusLabels[action.course.status]}
                </Badge>
              </span>
            }
            bodyScrollable={false}
            bodyClassName="flex min-w-0 flex-col overflow-hidden"
            contentClassName="[&>[data-slot=project-dialog-controls]]:top-3"
            headerClassName="min-h-13 justify-center gap-x-3 gap-y-2 border-b py-2 pr-12 pl-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-start sm:pl-5 [&>[data-slot=dialog-description]]:order-1 [&>[data-slot=dialog-description]]:truncate sm:[&>[data-slot=dialog-description]]:flex-1 [&_h2]:min-w-0 [&_h2]:text-lg [&_h2]:leading-6 [&_h2]:font-semibold"
            headerActions={
              <div className="order-2 flex min-w-0 flex-wrap gap-2 sm:ml-auto">
                <div className="contents" ref={setPreviewHeader} />
                <Button onClick={() => setAction({ ...action, mode: "edit" })}>
                  {action.course.hasChanges || action.course.status === "draft"
                    ? "继续编辑"
                    : "编辑课程"}
                </Button>
              </div>
            }
            onOpenChange={(v) => {
              if (!v) close()
            }}
          >
            <Reader
              stats={action.course}
              headerHost={previewHeader}
              url={coursesURL + "/" + action.course.id}
            />
          </ProjectDialog>
        ))
      )}
    </>
  )
}
export default function CoursesPage() {
  const { profile, error, retry } = useDashboardAccount()
  return error ? (
    <ReadError error={error} retry={retry} />
  ) : !profile ? (
    <p role="status">正在加载…</p>
  ) : canOpenDashboardPage(profile, courses) ? (
    <CourseList key={profile.id} />
  ) : (
    <DashboardAccessNotice page={courses} />
  )
}
