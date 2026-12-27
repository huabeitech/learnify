"use client"

import { Building2, ChevronRight } from "lucide-react"
import Link from "next/link"
import { useEffect } from "react"
import { useAccount } from "@/components/account-provider"
import { EmptyState } from "@/components/empty-state"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import { DefaultCourseCover } from "../courses/default-cover"
import { CourseCover } from "@/features/courses/media"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import type { CurrentUser } from "@/lib/profile"
import { openExamWindow, examWindowBlocked } from "../exams/exam-window"
import { LearnerSection, LearnerStatus } from "../learner-section"
import {
  PortalTaskAccess,
  PortalTaskLoading,
  PortalTaskError,
} from "../task-access"
import {
  homeTasks,
  coursePath,
  type Task,
  type Plan,
  type CourseGroup,
} from "./data"

function MoreLink({ href, label }: { href: string; label: string }) {
  return (
    <Link
      className="inline-flex min-h-11 items-center gap-1 text-[13px] font-medium text-muted-foreground hover:text-(--learner-accent) md:text-sm"
      href={href}
    >
      {label}
      <ChevronRight className="size-4" aria-hidden="true" />
    </Link>
  )
}

function TaskRow({ task }: { task: Task }) {
  const { title, time, kind, active, path, action } = task
  const exam = kind === "考试"
  const primary = kind === "练习" || (exam && active)
  return (
    <li className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1.5 py-3 md:grid-cols-[minmax(0,1fr)_auto_auto] md:gap-x-5 md:py-4">
      <h3 className="text-[15px] font-medium wrap-anywhere">{title}</h3>
      <LearnerStatus
        className="justify-self-end md:col-start-2 md:row-span-2 md:row-start-1"
        tone={
          task.scheduled ? "warning" : active || exam ? "active" : undefined
        }
      >
        {task.status}
      </LearnerStatus>
      <div className="col-start-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-[13px] text-muted-foreground tabular-nums">
        <span>{task.info}</span>
        <span
          className={task.urgent ? "text-(--warning-foreground)" : undefined}
        >
          {time}
        </span>
      </div>
      <Button
        nativeButton={false}
        variant={primary ? "default" : "outline"}
        className="learner-action col-start-2 min-w-22 md:col-start-3 md:row-span-2 md:row-start-1 md:min-w-25"
        aria-label={action + " · " + title}
        render={
          <a
            href={path}
            target="_blank"
            rel="noopener noreferrer"
            onClick={(event) => {
              if (
                !exam ||
                !active ||
                event.ctrlKey ||
                event.metaKey ||
                event.shiftKey ||
                event.altKey
              )
                return
              event.preventDefault()
              if (!openExamWindow(path))
                toast.add({ title: examWindowBlocked, type: "error" })
            }}
          />
        }
      >
        {action}
      </Button>
    </li>
  )
}

function Schedule({ rows }: { rows: Task[] }) {
  const more = [...new Set(rows.slice(4).map((t) => t.kind))]
  return (
    <LearnerSection
      title="学习安排"
      actions={
        more.length > 0 && (
          <div className="flex flex-wrap gap-x-2">
            {more.map((kind) => (
              <MoreLink
                key={kind}
                label={"全部" + kind}
                href={
                  kind === "必修课程"
                    ? "/learn/courses?tab=mine&kind=required"
                    : kind === "考试"
                      ? "/learn/exams"
                      : "/learn/practice"
                }
              />
            ))}
          </div>
        )
      }
    >
      <ul className="divide-y divide-(--list-line) px-3.5 md:px-5">
        {rows.slice(0, 4).map((task) => (
          <TaskRow task={task} key={task.key} />
        ))}
      </ul>
    </LearnerSection>
  )
}

const thumbnailClass =
  "aspect-video w-24 shrink-0 rounded-[8px] max-[375px]:w-20 md:w-28"

function Courses({ items, mine }: CourseGroup) {
  return (
    <LearnerSection
      title={mine ? "我的课程" : "开放课程"}
      actions={
        <MoreLink
          label="查看全部"
          href={mine ? "/learn/courses?tab=mine" : "/learn/courses"}
        />
      }
    >
      <ul className="divide-y divide-(--list-line) px-3.5 md:px-5">
        {items.slice(0, 3).map((c) => (
          <li key={(c.library ? "library" : "learning") + c.id}>
            <Link
              href={coursePath(c, mine)}
              target={mine ? undefined : "_blank"}
              rel="noopener noreferrer"
              className="group -mx-3.5 flex min-h-18 items-center gap-3 px-3.5 py-3 hover:bg-(--list-hover) md:-mx-5 md:min-h-20 md:gap-4 md:px-5 md:py-3"
            >
              {c.coverUrl ? (
                <CourseCover source={c.coverUrl} className={thumbnailClass} />
              ) : (
                <DefaultCourseCover
                  id={c.courseId ?? c.id}
                  className={thumbnailClass}
                />
              )}
              <div className="min-w-0 flex-1">
                <h3 className="text-[15px] font-medium wrap-anywhere group-hover:text-(--learner-accent)">
                  {c.required && (
                    <LearnerStatus className="mr-2" tone="active">
                      必修
                    </LearnerStatus>
                  )}
                  {c.title}
                </h3>
                <p className="mt-1 text-[13px] text-muted-foreground">
                  {c.standalone
                    ? "互动课件"
                    : mine
                      ? "已完成 " +
                        c.completedChapterCount +
                        "/" +
                        c.lessonCount +
                        " 章"
                      : c.lessonCount + " 节"}
                </p>
              </div>
              <ChevronRight
                aria-hidden="true"
                className="size-4 shrink-0 text-muted-foreground"
              />
            </Link>
          </li>
        ))}
      </ul>
    </LearnerSection>
  )
}

