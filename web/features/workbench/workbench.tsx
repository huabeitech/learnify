"use client"

import Image from "next/image"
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
  Sparkles,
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
import { coursesURL, type Course } from "@/features/courses/api"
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
const tones = {
  blue: "bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-300",
  teal: "bg-teal-50 text-teal-700 dark:bg-teal-950 dark:text-teal-300",
  violet:
    "bg-violet-50 text-violet-700 dark:bg-violet-950 dark:text-violet-300",
  orange:
    "bg-orange-50 text-orange-800 dark:bg-orange-950 dark:text-orange-300",
  sky: "bg-sky-50 text-sky-700 dark:bg-sky-950 dark:text-sky-300",
}
const eventStyles = {
  exam: { tone: tones.blue, verb: "提交了" },
  practice: { tone: tones.teal, verb: "完成了" },
  course: { tone: tones.violet, verb: "报名了" },
}
type Entry = [string, string, LucideIcon, keyof typeof tones]
const metrics: Record<string, Entry> = {
  users: ["单位人员", "settings/departments", UsersRound, "blue"],
  courses: ["课程总数", "courses", BookOpen, "teal"],
  questions: ["题库试题", "exams/questions", LibraryBig, "violet"],
  papers: ["试卷总数", "exams/papers", Files, "sky"],
  practices: ["练习总数", "practices", ListChecks, "orange"],
  exams: ["考试总数", "exams/list", ClipboardCheck, "blue"],
}
const shortcuts: Entry[] = [
  ["新建课程", "courses?workbench=new", BookPlus, "blue"],
  ["新建考试", "exams/list?workbench=new", ClipboardPenLine, "sky"],
  ["新建练习", "practices?workbench=new", ListChecks, "teal"],
  ["新建试卷", "exams/papers?workbench=new", FilePenLine, "orange"],
  ["录入试题", "exams/questions?workbench=new", SquarePen, "sky"],
  ["AI 导入试卷", "exams/paper-imports", Sparkles, "violet"],
  ["组织架构", "settings/departments", Network, "blue"],
  ["权限管理", "settings/permissions", ShieldCheck, "teal"],
]
const todos: Record<string, Entry> = {
  pending: [
    "待阅卷答卷",
    "exams/records?workbench=pending",
    ClipboardCheck,
    "blue",
  ],
  closing: ["即将截止的考试", "exams/list?workbench=closing", Clock3, "orange"],
}
const panel = "rounded-md bg-card text-card-foreground p-4 md:p-6"
const focusRing = "focus-visible:outline-2 focus-visible:outline-ring"

function Block({
  title,
  extra,
  children,
  className,
}: {
  title: string
  extra?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <section className={cn(panel, className)}>
      <div className="mb-4 flex items-center justify-between gap-2">
        <h2 className="text-base font-semibold">{title}</h2>
        {extra}
      </div>
      {children}
    </section>
  )
}

function Empty({
  children,
  icon: Icon,
}: {
  children: ReactNode
  icon: LucideIcon
}) {
  return (
    <div className="flex min-h-20 flex-1 flex-col items-center justify-center gap-2 text-sm text-muted-foreground">
      <Icon aria-hidden className="size-7 opacity-60" />
      {children}
    </div>
  )
}

function timeLabel(at: string | null) {
  if (!at) return "长期有效"
  const date = new Date(at)
  return format(date, isToday(date) ? "今天 HH:mm" : "M 月 d 日 HH:mm")
}

