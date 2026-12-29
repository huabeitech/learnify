"use client"

import { Permission, type PermissionCode } from "@/src/generated/permissions"

import Link from "next/link"
import { useState, type ReactNode } from "react"
import {
  format,
  isToday,
  isYesterday,
  formatDistanceToNowStrict,
} from "date-fns"
import { zhCN } from "date-fns/locale"
import {
  BookOpen,
  BookPlus,
  CalendarDays,
  ChevronRight,
  ClipboardCheck,
  ClipboardPenLine,
  Clock3,
  FilePenLine,
  Files,
  LibraryBig,
  ListChecks,
  Network,
  ShieldCheck,
  FileUp,
  SquarePen,
  UsersRound,
  type LucideIcon,
} from "lucide-react"
import { useDashboardAccount } from "@/components/dashboard-account"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Skeleton } from "@/components/ui/skeleton"
import { ProjectDialog } from "@/components/project-dialog"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  canAccessDashboardPath,
  type DashboardUser,
} from "@/lib/dashboard-menu"
import {
  coursesURL,
  formatCourseStats,
  type Course,
} from "@/features/courses/api"
import { CourseCover } from "@/features/courses/media"
import { Reader } from "@/features/courses/page"
import { ExamOverview, ExamResults } from "@/features/exams/management/results"
import { Roster } from "@/features/practices/page"
import { cn } from "@/lib/utils"

type Schedule = {
  kind: "exam" | "practice"
  id: string
  title: string
  at: string | null
  scheduled: boolean
  done: number
  total: number
  questions: number
}
type Activity = {
  kind: "exam" | "practice" | "course"
  title: string
  name: string
  at: string
}
type Summary = {
  totals: Partial<Record<string, number>>
  courses: Course[]
  schedule: Schedule[]
  events: Activity[]
}
const eventStyles = {
  exam: { icon: ClipboardCheck, verb: "提交了" },
  practice: { icon: ListChecks, verb: "完成了" },
  course: { icon: BookOpen, verb: "报名了" },
}
type Entry = [string, string, LucideIcon]
const metrics: Record<string, Entry> = {
  users: ["组织成员", "settings/departments", UsersRound],
  courses: ["课程总数", "courses", BookOpen],
  questions: ["题库试题", "exams/questions", LibraryBig],
  papers: ["试卷总数", "exams/papers", Files],
  practices: ["练习总数", "practices", ListChecks],
  exams: ["考试总数", "exams/list", ClipboardCheck],
}
const shortcuts: Entry[] = [
  ["新建课程", "courses?workbench=new", BookPlus],
  ["新建考试", "exams/list?workbench=new", ClipboardPenLine],
  ["新建练习", "practices?workbench=new", ListChecks],
  ["新建试卷", "exams/papers?workbench=new", FilePenLine],
  ["录入试题", "exams/questions?workbench=new", SquarePen],
  ["AI 导入试卷", "exams/paper-imports", FileUp],
  ["组织架构", "settings/departments", Network],
  ["权限管理", "settings/permissions", ShieldCheck],
]
const todos: Record<string, Entry> = {
  pending: ["待阅卷答卷", "exams/records?workbench=pending", ClipboardCheck],
  closing: ["即将截止的考试", "exams/list?workbench=closing", Clock3],
}
function timeLabel(at: string | null) {
  if (!at) return "长期有效"
  const date = new Date(at)
  return format(date, isToday(date) ? "今天 HH:mm" : "M 月 d 日 HH:mm")
}

function ActivityIcon({ kind }: Pick<Activity, "kind">) {
  const Icon = eventStyles[kind].icon
  return (
    <Icon aria-hidden className="mt-0.5 size-4 shrink-0 text-(--menu-icon)" />
  )
}

function eventTime(at: string) {
  const date = new Date(at)
  if (Math.abs(Date.now() - date.getTime()) < 60000) return "刚刚"
  if (isToday(date))
    return formatDistanceToNowStrict(date, { locale: zhCN, addSuffix: true })
  return format(date, isYesterday(date) ? "昨天 HH:mm" : "MM-dd HH:mm")
}

const interactive =
  "transition-colors hover:bg-muted/70 active:bg-muted focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring motion-reduce:transition-none"

function Block({
  title,
  extra,
  children,
  className,
}: {
  className?: string
  title: string
  extra?: ReactNode
  children: ReactNode
}) {
  return (
    <section className={cn("workspace-surface flex flex-col", className)}>
      <div className="flex min-h-[52px] items-center justify-between gap-2 px-4 xl:px-5">
        <h2 className="text-[15px] font-semibold">{title}</h2>
        {extra}
      </div>
      {children}
    </section>
  )
}

