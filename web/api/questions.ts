import {
  type BlankSettings,
  type BlankResponses,
  type QuestionContent,
} from "@learnify/question-editor"
import { QuestionKind } from "@/src/generated/enums"
export type Option<T = string> = { id: number; content: T }
export type AnswerKey<T = string> = {
  optionIds?: number[]
  blanks?: BlankSettings
  reference?: T
}

export type LearnerAnswer =
  | { optionIds: number[]; blanks?: never; text?: never }
  | { blanks: BlankResponses; optionIds?: never; text?: never }
  | { text: string; optionIds?: never; blanks?: never }

export type Question<T = string> = {
  allowShuffle?: boolean
  blankIds?: string[]
  answerKey?: AnswerKey<T>
  id: string
  updatedAt: string
  kind: QuestionKind
  stem: T
  gradingNotes?: T
  explanation?: T
  options: Option<T>[]
  knowledgePointIds: number[]
}

export type EditableQuestion = Question<QuestionContent> & {
  images?: Record<string, string>
}

export function hasObjectiveKey<T>(
  question: Pick<Question<T>, "kind" | "answerKey" | "blankIds">
) {
  if (question.kind === QuestionKind.Essay) return false
  if (question.kind === QuestionKind.FillBlank) {
    const ids = question.blankIds ?? []
    return (
      ids.length > 0 &&
      ids.every((id) => !!question.answerKey?.blanks?.[id]?.answer.trim())
    )
  }
  return !!question.answerKey?.optionIds?.length
}
