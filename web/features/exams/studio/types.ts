import type { EditableQuestion } from "@/api/questions"
import { QuestionKind, QuestionKindLabels } from "@/src/generated/enums"
export const base = "/training/question-generations"
export const kinds = Object.values(QuestionKind)
export const labels = QuestionKindLabels
export type Item = {
  key: string
  kind: QuestionKind
  stem: string
  options?: string[]
  correct?: number[]
  blanks?: { answer: string; alternatives?: string[] }[]
  reference?: string
  grading?: string
  explanation: string
  points: number
  topic?: string
  page?: number
  source?: number
  quote?: string
  issue?: string
  manual?: boolean
  excluded?: boolean
}
export type Turn = {
  prompt: string
  reply: string
  revision: number | null
  focus: string
  files: string
}
export type RecordSummary = {
  id: number
  title: string
  revision: number
  updatedAt: string
  status: "generating" | "review" | "failed" | "published"
}
export type Targets = {
  description: string
  counts: Record<string, number>
  total?: number
}
export type Studio = RecordSummary & {
  editable: EditableQuestion[]
  preview?: {
    stem: string
    options?: { content: string }[]
    explanation: string
    gradingNotes?: string
    answerKey?: { reference?: string }
  }[]
  items: Item[]
  sources?: string[]
  turns: Turn[]
  paperId?: number
  expiresAt: string
}
export function points(items: Item[]) {
  return items.reduce((n, q) => (q.excluded ? n : n + q.points), 0)
}
export function letter(i: number) {
  return String.fromCharCode(65 + i)
}
