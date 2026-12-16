import { QuestionKind } from "@/src/generated/enums"
import type { Question } from "@/api/questions"

import type { LearnerAnswer } from "@/api/questions"

export type AnsweringMode = "practice" | "exam" | "study" | "review"

export type AnsweringItem = {
  id: number
  question: Pick<
    Question,
    "kind" | "stem" | "options" | "answerKey" | "explanation" | "blankIds"
  >
  answer?: Partial<LearnerAnswer> & {
    correct?: boolean
    revision?: number
  }
  points?: number
  canRetry?: boolean
}

export function answerProgress(item: AnsweringItem) {
  if (item.question.kind === QuestionKind.Essay)
    return item.answer?.text?.trim() ? "已答" : "未答"
  const ids = item.question.blankIds
  if (!ids?.length) return item.answer?.optionIds?.length ? "已答" : "未答"
  const count = ids.filter(
    (id) =>
      Object.hasOwn(item.answer?.blanks ?? {}, id) &&
      item.answer?.blanks?.[id]?.trim()
  ).length
  return count === ids.length ? "已答" : count ? "部分填写" : "未答"
}
