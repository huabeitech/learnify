"use client"
import {
  ArrowRight,
  BookOpen,
  ChevronRight,
  ClipboardCheck,
  Clock3,
  FilePenLine,
  History,
  ListChecks,
} from "lucide-react"
import { useEffect } from "react"
import { useTheme } from "next-themes"
import { useAccount } from "@/components/account-provider"
import { CourseCover } from "@/features/courses/media"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  PortalTaskAccess,
  PortalTaskLoading,
  PortalTaskError,
} from "../task-access"
import { openExamWindow, examWindowBlocked } from "../exams/exam-window"
import { toast } from "@/components/ui/toast"
import {
  homeTask,
  coursePath,
  type Course,
  type Task,
  type Plan,
  type CourseGroup,
} from "./data"
import "./home.css"
import { buttonVariants } from "@/components/ui/button"
import { Landscape } from "./landscape"
function Action({
  path,
  title,
  main = false,
}: {
  path: string
  title: string
  main?: boolean
}) {
  return (
    <a
      href={path}
      target={
        path.startsWith("/learn/courses/learning/") ? undefined : "_blank"
      }
      rel="noopener noreferrer"
      onClick={(event) => {
        if (
          path.includes("/attempt?") &&
          !event.ctrlKey &&
          !event.metaKey &&
          !event.shiftKey &&
          !event.altKey
        ) {
          event.preventDefault()
          if (!openExamWindow(path))
            toast.add({ title: examWindowBlocked, type: "error" })
        }
      }}
      className={buttonVariants({
        variant: main ? "default" : "outline",
        className: main ? "go" : "row-go",
      })}
    >
      {title}
      {main && <ArrowRight aria-hidden="true" size={16} />}
    </a>
  )
}
function Section({
  name,
  links = [],
  children,
}: {
  name: string
  links?: string[][]
  children: React.ReactNode
}) {
  return (
    <section className="section">
      <header>
        <h2>{name}</h2>
        <div className="links">
          {links.map(([text, path]) => (
            <a href={path} key={path}>
              {text}
              <ChevronRight aria-hidden="true" size={15} />
            </a>
          ))}
        </div>
      </header>
      {children}
    </section>
  )
}
function Focus({
  task,
  course,
  mine,
  dark,
  history,
}: {
  task?: Task
  course?: Course
  mine?: boolean
  dark: boolean
  history?: boolean
}) {
  const empty = !task && !course
  const Icon = task
    ? task.kind === "练习"
      ? ListChecks
      : ClipboardCheck
    : BookOpen
  return (
    <section className={"focus" + (empty ? " quiet" : "")}>
      <Landscape dark={dark} />
      <div className="focus-body">
        {!empty && (
          <div className="category">
            <span className="kind">
              <Icon size={17} aria-hidden="true" />
              {task
                ? task.status === "考试中" || task.status === "练习中"
                  ? task.status
                  : task.status === "未开始"
                    ? "待练习"
                    : task.status === "待开放"
                      ? "考试待开放"
                      : "考试开放中"
                : mine
                  ? "我的课程"
                  : "开放课程"}
            </span>
            {task && (
              <span
                className={
                  "due" +
                  (task.time.includes("今天") || task.status === "考试中"
                    ? " urgent"
                    : "")
                }
              >
                <Clock3 aria-hidden="true" size={15} />
                {task.time}
              </span>
            )}
          </div>
        )}
        <h2>
          {task?.title ||
            course?.title ||
            (history ? "暂无新的学习安排" : "暂无学习内容")}
        </h2>
        <div className="detail">
          {task ? (
            <>
              {task.progress !== undefined && (
                <span className="track" aria-hidden="true">
                  <span style={{ width: task.progress + "%" }} />
                </span>
              )}
              <span>{task.info}</span>
            </>
          ) : course ? (
            <span>
              {course.lessonCount} 节
              {!mine && course.summary ? " · " + course.summary : ""}
            </span>
          ) : (
            <span>
              {history
                ? "可在练习记录和考试记录中查看以往结果。"
                : "单位发布课程或为你安排练习、考试后，内容会显示在这里。"}
            </span>
          )}
        </div>
        {task ? (
          <Action main path={task.path} title={task.action} />
        ) : course ? (
          <Action
            main
            path={coursePath(course, mine)}
            title={mine ? "查看目录" : "查看课程"}
          />
        ) : null}
      </div>
    </section>
  )
}
function Schedule({ rows }: { rows: Task[] }) {
  const links = [...new Set(rows.slice(3).map((t) => t.kind))].map((k) => [
    "全部" + k,
    "/learn/" + (k === "考试" ? "exams" : "practice"),
  ])
  return (
    <Section name="近期安排" links={links}>
      <ul>
        {rows.slice(0, 3).map((t) => {
          const exam = t.kind === "考试",
            Icon = exam ? ClipboardCheck : FilePenLine
          return (
            <li key={t.key} className="task">
              <span className={exam ? "tile" : "tile exercise"}>
                <Icon size={21} aria-hidden="true" />
                {t.kind}
              </span>
              <div className="copy">
                <h3>{t.title}</h3>
                <div className="meta">
                  <span className={t.time.includes("今天") ? "urgent" : ""}>
                    {t.time}
                  </span>
                  <span className="sep" aria-hidden="true" />
                  <span>{t.info}</span>
                </div>
              </div>
              <Action path={t.path} title={t.action} />
            </li>
          )
        })}
      </ul>
    </Section>
  )
}
function Courses({
  list,
  mine = false,
  compact,
}: {
  list: Course[]
  mine?: boolean
  compact: boolean
}) {
  const target = "/learn/courses" + (mine ? "?tab=mine" : "")
  const links = [["查看全部", target]]
  return (
    <Section
      name={mine ? "我的课程" : "开放课程"}
      links={mine || list.length > 3 ? links : []}
    >
      <ul
        className={
          "courses " +
          (compact ? "stack" : list.length === 1 ? "wide" : "shelf")
        }
      >
        {list.slice(0, 3).map((c) => (
          <li key={c.id}>
            <a
              href={coursePath(c, mine)}
              className="course"
              target={mine ? undefined : "_blank"}
              rel="noopener noreferrer"
            >
              <CourseCover source={c.coverUrl} className="cover" />
              <div className="copy">
                <h3>{c.title}</h3>
                <div className="meta">
                  {c.lessonCount} 节
                  {!compact && !mine && c.summary ? " · " + c.summary : ""}
                </div>
              </div>
              <ChevronRight size={18} aria-hidden="true" />
            </a>
          </li>
        ))}
      </ul>
    </Section>
  )
}
function Records() {
  return (
    <nav className="records" aria-label="学习记录">
      <a href="/learn/user/practice-records">
        <History size={16} aria-hidden="true" />
        练习记录
      </a>
      <span aria-hidden="true" />
      <a href="/learn/user/exam-records">
        <ClipboardCheck size={16} aria-hidden="true" />
        考试记录
      </a>
    </nav>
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
  const { resolvedTheme } = useTheme()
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
  const [task, ...rest] =
    plan?.tasks.map((t) =>
      homeTask(
        t,
        profile?.id ?? profile?.username ?? "",
        new Date(plan.serverNow)
      )
    ) ?? []
  const list = courses?.items ?? []
  const solo = plan && !task && list.length === 1
  const showCourses = list.length > 0 && !solo
  return (
    <div className="learner-home">
      <div className="home learner-ui">
        <div className="heading">
          <h1>我的学习</h1>
          {plan?.records && <Records />}
        </div>
        {error ? (
          <PortalTaskError error={error} retry={reload} />
        ) : !plan ? (
          <PortalTaskLoading label="学习安排" />
        ) : (
          (task || solo || (courses && !list.length)) && (
            <Focus
              task={task}
              course={solo ? list[0] : undefined}
              mine={courses?.mine}
              dark={resolvedTheme === "dark"}
              history={plan.records}
            />
          )
        )}
        {(rest.length > 0 || showCourses) && (
          <div className={rest.length && showCourses ? "split" : undefined}>
            {rest.length > 0 && <Schedule rows={rest} />}
            {showCourses && (
              <Courses
                list={list}
                mine={courses?.mine}
                compact={rest.length > 0}
              />
            )}
          </div>
        )}
        {courseError ? (
          <PortalTaskError error={courseError} retry={reloadCourses} />
        ) : (
          !courses && <PortalTaskLoading label="课程" />
        )}
      </div>
    </div>
  )
}
