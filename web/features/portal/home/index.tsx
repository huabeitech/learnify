"use client"

import { ArrowRight, ChevronRight } from "lucide-react"
import Link from "next/link"
import { useEffect } from "react"
import { useAccount } from "@/components/account-provider"
import { EmptyState } from "@/components/empty-state"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import { CourseCover } from "@/features/courses/media"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"
import { openExamWindow, examWindowBlocked } from "../exams/exam-window"
import {
  learnerEntryClass,
  LearnerSection,
  LearnerStatus,
} from "../learner-section"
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

function TaskRow({ task, first }: { task: Task; first: boolean }) {
  const { title, time, kind, active, path, action } = task
  const exam = kind === "考试"
  const deadline = (
    <span className={task.urgent ? "text-(--warning-foreground)" : undefined}>
      {time}
    </span>
  )
  return (
    <li className="grid min-h-20 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 py-2.5 text-[13px] text-muted-foreground md:gap-y-1.5 md:py-4 md:text-sm">
      {first && (
        <div className="col-span-2 flex flex-wrap items-center gap-2 md:col-span-1">
          <LearnerStatus
            tone={
              task.scheduled ? "warning" : active || exam ? "active" : undefined
            }
          >
            {task.status}
          </LearnerStatus>
          {deadline}
        </div>
      )}
      <h3
        className={cn(
          "col-span-2 font-semibold wrap-anywhere text-foreground md:col-span-1",
          first
            ? "text-[15px] md:text-base"
            : "self-end text-[15px] max-md:text-sm"
        )}
      >
        {!first && (
          <LearnerStatus
            className="mr-2 align-middle"
            tone={exam ? "active" : undefined}
          >
            {kind}
          </LearnerStatus>
        )}
        {title}
      </h3>
      <div
        className={cn(
          "col-start-1 flex flex-wrap items-center gap-x-3 gap-y-1 tabular-nums",
          !first && "self-start max-md:flex-col max-md:items-start"
        )}
      >
        {!first && (
          <>
            {deadline}
            <span
              aria-hidden="true"
              className="hidden h-3.5 w-px bg-(--learner-control-border) md:block"
            />
          </>
        )}
        <span>{task.info}</span>
      </div>
      <Button
        nativeButton={false}
        variant={active ? "default" : "secondary"}
        className={cn(
          "learner-action col-start-2 min-w-22 md:h-[34px] md:min-w-25 md:text-[13px]",
          first
            ? "row-start-3 md:row-span-3 md:row-start-1"
            : "row-start-2 md:row-span-2 md:row-start-1",
          !active && learnerEntryClass
        )}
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
        {first && <ArrowRight aria-hidden="true" data-icon="inline-end" />}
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
      <ul className="divide-y divide-(--list-line) px-3 md:px-5">
        {rows.slice(0, 4).map((task, i) => (
          <TaskRow task={task} key={task.key} first={i === 0} />
        ))}
      </ul>
    </LearnerSection>
  )
}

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
      <ul className="divide-y divide-(--list-line) px-3 md:px-5">
        {items.slice(0, 3).map((c) => (
          <li key={(c.library ? "library" : "learning") + c.id}>
            <Link
              href={coursePath(c, mine)}
              target={mine ? undefined : "_blank"}
              rel="noopener noreferrer"
              className="group -mx-3 flex min-h-18 items-center gap-3 px-3 py-2.5 hover:bg-(--list-hover) md:-mx-5 md:min-h-20 md:gap-4 md:px-5 md:py-3"
            >
              <CourseCover
                source={c.coverUrl}
                className="w-24 shrink-0 bg-(--learner-tint) text-(--learner-accent) max-[375px]:w-20 md:w-28"
              />
              <div className="min-w-0 flex-1">
                <h3 className="text-[15px] font-semibold wrap-anywhere group-hover:text-(--learner-accent) max-md:text-sm">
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
export function LearnerHome() {
  return (
    <PortalTaskAccess path="/learn" label="学习">
      <Home />
    </PortalTaskAccess>
  )
}
function Home() {
  const { profile } = useAccount()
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
    <div
      className={cn(
        "grid min-w-0 grid-cols-1 items-start gap-3 md:gap-4",
        tasks.length > 0 &&
          hasCourses &&
          "lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
      )}
    >
      <h1 className="sr-only">我的学习</h1>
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
  )
}
