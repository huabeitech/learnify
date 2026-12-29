import { Permission } from "@/src/generated/permissions"
import { RuleDialog } from "@/features/certificates/rule-dialog"
import { useState } from "react"
import { useDashboardAccount } from "@/components/dashboard-account"
import { BookOpen, UserPlus, Ellipsis, Eye, Undo2, Trash2 } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ButtonGroup } from "@/components/ui/button-group"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { courseStatusLabels, formatCourseStats, type Course } from "./api"
import { CourseCover } from "./media"

export type CourseAction = {
  mode:
    "assign" | "detail" | "edit" | "publish" | "discard" | "relist" | "delete"
  course: Course
}

function updateTime(value: string) {
  const date = new Date(value)
  const today = new Date()
  const yesterday = new Date(today)
  yesterday.setDate(today.getDate() - 1)
  const day = date.toLocaleDateString("sv-SE")
  const relative =
    day === today.toLocaleDateString("sv-SE")
      ? "今天"
      : day === yesterday.toLocaleDateString("sv-SE")
        ? "昨天"
        : date.getFullYear() === today.getFullYear()
          ? day.slice(5)
          : day
  return (
    relative +
    " " +
    date.toLocaleTimeString("sv-SE", { hour: "2-digit", minute: "2-digit" })
  )
}

export function CourseListRow({
  course,
  category,
  onAction,
  onToggleListing,
  listingBusy,
}: {
  course: Course
  category?: string
  onAction: (action: CourseAction) => void
  listingBusy: boolean
  onToggleListing: (course: Course) => void
}) {
  const { profile } = useDashboardAccount()
  const [rule, setRule] = useState<string>()
  const certificates =
    profile?.isOrgAdmin ||
    profile?.permissions?.includes(Permission.CertificateManage)
  const listed = course.status === "listed"
  const draft = course.status === "draft"
  const editing = draft || course.hasChanges
  const open = (mode: CourseAction["mode"]) => onAction({ mode, course })
  const metadata = [
    category,
    course.standalone ? "互动课件" : course.lessonCount + " 节",
    formatCourseStats(course),
  ]
    .filter(Boolean)
    .join("　·　")
  const updated = (
    <time
      dateTime={course.updatedAt}
      title={new Date(course.updatedAt).toLocaleString("zh-CN")}
    >
      {course.updatedBy} {updateTime(course.updatedAt)} 更新
    </time>
  )

  return (
    <li className="grid grid-cols-[6rem_minmax(0,1fr)] items-center gap-x-3 gap-y-2.5 border-b py-4 last:border-0 md:grid-cols-[8rem_minmax(0,1fr)_auto] md:gap-x-4 md:gap-y-0">
      <CourseCover
        source={course.coverUrl}
        className="w-full bg-muted text-muted-foreground"
      />
      <div className="contents md:block md:min-w-0 md:space-y-1.5">
        <div className="flex min-w-0 flex-col items-start gap-1.5 md:flex-row md:flex-wrap md:items-center md:gap-x-2">
          <button
            type="button"
            className="max-w-full cursor-pointer rounded-sm text-left text-base leading-snug font-semibold wrap-anywhere hover:text-(--nav-selected-text) focus-visible:outline-2 focus-visible:outline-ring"
            onClick={() => open("detail")}
          >
            {course.title}
          </button>
          <div className="flex flex-wrap items-center gap-1.5">
            <Badge
              variant="secondary"
              className={listed ? "bg-success/10 text-success" : undefined}
            >
              {courseStatusLabels[course.status]}
            </Badge>
            {course.hasChanges && (
              <span className="text-xs text-muted-foreground">
                有未发布修改
              </span>
            )}
          </div>
        </div>
        {course.summary && (
          <p
            className="col-span-full line-clamp-2 text-sm leading-5 wrap-anywhere text-foreground/80 md:line-clamp-1"
            title={course.summary}
          >
            {course.summary}
          </p>
        )}
        <p className="col-span-full text-[13px] leading-5 wrap-anywhere text-muted-foreground">
          {metadata}
          <span className="hidden md:inline">　·　{updated}</span>
        </p>
      </div>
      <div className="col-span-full flex items-center justify-between gap-2 md:col-span-1 md:justify-end">
        <span className="text-xs text-muted-foreground md:hidden">
          {updated}
        </span>
        <ButtonGroup
          className="shrink-0"
          aria-label={course.title + "的课程操作"}
        >
          <Button
            variant="outline"
            className="h-11 md:h-8"
            onClick={() => open("edit")}
          >
            {editing ? "继续编辑" : "编辑课程"}
          </Button>

          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  variant="outline"
                  size="icon"
                  className="size-11 md:size-8"
                />
              }
              aria-label={course.title + "的更多操作"}
            >
              <Ellipsis />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuGroup>
                {!draft && certificates && (
                  <DropdownMenuItem
                    onClick={() => setRule("course:" + course.id)}
                  >
                    配置结业证书
                  </DropdownMenuItem>
                )}
                {listed && (
                  <DropdownMenuItem onClick={() => open("assign")}>
                    <UserPlus />
                    指派学习
                  </DropdownMenuItem>
                )}
                {editing && (
                  <DropdownMenuItem onClick={() => open("publish")}>
                    <Eye />
                    预览课程
                  </DropdownMenuItem>
                )}
                {!draft && (
                  <DropdownMenuItem
                    disabled={listingBusy}
                    onClick={() =>
                      !listed && course.hasChanges
                        ? open("relist")
                        : onToggleListing(course)
                    }
                  >
                    <BookOpen />
                    {listed ? "下架课程" : "重新上架"}
                  </DropdownMenuItem>
                )}
              </DropdownMenuGroup>
              {course.hasChanges && (
                <DropdownMenuGroup>
                  <DropdownMenuItem onClick={() => open("discard")}>
                    <Undo2 />
                    放弃修改
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              )}
              {!listed && (
                <>
                  <DropdownMenuSeparator />
                  <DropdownMenuGroup>
                    <DropdownMenuItem
                      variant="destructive"
                      onClick={() => open("delete")}
                    >
                      <Trash2 />
                      删除课程
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                </>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        </ButtonGroup>
      </div>
      {rule && (
        <RuleDialog
          source={rule}
          close={() => setRule(undefined)}
          saved={() => setRule(undefined)}
        />
      )}
    </li>
  )
}
