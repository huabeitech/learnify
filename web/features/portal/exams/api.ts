import { windowHeaders } from "./window-api"
import { request } from "@/api/client"
import type { Question, LearnerAnswer } from "@/api/questions"

export type LearnerExam = {
  courseId?: number
  id: string
  title: string
  description: string
  phase: "scheduled" | "open" | "closed"
  startAt: string
  endAt: string
  durationSeconds: number
  totalScore: number
  passScore: number | null
  maxAttempts: number
}

export type ExamAttempt = {
  id: string
  attemptNo: number
  status: "in_progress" | "submitted"
  submitType: "manual" | "timeout" | "forced" | null
  integrityStatus?: import("@/features/exams/integrity").IntegrityStatus
  leaveCount?: number
  graded?: number
  gradingTotal?: number
  savedCount?: number
  score: number | null
  pendingReview: boolean
  gradingState?: string
  passed: boolean | null
}

export type ExamAnswer = {
  answer: LearnerAnswer | null
  revision: number
}

export type ExamPaper = {
  watermark?: string
  id: string
  attemptNo: number
  currentPaperItemId: number | null
  deadlineAt: string
  serverNow: string
  items: (Pick<Question, "kind" | "stem" | "options" | "blankIds"> &
    ExamAnswer & { id: number; points: number })[]
}

export type LearnerExamDetail = LearnerExam & {
  integrity: import("@/features/exams/integrity").ExamIntegrity | null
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

export function saveExamCurrentQuestion(
  path: string,
  itemId: number,
  key: string
) {
  return request<null>(`${path}/current-question`, {
    method: "PUT",
    headers: windowHeaders(key),
    body: JSON.stringify({ currentPaperItemId: itemId }),
    keepalive: true,
  })
}

export function saveExamAnswer(
  path: string,
  itemId: number,
  answer: ExamAnswer,
  key: string
) {
  return request<ExamAnswer | null>(`${path}/answers/${itemId}`, {
    method: "PUT",
    headers: windowHeaders(key),
    body: JSON.stringify(answer),
  })
}

export function submitExam(path: string, key: string) {
  return request<null>(`${path}/submit`, {
    method: "POST",
    headers: windowHeaders(key),
  })
}

export function formatExamMinutes(seconds: number) {
  return new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(
    seconds / 60
  )
}
