import { finalStates } from "@/features/courses/LearningProgress"
import { formatExamMinutes } from "../exams/api"
import {
  practicePreferenceKey,
  readPracticePreferences,
} from "../practice/preferences"

export type Course = {
  library?: boolean
  required?: boolean
  courseId?: number
  id: number
  title: string
  standalone?: boolean
  lessonCount: number
  completedChapterCount: number
  coverUrl?: string
}
export type CourseGroup = { items: Course[]; mine: boolean }
type Entry = {
  kind: "practice" | "exam" | "course"
  id: string
  title: string
  at: string | null
  scheduled?: boolean
  attemptId?: string
  attemptNo?: number
  duration?: number
  started?: boolean
  examState?: keyof typeof finalStates
  allowStudy?: boolean
  count: number
  answered: number
}
export type Plan = {
  pendingCourses: number
  pendingPractices: number
  openExams: number
  tasks: Entry[]
  records: boolean
  serverNow: string
  refreshAt?: string
}
export function coursePath(c: Course, mine = false) {
  return mine && !c.library
    ? "/learn/courses/learning/" + c.id + "?tab=directory"
    : "/learn/courses/library/" + c.id
}

function dateLabel(item: Entry, now: Date) {
  if (!item.at) return { time: "长期有效", urgent: false }
  const at = new Date(item.at)
  if (item.kind === "course" && at < now)
    return { time: "已逾期", urgent: true }
  const tomorrow = new Date(now)
  tomorrow.setDate(now.getDate() + 1)
  const day =
    at.toDateString() === now.toDateString()
      ? "今天"
      : at.toDateString() === tomorrow.toDateString()
        ? "明天"
        : at.toLocaleDateString("zh-CN", {
            year:
              at.getFullYear() === now.getFullYear() ? undefined : "numeric",
            month: "long",
            day: "numeric",
          })
  const time = at.toLocaleTimeString("zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  })
  return {
    urgent: !item.scheduled && (day === "今天" || !!item.attemptId),
    time:
      (item.attemptId ? "本次答卷 " : "") +
      day +
      " " +
      time +
      (item.scheduled ? " 开放" : " 截止"),
  }
}
function courseInfo(item: Entry) {
  const state = item.examState
  if (!state || state === "locked") return item.started ? "学习中" : "未开始"
  if (state === "exhausted") return finalStates[state] + " · 可复习课程"
  if (state === "failed") return finalStates[state] + " · 可重新考核"
  return finalStates[state]
}

function homeTask(item: Entry, account: string, now: Date) {
  const base = {
    title: item.title,
    key: item.kind + item.id,
    scheduled: item.scheduled,
    ...dateLabel(item, now),
  }
  if (item.kind === "course") {
    const state = item.examState
    const blocked = state === "grading" || state === "exhausted"
    return {
      ...base,
      kind: "必修课程",
      active: !!item.started && !blocked,
      status: "必修课程",
      info: courseInfo(item),
      action: blocked ? "查看考核" : "查看课程",
      path: "/learn/courses/library/" + item.id + "?tab=directory",
    }
  }
  if (item.kind === "practice") {
    const study =
      item.allowStudy &&
      readPracticePreferences(practicePreferenceKey(account, Number(item.id)))
        .mode === "study"
    return {
      ...base,
      kind: "练习",
      active: !!item.started,
      status: item.started ? "练习中" : "待练习",
      info: item.started
        ? "已答 " + item.answered + " / " + item.count + " 题"
        : "共 " + item.count + " 题",
      action: study ? "继续背题" : item.started ? "继续练习" : "开始练习",
      path: "/learn/practice/" + item.id,
    }
  }
  return {
    ...base,
    kind: "考试",
    active: !!item.attemptId,
    status: item.attemptId
      ? "考试中"
      : item.scheduled
        ? "考试待开放"
        : "考试开放中",
    info: item.attemptId
      ? "第 " + item.attemptNo + " 次考试"
      : item.duration
        ? "单次 " + formatExamMinutes(item.duration) + " 分钟"
        : "不限时",
    action: item.attemptId ? "继续考试" : "查看考试",
    path:
      "/learn/exams/" +
      item.id +
      (item.attemptId ? "/attempt?attemptId=" + item.attemptId : ""),
  }
}
export type Task = ReturnType<typeof homeTask>

export function homeTasks(plan: Plan, account: string) {
  const now = new Date(plan.serverNow)
  return plan.tasks.map((item) => homeTask(item, account, now))
}

export function scheduleSummary(plan: Plan) {
  const today = new Date(plan.serverNow).toDateString()
  const due = plan.tasks.some(
    (t) =>
      !t.scheduled &&
      t.at &&
      Date.parse(t.at) > Date.parse(plan.serverNow) &&
      new Date(t.at).toDateString() === today &&
      t.examState !== "grading" &&
      t.examState !== "exhausted"
  )
  if (due) return "有学习任务将在今天截止"
  const items = [
    plan.pendingCourses && `${plan.pendingCourses} 门必修课程`,
    plan.openExams && `${plan.openExams} 场考试`,
    plan.pendingPractices && `${plan.pendingPractices} 项练习`,
  ].filter(Boolean)
  if (items.length)
    return {
      detail: `还有 ${items.join("、")} 待完成`,
      total: plan.pendingCourses + plan.openExams + plan.pendingPractices,
    }
  if (plan.tasks.every((t) => t.scheduled)) return "有考试即将开放"
  return null
}