function eventTime(at: string) {
  const date = new Date(at)
  if (Math.abs(Date.now() - date.getTime()) < 60000) return "刚刚"
  if (isToday(date))
    return formatDistanceToNowStrict(date, { locale: zhCN, addSuffix: true })
  return format(date, isYesterday(date) ? "昨天 HH:mm" : "MM-dd HH:mm")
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
  const tone = exam ? tones.blue : tones.teal
  const percent = row.total ? Math.round((row.done * 100) / row.total) : 0
  const label = exam ? (results ? "查看成绩" : "查看详情") : "参与情况"
  return (
    <button
      type="button"
      onClick={open}
      className={cn(
        focusRing,
        "grid min-h-[88px] w-full cursor-pointer grid-cols-[48px_1fr_auto] items-center gap-x-4 gap-y-3 py-4 text-left md:grid-cols-[48px_minmax(0,1fr)_30%_auto]"
      )}
    >
      <span
        className={cn(
          tone,
          "grid size-12 place-items-center rounded-md font-medium"
        )}
      >
        {exam ? "考试" : "练习"}
      </span>
      <span className="min-w-0">
        <span className="flex flex-wrap items-center gap-2">
          <span className="font-semibold wrap-anywhere md:text-base">
            {row.title}
          </span>
          <span className={cn(tone, "rounded-sm px-2 py-0.5 text-xs")}>
            {row.scheduled ? "待开放" : exam ? "开放中" : "进行中"}
          </span>
        </span>
        <span
          className={cn(
            "mt-1 block text-[13px] text-muted-foreground",
            row.at &&
              isToday(row.at) &&
              !row.scheduled &&
              "text-[var(--warning-foreground)]"
          )}
        >
          {timeLabel(row.at)}
          {row.at && (row.scheduled ? " 开始" : " 截止")}
        </span>
      </span>
      <span className="col-span-2 col-start-2 row-start-2 md:col-span-1 md:col-start-3 md:row-start-1">
        {row.scheduled ? (
          <span>应考 {row.total} 人</span>
        ) : (
          <>
            <span className="flex justify-between gap-1 tabular-nums">
              <span className="text-muted-foreground">
                {exam ? "已交卷" : "已完成"} {row.done} / {row.total} 人
              </span>
              <span>{row.total ? percent + "%" : "—"}</span>
            </span>
            <span className="mt-2 block h-1.5 overflow-hidden rounded-sm bg-muted">
              <span
                className={cn(
                  "block h-full rounded-sm",
                  exam ? "bg-blue-600" : "bg-teal-600"
                )}
                style={{ width: percent + "%" }}
              />
            </span>
          </>
        )}
      </span>
      <span className="col-start-3 row-start-1 md:col-start-4 md:ml-4 xl:ml-14">
        <ChevronRight className="size-4 md:hidden" />
        <span className="max-md:sr-only md:rounded-md md:border md:px-4 md:py-2">
          {label}
        </span>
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
  const can = (permission: string) =>
    !!(profile.isOrgAdmin || profile.permissions?.includes(permission))
  const results = can("exam:results")
  const showSchedule =
    totals.exams !== undefined || totals.practices !== undefined
  const showCourses = totals.courses !== undefined
  const showEvents =
    showCourses || results || can("exam:grade") || can("practice:manage")
  const counts = Object.entries(metrics).filter(
    ([k]) => totals[k] !== undefined
  )
  const tasks = Object.entries(todos).filter(([k]) => totals[k] !== undefined)
  const actions = shortcuts.filter(([, url]) =>
    url.startsWith("exams/list")
      ? can("exam:manage")
      : canAccessDashboardPath(profile, "/dashboard/" + url.split("?")[0])
  )
  return (
    <section aria-label="工作台" className="grid gap-3 text-sm md:gap-4">
      {counts.length > 0 && (
        <div
          className={cn(
            panel,
            "grid grid-cols-3 gap-y-4 px-0 md:grid-cols-[repeat(auto-fit,minmax(110px,1fr))] md:divide-x md:px-0"
          )}
        >
          {counts.map(([key, [label, path, Icon, tone]]) => (
            <Link
              key={key}
              href={"/dashboard/" + path}
              className={cn(
                focusRing,
                "flex items-center justify-center gap-4"
              )}
            >
              <span
                className={cn(
                  tones[tone],
                  "hidden size-11 place-items-center rounded-md lg:grid"
                )}
              >
                <Icon className="size-[22px]" />
              </span>
              <span className="text-center lg:min-w-20 lg:text-left">
                <span className="text-[13px] text-muted-foreground md:text-sm">
                  {label}
                </span>
                <strong className="mt-1 block text-2xl leading-9 tabular-nums xl:text-3xl">
                  {totals[key]?.toLocaleString()}
                </strong>
              </span>
            </Link>
          ))}
        </div>
      )}
      <div
        className={cn(
          "grid min-w-0 gap-3 md:gap-4",
          (showCourses || showSchedule) &&
            "lg:grid-cols-[minmax(0,2fr)_minmax(360px,1fr)]"
        )}
      >
        {showSchedule && (
          <Block
            title="近期安排"
            className="order-2 flex flex-col pb-2 md:pb-2 lg:order-1"
            extra={
              <span className="flex items-center gap-2 text-[13px] text-muted-foreground">
                <CalendarDays className="size-4" />
                {format(new Date(), "M 月 d 日  EEEE", { locale: zhCN })}
              </span>
            }
          >
            {schedule.length ? (
              <div className="divide-y">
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
              <Empty icon={CalendarDays}>暂无近期安排</Empty>
            )}
          </Block>
        )}
        {actions.length > 0 && (
          <Block
            title="快捷操作"
            className={cn(
              "order-4 px-2 md:px-3 lg:order-2",
              showSchedule ? "lg:col-start-2" : "lg:row-start-1",
              showCourses && !showSchedule && "lg:col-start-2"
            )}
          >
            <nav aria-label="快捷操作" className="grid grid-cols-4 gap-y-3">
              {actions.map(([label, path, Icon, tone]) => (
                <Link
                  key={path}
                  href={"/dashboard/" + path}
                  className={cn(
                    focusRing,
                    "flex flex-col items-center gap-2 py-1 text-xs xl:text-sm"
                  )}
                >
                  <span
                    className={cn(
                      "grid size-10 place-items-center rounded-md",
                      tones[tone]
                    )}
                  >
                    <Icon className="size-5" />
                  </span>
                  {label}
                </Link>
              ))}
            </nav>
          </Block>
        )}
        {showCourses && (
          <Block
            title="最近课程"
            className={cn(
              "order-3 flex flex-col lg:col-start-1",
              !showSchedule && "lg:row-start-1"
            )}
            extra={
              <Link
                href="/dashboard/courses"
                className="flex items-center gap-1 text-[13px] text-muted-foreground hover:text-primary"
              >
                全部课程
                <ChevronRight className="size-4" />
              </Link>
            }
          >
            {courses.length ? (
              <div className="grid gap-5 md:grid-cols-2">
                {courses.map((c, index) => (
                  <button
                    type="button"
                    key={c.id}
                    onClick={() => setCourse(c)}
                    className={cn(
                      focusRing,
                      "grid cursor-pointer grid-cols-[35%_1fr] items-center gap-3 text-left md:block"
                    )}
                  >
                    {c.coverUrl ? (
                      <CourseCover
                        source={c.coverUrl}
                        className="aspect-[2/1] w-full"
                      />
                    ) : (
                      <Image
                        alt=""
                        unoptimized
                        width={440}
                        height={220}
                        src={
                          index === 0
                            ? "/workbench/mountain.svg"
                            : "/workbench/coast.svg"
                        }
                        className="aspect-[2/1] w-full rounded-md"
                      />
                    )}
                    <span className="flex items-center justify-between gap-1 md:mt-4">
                      <span>
                        <strong className="block font-semibold wrap-anywhere md:text-base">
                          {c.title}
                        </strong>
                        <span className="mt-1 block text-[13px] text-muted-foreground md:mt-2 md:text-sm">
                          {c.lessonCount} 章　·　{c.learnerCount} 人学习
                          <span className="hidden xl:inline">
                            　·　{c.viewCount} 次查看
                          </span>
                        </span>
                      </span>
                      <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
                    </span>
                  </button>
                ))}
              </div>
            ) : (
              <Empty icon={BookOpen}>暂无已发布课程</Empty>
            )}
          </Block>
        )}
        {(tasks.length > 0 || showEvents) && (
          <div
            className={cn(
              "contents lg:order-4 lg:flex lg:flex-col lg:gap-4",
              showSchedule && showCourses && "lg:col-start-2",
              !showCourses && "lg:col-span-full"
            )}
          >
            {tasks.length > 0 && (
              <Block title="待办事项" className="order-1 pb-3 md:pb-3">
                <div className="divide-y">
                  {tasks.map(([key, [label, path, Icon, tone]]) => (
                    <Link
                      href={"/dashboard/" + path}
                      key={key}
                      className={cn(
                        focusRing,
                        "flex min-h-11 items-center gap-3"
                      )}
                    >
                      <span className={cn(tones[tone], "bg-transparent!")}>
                        <Icon className="size-[18px]" />
                      </span>
                      {label}
                      <strong
                        className={cn(
                          tones[tone],
                          "ml-auto bg-transparent! text-base"
                        )}
                      >
                        {totals[key]}
                      </strong>
                      <ChevronRight className="size-4 text-muted-foreground" />
                    </Link>
                  ))}
                </div>
              </Block>
            )}
            {showEvents && (
              <Block
                title="最近动态"
                className="order-5 flex flex-1 flex-col pb-3 md:pb-3"
              >
                {events.length ? (
                  events.map((event, i) => (
                    <div
                      key={i}
                      className="flex min-h-11 items-center gap-2 py-1.5"
                    >
                      <span
                        className={cn(
                          "grid size-8 shrink-0 place-items-center rounded-md",
                          eventStyles[event.kind].tone
                        )}
                      >
                        {event.name.slice(-1) || "学"}
                      </span>
                      <div className="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-1 text-[13px]">
                        <span className="wrap-anywhere">
                          {event.name || "学员"}{" "}
                          <span className="text-muted-foreground">
                            {eventStyles[event.kind].verb}
                          </span>
                          《{event.title}》
                        </span>
                        <time
                          dateTime={event.at}
                          className="text-xs text-muted-foreground"
                        >
                          {eventTime(event.at)}
                        </time>
                      </div>
                    </div>
                  ))
                ) : (
                  <Empty icon={Clock3}>暂无学习动态</Empty>
                )}
              </Block>
            )}
          </div>
        )}
      </div>
      {item?.kind === "practice" && (
        <Roster
          row={{
            id: Number(item.id),
            title: item.title,
            count: item.questions,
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
export function Workbench() {
  const { profile } = useDashboardAccount()
  const result = useResource<Summary>("/training/workbench")
  if (result.error)
    return <ReadError error={result.error} retry={result.reload} />
  if (!profile || !result.data) return <Skeleton className="h-28 w-full" />
  return <Dashboard profile={profile} data={result.data} />
}
