import { request } from "@/api/client"
import type { Question, LearnerAnswer } from "@/api/questions"

export type LearnerExam = {
  id: string
  title: string
  description: string
  phase: "scheduled" | "open" | "closed"
  startAt: string
  endAt: string
  durationSeconds: number
  totalScore: number
  passScore: number
  maxAttempts: number
}

export type ExamAttempt = {
  id: string
  attemptNo: number
  status: "in_progress" | "submitted"
  submitType: "manual" | "timeout" | null
  score: number | null
  pendingReview: boolean
  passed: boolean | null
}

export type ExamAnswer = {
  answer: LearnerAnswer | null
  revision: number
}

export type ExamPaper = {
  id: string
  attemptNo: number
  currentPaperItemId: number | null
  deadlineAt: string
  serverNow: string
  items: (Pick<Question, "kind" | "stem" | "options" | "blankIds"> &
    ExamAnswer & { id: number; points: number })[]
}

export type LearnerExamDetail = LearnerExam & {
  attempts: ExamAttempt[]
  nextAttempt: number
  active: ExamPaper | null
}

export const examPhases = {
  scheduled: "待开放",
  open: "开放中",
  closed: "已结束",
}

export function startExam(path: string, attemptNo: number) {
  return request<null>(`${path}/start`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ attemptNo }),
  })
}

export function saveExamCurrentQuestion(path: string, itemId: number) {
  return request<null>(`${path}/current-question`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ currentPaperItemId: itemId }),
    keepalive: true,
  })
}

export function saveExamAnswer(
  path: string,
  itemId: number,
  answer: ExamAnswer
) {
  return request<ExamAnswer | null>(`${path}/answers/${itemId}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(answer),
  })
}

export function submitExam(path: string) {
  return request<null>(`${path}/submit`, { method: "POST" })
}

export function formatExamMinutes(seconds: number) {
  return new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(
    seconds / 60
  )
}