function HomeAccount({
  profile,
  avatar,
}: {
  profile: CurrentUser
  avatar?: string
}) {
  const name = profile.displayName.trim() || profile.username
  return (
    <aside
      aria-label="当前账号"
      className="learner-panel min-w-0 overflow-hidden @min-[48rem]/portal:col-start-2"
    >
      <div className="flex items-center gap-3 bg-(--learner-tint) p-4 @min-[48rem]/portal:px-5 @min-[48rem]/portal:py-6">
        <Avatar className="size-12">
          <AvatarImage src={avatar} alt="" />
          <AvatarFallback className="bg-card font-semibold text-(--learner-accent)">
            {Array.from(name).slice(0, 2).join("")}
          </AvatarFallback>
        </Avatar>
        <p className="min-w-0 text-base font-semibold wrap-anywhere">{name}</p>
      </div>
      <div className="flex items-start gap-3 border-t border-(--list-line) p-4 @min-[48rem]/portal:p-5">
        <Building2
          className="mt-0.5 size-4 shrink-0 text-muted-foreground"
          aria-hidden="true"
        />
        <dl className="min-w-0 space-y-1">
          <dt className="text-xs text-muted-foreground">当前组织</dt>
          <dd className="text-sm font-medium wrap-anywhere">
            {profile.organizationName?.trim() || "未提供组织名称"}
          </dd>
        </dl>
      </div>
    </aside>
  )
}

export function LearnerHome() {
  return (
    <PortalTaskAccess path="/learn" label="学习">
      <Home />
    </PortalTaskAccess>
  )
}
function Home() {
  const { profile, avatar } = useAccount()
  const {
    data: plan,
    error,
    reload,
  } = useResource<Plan>("/learner-home/schedule")
  const {
    data: courses,
    error: courseError,
    reload: reloadCourses,
  } = useResource<CourseGroup>("/learner-home/courses")
  useEffect(() => {
    function refresh() {
      if (!document.hidden) {
        reload()
        reloadCourses()
      }
    }
    window.addEventListener("focus", refresh)
    document.addEventListener("visibilitychange", refresh)
    return () => {
      window.removeEventListener("focus", refresh)
      document.removeEventListener("visibilitychange", refresh)
    }
  }, [reload, reloadCourses])
  useEffect(() => {
    if (!plan) return
    const now = new Date(plan.serverNow)
    const midnight = new Date(now)
    midnight.setHours(24, 0, 0, 0)
    const next = plan.refreshAt
      ? Math.min(midnight.getTime(), Date.parse(plan.refreshAt))
      : midnight.getTime()
    const timer = setTimeout(reload, Math.max(500, next - now.getTime() + 100))
    return () => clearTimeout(timer)
  }, [plan, reload])
  const tasks = plan
    ? homeTasks(plan, profile?.id ?? profile?.username ?? "")
    : []
  const hasCourses = !!courses?.items.length
  return (
    <div className="grid min-w-0 grid-cols-1 items-start gap-3 md:gap-4 @min-[48rem]/portal:grid-cols-[minmax(0,1fr)_clamp(15rem,27%,20rem)]">
      <h1 className="sr-only">我的学习</h1>
      {profile && <HomeAccount profile={profile} avatar={avatar} />}
      <div className="grid min-w-0 gap-3 md:gap-4 @min-[48rem]/portal:col-start-1 @min-[48rem]/portal:row-start-1">
        {error ? (
          <PortalTaskError error={error} retry={reload} />
        ) : !plan ? (
          <PortalTaskLoading label="学习安排" />
        ) : (
          tasks.length > 0 && <Schedule rows={tasks} />
        )}
        {courseError ? (
          <PortalTaskError error={courseError} retry={reloadCourses} />
        ) : !courses ? (
          <PortalTaskLoading label="课程" />
        ) : (
          hasCourses && <Courses {...courses} />
        )}
        {plan && courses && !tasks.length && !hasCourses && (
          <EmptyState
            className="border bg-card"
            text={plan.records ? "暂无新的学习安排" : "暂无学习内容"}
            description={
              plan.records
                ? "可在个人中心查看练习记录和考试记录。"
                : "组织发布课程或安排练习、考试后，内容会显示在这里。"
            }
          />
        )}
      </div>
    </div>
  )
}