function Empty({ children }: { children: ReactNode }) {
  return (
    <div className="grid min-h-28 flex-1 place-items-center border-t text-muted-foreground">
      {children}
    </div>
  )
}

function RecentCourses({
  courses,
  open,
}: {
  courses: Course[]
  open: (course: Course) => void
}) {
  const columns =
    "grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 px-4 text-right @lg:grid-cols-[minmax(0,1fr)_80px_80px_80px] xl:px-5"
  return (
    <Block
      title="最近课程"
      extra={
        <Link
          href="/dashboard/courses"
          className="flex min-h-11 items-center gap-1 text-[13px] text-(--nav-selected-text) hover:underline"
        >
          全部课程
          <ChevronRight className="size-4" />
        </Link>
      }
    >
      {courses.length ? (
        <div className="@container">
          <div
            className={cn(
              columns,
              "hidden h-9 border-y bg-muted/60 text-xs font-medium text-muted-foreground @lg:grid"
            )}
          >
            <span className="text-left">课程名称</span>
            <span>课程内容</span>
            <span>查看次数</span>
            <span>报名人数</span>
          </div>
          {courses.map((c) => (
            <button
              type="button"
              key={c.id}
              onClick={() => open(c)}
              className={cn(
                columns,
                interactive,
                "group min-h-[52px] w-full cursor-pointer border-t py-2 text-[13px] @lg:first-of-type:border-0"
              )}
            >
              <span className="flex min-w-0 items-center gap-3 text-left">
                <CourseCover
                  source={c.coverUrl}
                  small
                  className="rounded-[4px] bg-muted text-muted-foreground"
                />
                <span className="min-w-0">
                  <strong
                    className="line-clamp-2 font-medium wrap-anywhere group-hover:text-(--nav-selected-text)"
                    title={c.title}
                  >
                    {c.title}
                  </strong>
                  <span className="mt-1 block text-xs text-muted-foreground @lg:hidden">
                    {c.standalone ? "互动课件" : c.lessonCount + " 节"} ·{" "}
                    {formatCourseStats(c)}
                  </span>
                </span>
              </span>
              <span className="hidden text-muted-foreground @lg:block">
                {c.standalone ? "互动课件" : c.lessonCount + " 节"}
              </span>
              <span className="hidden @lg:block">
                {c.viewCount.toLocaleString()}
              </span>
              <span className="hidden font-semibold @lg:block">
                {c.learnerCount.toLocaleString()}
              </span>
              <ChevronRight className="size-4 text-muted-foreground @lg:hidden" />
            </button>
          ))}
        </div>
      ) : (
        <Empty>暂无已发布课程</Empty>
      )}
    </Block>
  )
}

