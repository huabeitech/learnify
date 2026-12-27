import type { Question, LearnerAnswer } from "@/api/questions"

export type Audience = { users: string[]; departments: number[]; all: boolean }
export type Practice = {
  id: number
  title: string
  description: string
  allowStudy: boolean
  deadlineAt: string | null
  publishedAt: string | null
  updatedAt: string
  count: number
  answered: number
  correct: number
  started: boolean
  completed: boolean
  canAnswer: boolean
}
type Answer = {
  answer: LearnerAnswer
  attemptNo: number
  correct?: boolean
}
export type PracticeQuestion = Question & {
  itemId: number
  favorite?: boolean
  first?: Answer
  latest?: Answer
}
export type Detail = Practice & {
  round: number
  audience?: Audience
  items: PracticeQuestion[]
}
export function deadline(value: string | null) {
  return value
    ? new Date(value).toLocaleString("zh-CN", { hour12: false })
    : "长期有效"
}

export type PracticeRecord = Pick<
  Practice,
  "id" | "title" | "count" | "answered" | "correct" | "completed" | "canAnswer"
> & {
  graded: number
  round: number
  startedAt: string
  lastAnsweredAt: string | null
  expired: boolean
}
