import {
  ScormPackageStatus,
  ScormCompletion,
  ScormSuccess,
} from "@/src/generated/enums"
import { request } from "@/api/client"
import type { LessonKind } from "@/src/generated/enums"

export const packages = "/training/course-scorm-packages"
export const coursesURL = "/training/courses"
export const courseCategoriesURL = "/training/course-categories"
export const courseDraftURL = (id: number) => `${coursesURL}/${id}/draft`

export function setCourseListed(courseId: number, listed: boolean) {
  return request<void>(`${coursesURL}/${courseId}/listed`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ listed }),
  })
}

export type CourseStats = {
  viewCount: number
  learnerCount: number
}

export function formatCourseStats(course: CourseStats) {
  return `${course.viewCount} 次查看 · ${course.learnerCount} 人报名`
}

export const courseStatusLabels = {
  draft: "草稿",
  listed: "已上架",
  unlisted: "已下架",
} as const
type CourseStatus = keyof typeof courseStatusLabels

export type Course = CourseStats & {
  standalone?: boolean
  status: CourseStatus
  hasChanges: boolean
  id: number
  categoryId: number | null
  title: string
  coverUrl: string
  summary: string
  lessonCount: number
  updatedBy: string
  updatedAt: string
}

export type CourseCategory = {
  id: number
  name: string
  sortOrder: number
  count: number
}

export type CourseCategoryOverview = {
  categories: CourseCategory[]
  total: number
  uncategorized: number
}

export type ReadingPosition = {
  attachmentId: number
  page: number
  offset: number
}
export type Study = {
  startedAt?: string
  completedAt?: string
  studySeconds?: number
}
export type FinalExam = {
  id: string
  state:
    | "locked"
    | "pending"
    | "in_progress"
    | "grading"
    | "passed"
    | "failed"
    | "exhausted"
  passScore: number
  totalScore: number
  attempts: number
  maxAttempts: number
  durationSeconds: number
  activeId?: string
  score?: number
}
export type Progress = Study & {
  standalone?: boolean
  finalExam?: FinalExam
  progress?: number
  completedChapterCount?: number
  chapterCount?: number
}
export type Rules = {
  standalone?: boolean
  finalExamConfig?: import("./course-authoring").CourseFields["finalExamConfig"]
  sequential: boolean
  completionMode: "manual" | "duration"
  defaultRequiredSeconds: number
}
export type ScormPackage = {
  coursewareId?: number
  coursewareRevision?: number
  id: number
  title: string
  version: string
  name: string
  size: number
  items: { id: string; title: string }[] | null
  status: ScormPackageStatus
  error?: string
}
export type Lesson = Study & {
  scorm?: ScormPackage
  scormRule?: "completed" | "passed"
  scormResults?: {
    title: string
    previous: boolean
    completion: ScormCompletion
    success: ScormSuccess
    score: number | null
    max: number | null
    completedAt?: string
  }[]
  requiredSeconds?: number | null
  locked?: boolean
  convertStatus?: "processing" | "ready" | "failed"
  convertError?: string
  position?: ReadingPosition
  id: number
  title: string
  kind: LessonKind
  content: string | null
  attachmentId: number | null
  attachmentName: string
}

export type CourseDetail = Partial<Rules> &
  Progress & {
    title: string
    coverUrl: string
    summary: string
    introduction: string
    lessonCount: number
    lessons: Lesson[]
  }

export type SavedCourseDraft = CourseDetail & {
  finalPaperTitle?: string
  publishIssue: string
  status: CourseStatus
  hasChanges: boolean
  updatedAt: string
  courseId: number
  categoryId: number | null
}
