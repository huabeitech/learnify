import type { AnswerKey, LearnerAnswer } from "@/api/questions"
import { request } from "@/api/client"
import type { Audience } from "@/api/practices"
import type { Material } from "@/features/exams/api"
import type { PageResult } from "@/hooks/use-dashboard-paged-list"
import type {
  ExamAttemptStatus,
  ExamRuleType,
  ExamSubmitType,
  QuestionKind,
} from "@/src/generated/enums"

export const examPath = "/training/exams"
export const phaseLabels = {
  draft: "草稿",
  scheduled: "待开放",
  open: "开放中",
  closed: "已截止",
}
export type ExamPhase = keyof typeof phaseLabels
export type ExamAudience = Audience & { includeDescendants: boolean }
export type ExamGroup = {
  id: number
  questionKind?: QuestionKind
  knowledgePointId?: number
  knowledgePointName?: string
  includeDescendants: boolean
  questionCount: number
  pointsPerQuestion: number
}
export type ExamRuleConfig = {
  paperId?: number
  paperVersionId?: number
  paperVersionNo?: number
  paperTitle?: string
  groups?: ExamGroup[]
}
export type ExamRule = {
  aiGrading?: boolean
  ruleType: ExamRuleType | null
  config: ExamRuleConfig
}
export type ExamCounts = {
  participants: number
  started: number
  submitted: number
}
export type ExamSummary = {
  id: string
  title: string
  startAt: string | null
  endAt: string | null
  publishedAt: string | null
  updatedAt: string
  phase: ExamPhase
  enabled: boolean
  ruleType: ExamRuleType | null
  counts: ExamCounts | null
}
export type ExamDetail = ExamSummary & {
  integrity: import("../integrity").ExamIntegrity | null
  description: string
  durationSeconds: number | null
  maxAttempts: number
  passScore: number | null
  totalScore: number | null
  audience: ExamAudience
  rule: ExamRule
}
export type ExamRuleCheck = {
  essayCount: number
  unscoredCount: number
  shuffleEligible: number
  unkeyedObjectiveCount: number
  unkeyedObjectivePoints?: number
  questionCount: number
  totalScore: number
  matched: number
  groups: { id: number; candidates: number; matched: number }[]
  config: ExamRuleConfig
}
export type ExamPaperOption = Material & { versionNo: number }
export type ExamAttempt = {
  id: string
  attemptNo: number
  status: ExamAttemptStatus
  startedAt: string
  deadlineAt: string
  submittedAt: string | null
  submitType: ExamSubmitType | null
  score: number | null
  passed: boolean | null
  pendingReview: boolean
  gradingState?: "running" | "manual" | "done"
}
export type ExamMember = {
  userId: string
  name: string
  departmentName: string | null
  status: "not_started" | "in_progress" | "submitted"
  highestScore: number | null
  passed: boolean | null
  attempts: ExamAttempt[]
}
export type ExamRoster = PageResult<ExamMember> &
  ExamCounts & {
    grading?: { done: number; running: number; manual: number }
    title: string
    phase: ExamPhase
    totalScore: number | null
  }
export type ExamAttemptDetail = ExamAttempt & {
  reviewRevision: number
  name: string
  title: string
  totalScore: number
  rule: ExamRule
  items: {
    id: number
    position: number
    points: number
    awardedPoints: number | null
    answer: LearnerAnswer | null
    reviewComment?: string
    gradingStage?: string
    gradeSource?: "ai_key" | "ai" | "rule" | "human"
    correct?: boolean
    reviewReason?: string

    questionId: string
    ruleGroupId: number | null
    paperItemPosition: number | null
    content: {
      standard?: { text: string; at: string }
      rubric?: string
      kind: QuestionKind
      stem: string
      explanation: string
      answerKey?: AnswerKey
      gradingNotes?: string
      options: { id: number; content: string }[]

      blankIds?: string[]
    }
  }[]
}

export function examWrite<T>(
  path: string,
  data: unknown,
  method: "POST" | "PUT" | "PATCH" = "POST"
) {
  return request<T>(examPath + path, {
    method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  })
}

export function examGroupScore(groups: ExamGroup[]) {
  return groups.reduce(
    (sum, group) => sum + group.questionCount * group.pointsPerQuestion,
    0
  )
}

export function examDate(value: string | null) {
  return value
    ? new Date(value).toLocaleString("sv-SE", {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        hourCycle: "h23",
      })
    : "—"
}
