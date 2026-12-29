import { hasObjectiveKey, type EditableQuestion } from "@/api/questions"
import { blankIds, contentText } from "@learnify/question-editor"
import {
  QuestionKind,
  PaperImportStatus,
  QuestionPoints,
} from "@/src/generated/enums"

export const importUrl = "/training/paper-imports"
export type ImportSummary = {
  progress: {
    events?: { at: string; kind: string; text: string }[]
    waitingForWorker?: boolean
    activity: string
    pagesRead: number
    totalPages?: number
    canIgnoreUnreadable: boolean
  }
  expired: boolean
  id: number
  title: string
  itemCount: number
  pendingCount: number
  totalPoints: number
  materials: { key: string; name: string; pasted: boolean }[]
  matchedCount: number
  status: PaperImportStatus
  error: string
  revision: number
  paperId: number
  expiresAt: string
  createdAt: string
}
export type SourceBlock = {
  id: number
  materialKey: string
  unreadable?: boolean
  location: string
  text: string
  page?: number
  version?: string
  region?: number[]
}
export type ImportItem = {
  defaultPoints?: boolean
  modified?: boolean
  key: string
  label: string
  sources: number[] | null
  explanationSources?: number[]
  gradingSources?: number[]
  answerSources: number[] | null
  question: EditableQuestion
  points: number
  excluded: boolean
  problem?: string
}
export type ImportDraft = {
  title: string
  items: ImportItem[]
}
export type ImportDetail = ImportSummary & {
  images?: Record<string, string>
  blocks: SourceBlock[]
  draft: ImportDraft
}
export function creditForResponse(q: EditableQuestion) {
  return (
    q.kind !== QuestionKind.Essay &&
    !hasObjectiveKey({
      ...q,
      blankIds:
        q.kind === QuestionKind.FillBlank ? blankIds(q.stem.doc) : undefined,
    })
  )
}

export function answers(q: EditableQuestion) {
  if (q.kind === QuestionKind.Essay)
    return q.answerKey?.reference ? contentText(q.answerKey.reference) : ""
  if (q.kind === QuestionKind.FillBlank)
    return blankIds(q.stem.doc)
      .map((id) => {
        const v = q.answerKey?.blanks?.[id]
        return v?.answer.trim()
          ? [v.answer, ...(v.alternatives ?? [])].join(" / ")
          : "未提供"
      })
      .join("；")
  return q.options
    .flatMap((o, i) =>
      q.answerKey?.optionIds?.includes(o.id)
        ? [String.fromCharCode(65 + i)]
        : []
    )
    .join("、")
}

export function issue(item: ImportItem) {
  if (item.excluded) return ""
  if (!item.points) return "缺少分值"
  if (
    !Number.isInteger(item.points) ||
    item.points < 1 ||
    item.points > QuestionPoints.Max
  )
    return `分值须为 1 至 ${QuestionPoints.Max} 的整数`
  return item.problem || ""
}
export function summarize(d: ImportDraft) {
  const kept = d.items.filter((it) => !it.excluded)
  const total = kept.reduce((a, it) => a + it.points, 0)
  const problems = kept.filter(issue)
  return { kept, total, problems }
}