function ScheduleRow({
  row,
  results,
  open,
}: {
  row: Schedule
  results: boolean
  open: () => void
}) {
  const exam = row.kind === "exam"
  const percent = row.total ? Math.round((row.done * 100) / row.total) : 0
  return (
    <button
      type="button"
      onClick={open}
      className={cn(
        interactive,
        "grid w-full cursor-pointer grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-2 border-t px-4 py-3 text-left text-[13px] xl:px-5 @lg:grid-cols-[minmax(0,1fr)_32%_auto]"
      )}
    >
      <span className="min-w-0">
        <span className="flex items-start gap-2">
          <span
            className={cn(
              "shrink-0 rounded-xs px-1.5 text-xs leading-5",
              exam
                ? "bg-(--nav-selected-bg) text-(--nav-selected-text)"
                : "bg-muted text-muted-foreground"
            )}
          >
            {exam ? "考试" : "练习"}
          </span>
          <strong className="font-medium wrap-anywhere">{row.title}</strong>
        </span>
        <span
          className={cn(
            "mt-1 block text-xs text-muted-foreground",
            row.at &&
              isToday(row.at) &&
              !row.scheduled &&
              "text-(--warning-foreground)"
          )}
        >
          {row.scheduled ? "待开放" : exam ? "开放中" : "进行中"} ·{" "}
          {timeLabel(row.at)}
          {row.at && (row.scheduled ? " 开始" : " 截止")}
        </span>
      </span>
      <span className="col-span-full row-start-2 text-xs @lg:col-span-1 @lg:col-start-2 @lg:row-start-1">
        {row.scheduled ? (
          <>应考 {row.total} 人</>
        ) : (
          <>
            <span className="flex flex-wrap justify-between gap-1">
              <span>
                {exam ? "已交卷" : "已完成一次"} {row.done} / {row.total} 人
              </span>
              <span>{row.total ? percent + "%" : "—"}</span>
            </span>
            <span className="mt-1.5 block h-1.5 overflow-hidden rounded-xs bg-muted">
              <span
                className="block h-full bg-(--menu-marker)"
                style={{ width: percent + "%" }}
              />
            </span>
          </>
        )}
      </span>
      <span className="text-(--nav-selected-text)">
        {exam ? (results ? "查看成绩" : "查看详情") : "参与情况"}
      </span>
    </button>
  )
}
function Dashboard({
  profile,
  data,
}: {
  profile: DashboardUser
  data: Summary
}) {
  const { totals, schedule, courses, events } = data
  const [course, setCourse] = useState<Course>()
  const [item, setItem] = useState<Schedule>()
  const [header, setHeader] = useState<HTMLDivElement | null>(null)
  const can = (permission: PermissionCode) =>
    !!(profile.isOrgAdmin || profile.permissions?.includes(permission))
  const results = can(Permission.ExamResults)
  const showSchedule =
    totals.exams !== undefined || totals.practices !== undefined
  const showCourses = totals.courses !== undefined
  const showEvents =
    showCourses ||
    results ||
    can(Permission.ExamGrade) ||
    can(Permission.PracticeManage)
  const counts = Object.entries(metrics).filter(
    ([k]) => totals[k] !== undefined
  )
  const tasks = Object.entries(todos).filter(([k]) => totals[k] !== undefined)
  const actions = shortcuts.filter(([, url]) =>
    url.startsWith("exams/list")
      ? can(Permission.ExamManage)
      : canAccessDashboardPath(profile, "/dashboard/" + url.split("?")[0])
  )
  return (
    <section
      aria-label="工作台"
      className="@container grid gap-3 text-sm tabular-nums md:gap-4"
    >
      {profile.isOrgAdmin && <MyService />}
      {counts.length > 0 && (
        <div
          className={cn(
            "workspace-surface grid grid-cols-3 gap-y-4 py-4 @2xl:grid-cols-[repeat(auto-fit,minmax(100px,1fr))] @2xl:py-5",
            counts.length < 3 && "flex"
          )}
        >
          {counts.map(([key, [label, path, Icon]]) => (
            <Link
              key={key}
              href={"/dashboard/" + path}
              className={cn(
                interactive,
                "group relative min-w-0 px-3 before:absolute before:inset-y-0.5 before:left-0 before:border-l before:border-border first:before:hidden @max-2xl:nth-[3n+1]:before:hidden @lg:px-5 @5xl:px-7",
                counts.length < 3 && "min-w-28 @2xl:min-w-44"
              )}
            >
              <span className="flex items-center gap-2 text-[13px] font-medium text-muted-foreground group-hover:text-(--nav-selected-text)">
                {label}
                <Icon
                  aria-hidden
                  className="hidden size-4 @5xl:block"
                  strokeWidth={1.6}
                />
              </span>
              <strong className="mt-1 block text-xl leading-tight font-semibold wrap-anywhere @lg:text-[26px] @5xl:text-[30px]">
                {totals[key]?.toLocaleString()}
              </strong>
            </Link>
          ))}
        </div>
      )}
      <div
        className={cn(
          "grid min-w-0 items-start gap-3 md:gap-4",
          (showCourses || showSchedule) &&
            "@3xl:grid-cols-[minmax(0,1.6fr)_minmax(310px,1fr)]"
        )}
      >
        {(showSchedule || showCourses) && (
          <div className="contents @3xl:grid @3xl:min-w-0 @3xl:gap-4">
            {showSchedule && (
              <Block
                title="近期安排"
                extra={
                  <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
                    <CalendarDays className="size-3.5" />
                    {format(new Date(), "M 月 d 日  EEEE", { locale: zhCN })}
                  </span>
                }
              >
                {schedule.length ? (
                  <div className="@container">
                    {schedule.map((row) => (
                      <ScheduleRow
                        key={row.kind + row.id}
                        row={row}
                        results={results}
                        open={() => setItem(row)}
                      />
                    ))}
                  </div>
                ) : (
                  <Empty>暂无近期安排</Empty>
                )}
              </Block>
            )}
            {showCourses && (
              <RecentCourses courses={courses} open={setCourse} />
            )}
          </div>
        )}
        <div className="contents @3xl:grid @3xl:min-w-0 @3xl:gap-4">
          {actions.length > 0 && (
            <Block title="快捷操作">
              <nav
                aria-label="快捷操作"
                className={cn(
                  "grid grid-cols-4 gap-1 border-t p-2",
                  actions.length < 4 && "flex flex-wrap"
                )}
              >
                {actions.map(([label, path, Icon]) => (
                  <Link
                    key={path}
                    href={"/dashboard/" + path}
                    className={cn(
                      interactive,
                      "flex min-h-11 flex-col items-center justify-center gap-2 rounded-[4px] py-3 text-xs hover:text-(--nav-selected-text) @5xl:text-[13px]",
                      actions.length < 4 && "flex-row px-3"
                    )}
                  >
                    <Icon
                      className="size-[19px] text-(--menu-icon)"
                      strokeWidth={1.7}
                    />
                    {label}
                  </Link>
                ))}
              </nav>
            </Block>
          )}
          {tasks.length > 0 && (
            <Block title="待办事项" className="order-first @3xl:order-none">
              {tasks.map(([key, [label, path, Icon]]) => (
                <Link
                  key={key}
                  href={"/dashboard/" + path}
                  className={cn(
                    interactive,
                    "flex min-h-12 items-center gap-2.5 border-t px-4 text-[13px] xl:px-5"
                  )}
                >
                  <Icon className="size-4 text-(--menu-icon)" />
                  {label}
                  <strong
                    className={cn(
                      "ml-auto text-lg font-semibold",
                      !totals[key]
                        ? "text-muted-foreground"
                        : key === "closing"
                          ? "text-(--warning-foreground)"
                          : "text-(--nav-selected-text)"
                    )}
                  >
                    {totals[key]}
                  </strong>
                  <ChevronRight className="size-4 text-muted-foreground" />
                </Link>
              ))}
            </Block>
          )}
          {showEvents && (
            <Block title="最近动态">
              {events.length ? (
                events.map((event, i) => (
                  <div
                    key={i}
                    className="flex min-h-[52px] items-start gap-2.5 border-t px-4 py-3.5 text-[13px] xl:px-5"
                  >
                    <ActivityIcon kind={event.kind} />
                    <span className="min-w-0 flex-1 wrap-anywhere">
                      <span className="font-medium">
                        {event.name || "学员"}
                      </span>{" "}
                      <span className="text-muted-foreground">
                        {eventStyles[event.kind].verb}
                      </span>
                      《{event.title}》
                    </span>
                    <time
                      className="shrink-0 text-xs leading-5 text-muted-foreground"
                      dateTime={event.at}
                    >
                      {eventTime(event.at)}
                    </time>
                  </div>
                ))
              ) : (
                <Empty>暂无学习动态</Empty>
              )}
            </Block>
          )}
        </div>
      </div>
      {item?.kind === "practice" && (
        <Roster
          row={{
            id: Number(item.id),
            title: item.title,
          }}
          close={() => setItem(undefined)}
        />
      )}
      {item?.kind === "exam" && (
        <ProjectDialog
          open
          onOpenChange={(v) => {
            if (!v) setItem(undefined)
          }}
          title={(results ? "考试成绩" : "考试详情") + " · " + item.title}
          size={results ? "xxl" : "lg"}
        >
          {results ? (
            <ExamResults id={item.id} />
          ) : (
            <ExamOverview id={item.id} />
          )}
        </ProjectDialog>
      )}
      {course && (
        <ProjectDialog
          open
          defaultFullscreen
          onOpenChange={(v) => {
            if (!v) setCourse(undefined)
          }}
          title={course.title}
          bodyScrollable={false}
          bodyClassName="flex min-w-0 flex-col overflow-hidden"
          headerActions={<div ref={setHeader} className="contents" />}
        >
          <Reader
            url={coursesURL + "/" + course.id}
            stats={course}
            headerHost={header}
          />
        </ProjectDialog>
      )}
    </section>
  )
}
import { MyService } from "@/features/admin/billing"
export function Workbench() {
  const { profile } = useDashboardAccount()
  const result = useResource<Summary>("/training/workbench")
  if (result.error && profile?.isOrgAdmin)
    return (
      <>
        <MyService />
        <ReadError error={result.error} retry={result.reload} />
      </>
    )
  if (result.error)
    return <ReadError error={result.error} retry={result.reload} />
  if (!profile || !result.data) return <Skeleton className="h-28 w-full" />
  return <Dashboard profile={profile} data={result.data} />
}
