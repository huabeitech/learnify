import { formatExamMinutes } from "../exams/api"
import {
  practicePreferenceKey,
  readPracticePreferences,
} from "../practice/preferences"

export type Course = {
  id: number
  title: string
  summary?: string
  lessonCount: number
  coverUrl?: string
}
export type CourseGroup = { items: Course[]; mine: boolean }
type Entry = {
  kind: "practice" | "exam"
  id: string
  title: string
  at: string | null
  scheduled?: boolean
  attemptId?: string
  attemptNo?: number
  duration?: number
  started?: boolean
  allowStudy?: boolean
  count: number
  answered: number
}
export type Plan = {
  tasks: Entry[]
  records: boolean
  serverNow: string
  refreshAt?: string
}
export function coursePath(c: Course, mine = false) {
  return mine
    ? "/learn/courses/learning/" + c.id + "?tab=directory"
    : "/learn/courses/library/" + c.id
}

function dateLabel(item: Entry, now: Date) {
  if (!item.at) return "长期有效"
  const at = new Date(item.at)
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
  return (
    (item.attemptId ? "本次答卷 " : "") +
    day +
    " " +
    time +
    (item.scheduled ? " 开放" : " 截止")
  )
}
export function homeTask(item: Entry, account: string, now: Date) {
  const base = {
    title: item.title,
    key: item.kind + item.id,
    time: dateLabel(item, now),
  }
  if (item.kind === "practice") {
    const study =
      item.allowStudy &&
      readPracticePreferences(practicePreferenceKey(account, Number(item.id)))
        .mode === "study"
    return {
      ...base,
      kind: "练习",
      status: item.started ? "练习中" : "未开始",
      info: item.started
        ? "已答 " + item.answered + " / " + item.count + " 题"
        : "共 " + item.count + " 题",
      progress:
        item.started && item.count
          ? (100 * item.answered) / item.count
          : undefined,
      action: study ? "继续背题" : item.started ? "继续练习" : "开始练习",
      path: "/learn/practice/" + item.id,
    }
  }
  return {
    ...base,
    kind: "考试",
    progress: undefined,
    status: item.attemptId ? "考试中" : item.scheduled ? "待开放" : "开放中",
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
