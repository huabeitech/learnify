import { z } from "zod"
import { requiredText } from "@/lib/account-validation"
import { LessonKind, ScormPackageStatus } from "@/src/generated/enums"
import type { Lesson, Rules } from "./api"
import type { CourseDocument } from "./course-document"

export type EditableLesson = {
  requiredSeconds?: number
  key: string
  lessonId?: number
  scorm?: Lesson["scorm"]
  scormRule?: Lesson["scormRule"]
  title: string
  kind: LessonKind
  content: string
  attachmentId?: number
  attachmentName?: string
  convertStatus?: CourseDocument["status"]
  convertHint?: string
  convertError?: string
}

export const courseSteps = [
  { id: "profile", label: "课程资料" },
  { id: "chapters", label: "课程章节" },
  { id: "preview", label: "预览" },
] as const

export type CourseStep = (typeof courseSteps)[number]["id"]
// Keystrokes replace only the active lesson. Avoid reparsing every other chapter's HTML.
const publishable = new WeakMap<EditableLesson, boolean>()
function hasBody(node: EditableLesson) {
  let result = publishable.get(node)
  if (result === undefined) {
    result = hasContent(node, true)
    publishable.set(node, result)
  }
  return result
}

export function hasContent(node: EditableLesson, forPublication = false) {
  if (!node.content) return false
  const template = document.createElement("template")
  template.innerHTML = node.content
  return Boolean(
    template.content.textContent?.trim() ||
    template.content.querySelector(
      forPublication
        ? 'img[src^="data:image/"]'
        : "img[src], video, audio, iframe, svg, hr"
    )
  )
}

export function editable(
  lessons: Lesson[],
  previous?: EditableLesson[]
): EditableLesson[] {
  return lessons.map((lesson, index) => ({
    key: previous?.[index]?.key ?? `saved-${lesson.id}`,
    lessonId: lesson.id,
    scorm: lesson.scorm,
    scormRule: lesson.scormRule,
    requiredSeconds: lesson.requiredSeconds ?? undefined,
    title: lesson.title,
    kind: lesson.kind,
    content: lesson.content ?? "",
    attachmentId: lesson.attachmentId ?? undefined,
    attachmentName: lesson.attachmentName,
    convertStatus: lesson.convertStatus,
    convertHint:
      previous?.[index]?.attachmentId === lesson.attachmentId
        ? previous?.[index]?.convertHint
        : undefined,
    convertError: lesson.convertError,
  }))
}

export type EditorIssue = {
  key?: string
  conversion?: CourseDocument["status"]
  field:
    | "course-title"
    | "course-summary"
    | "final-paper"
    | "passScore"
    | "durationSeconds"
    | "course-lesson-title"
    | "course-lesson-content"
    | "course-pdf-picker"
    | "course-add-lesson"
  message: string
}

export function chapterPublishIssues(
  nodes: EditableLesson[],
  standalone = false
): EditorIssue[] {
  if (!nodes.length)
    return [{ field: "course-add-lesson", message: "发布前至少添加一个章节" }]
  const issues: EditorIssue[] = []
  nodes.forEach((node, index) => {
    const chapter = standalone ? "" : `第 ${index + 1} 章`
    if (!node.title.trim()) {
      issues.push({
        key: node.key,
        field: "course-lesson-title",
        message: `${chapter}缺少标题`,
      })
    }
    if (node.kind === LessonKind.Scorm) {
      if (node.scorm?.status !== ScormPackageStatus.Ready)
        issues.push({
          key: node.key,
          field: "course-pdf-picker",
          message:
            chapter +
            (!node.scorm
              ? "缺少 SCORM 课件"
              : node.scorm.status === ScormPackageStatus.Failed
                ? "课件处理失败"
                : "课件正在处理中"),
        })
    } else if (node.kind === LessonKind.PDF) {
      if (
        node.convertStatus === "processing" ||
        node.convertStatus === "failed"
      ) {
        issues.push({
          key: node.key,
          field: "course-pdf-picker",
          conversion: node.convertStatus,
          message:
            chapter +
            (node.convertStatus === "failed"
              ? "文档转换失败，请重新处理或更换文件"
              : "正在生成文档预览，请稍后发布"),
        })
      } else if (!(node.attachmentId && node.attachmentName)) {
        issues.push({
          key: node.key,
          field: "course-pdf-picker",
          message: `${chapter}缺少文档附件`,
        })
      }
    } else if (!hasBody(node)) {
      issues.push({
        key: node.key,
        field: "course-lesson-content",
        message: `${chapter}缺少正文`,
      })
    }
  })
  return issues
}

export function draftBody(
  title: string,
  summary: string,
  introduction: string,
  cover: File | string,
  baseUpdatedAt: string | undefined,
  nodes: EditableLesson[],
  rules: Rules,
  categoryId: number | undefined
) {
  const lessons = nodes.map((node) => {
    return {
      id: node.lessonId,
      scormPackageId: node.scorm?.id,
      scormRule: node.scormRule,
      requiredSeconds: node.requiredSeconds,
      title: node.title,
      kind: node.kind,
      content: node.content,
      attachmentId: node.attachmentId,
    }
  })
  const draft = {
    ...rules,
    title,
    summary,
    categoryId,
    introduction,
    removeCover: cover === "",
    baseUpdatedAt,
    lessons,
  }
  if (cover instanceof File) {
    const form = new FormData()
    form.append("cover", cover)
    form.append("draft", JSON.stringify(draft))
    return form
  }
  return draft
}

const summarySchema = requiredText("请输入课程摘要").refine(
  (value) => Array.from(value).length <= 200,
  "课程摘要最多 200 字"
)
export const courseSchema = z.object({
  finalExamConfig: z
    .object({
      paperId: z.number(),
      paperVersionId: z.number(),
      durationSeconds: z.number(),
      passScore: z.number(),
      maxAttempts: z.number(),
      aiGrading: z.boolean(),
      shuffleQuestions: z.boolean(),
      shuffleOptions: z.boolean(),
    })
    .nullable()
    .optional(),
  title: requiredText("请输入课程名称"),
  summary: summarySchema,
  sequential: z.boolean(),
  completionMode: z.enum(["manual", "duration"]),
  defaultRequiredSeconds: z.number().int().positive("请输入有效的学习时长"),
  categoryId: z.string().regex(/^\d+$/),
  introduction: z.string(),
})

export type CourseFields = z.infer<typeof courseSchema>

export function hasLessonChanges(
  lessons: EditableLesson[],
  saved: Lesson[] = []
) {
  return (
    lessons.length !== saved.length ||
    lessons.some((item, index) => {
      const original = saved[index]
      return (
        item.lessonId !== original.id ||
        item.requiredSeconds !== (original.requiredSeconds ?? undefined) ||
        item.title !== original.title ||
        item.kind !== original.kind ||
        item.scorm?.id !== original.scorm?.id ||
        item.scormRule !== original.scormRule ||
        item.content !== (original.content ?? "") ||
        item.attachmentId !== (original.attachmentId ?? undefined)
      )
    })
  )
}
