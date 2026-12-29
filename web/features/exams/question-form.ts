import {
  type QuestionContent,
  type BlankSettings,
  blankIds,
  fromText,
  contentText,
} from "@learnify/question-editor"
import { z } from "zod"
import { QuestionKind, QuestionPoints } from "@/src/generated/enums"
import type { EditableQuestion } from "@/api/questions"
const uid = () => crypto.randomUUID()

export type Row = {
  id: string
  optionId?: number
  content: QuestionContent
  correct: boolean
}
type ChoiceKind = Exclude<
  QuestionKind,
  QuestionKind.FillBlank | QuestionKind.Essay
>
export type ChoiceEditor = {
  allowShuffle?: boolean
  type: ChoiceKind
  rows: Row[]
  other?: Row[]
}
export type Editor =
  ChoiceEditor | { type: QuestionKind.FillBlank } | { type: QuestionKind.Essay }
export const letter = (i: number) => String.fromCharCode(65 + i)
export function makeRows(texts: string[], answer = "") {
  return texts.map((text, i) => ({
    id: uid(),
    content: fromText(text),
    correct: answer.includes(letter(i)),
  }))
}
export function questionEditor(q?: EditableQuestion): Editor {
  if (q?.kind === QuestionKind.FillBlank || q?.kind === QuestionKind.Essay)
    return { type: q.kind }
  return {
    allowShuffle: q?.allowShuffle,
    type: q?.kind || QuestionKind.SingleChoice,
    rows: q
      ? q.options.map((o) => ({
          id: uid(),
          optionId: o.id,
          content: o.content,
          correct: q.answerKey?.optionIds?.includes(o.id) ?? false,
        }))
      : makeRows(["", "", "", ""]),
  }
}
export function changeQuestionKind(
  editor: ChoiceEditor | null,
  type: ChoiceKind
): ChoiceEditor {
  if (!editor)
    return {
      type,
      rows: makeRows(
        type === QuestionKind.TrueFalse ? ["正确", "错误"] : ["", "", "", ""]
      ),
    }
  const separate =
    (type === QuestionKind.TrueFalse) !==
    (editor.type === QuestionKind.TrueFalse)
  let rows = separate
    ? (editor.other ??
      makeRows(
        type === QuestionKind.TrueFalse ? ["正确", "错误"] : ["", "", "", ""]
      ))
    : editor.rows
  if (
    type !== QuestionKind.MultipleChoice &&
    rows.filter((row) => row.correct).length > 1
  ) {
    rows = rows.map((row) => ({ ...row, correct: false }))
  }
  return { type, rows, other: separate ? editor.rows : editor.other }
}
export function editorError(value?: Editor) {
  if (!value) return "请填写选项"
  if (!("rows" in value)) return
  const blank = value.rows.findIndex((r) => !contentText(r.content).trim())
  if (blank !== -1) return "请填写选项 " + letter(blank) + " 的内容，或删除该项"
  const count = value.rows.filter((r) => r.correct).length
  if (
    count > 0 &&
    (value.type === QuestionKind.MultipleChoice ? count < 2 : count !== 1)
  )
    return value.type === QuestionKind.MultipleChoice
      ? "请至少选择两个正确答案"
      : "请选择一个正确答案"
}
export function encodeEditor(
  editor: Editor,
  blankSettings: BlankSettings,
  reference: QuestionContent
) {
  if (editor.type === QuestionKind.FillBlank)
    return { kind: editor.type, answerKey: { blanks: blankSettings } }
  if (!("rows" in editor))
    return { kind: editor.type, answerKey: { reference } }
  let nextId = Math.max(0, ...editor.rows.map((r) => r.optionId ?? 0)) + 1
  const options = editor.rows.map((r) =>
    r.optionId
      ? { id: r.optionId, content: r.content }
      : { clientId: nextId++, content: r.content }
  )
  return {
    kind: editor.type,
    allowShuffle: !!editor.allowShuffle,
    options,
    answerKey: {
      optionIds: options.flatMap((o, i) =>
        editor.rows[i].correct ? [o.id ?? o.clientId] : []
      ),
    },
  }
}

export const questionFormSchema = z
  .object({
    blankSettings: z.custom<BlankSettings>(),
    stem: z
      .custom<QuestionContent>()
      .refine((value) => !!contentText(value).trim(), "请输入题干"),
    editor: z.custom<Editor>().superRefine((editor, context) => {
      const message = editorError(editor)
      if (message) context.addIssue({ code: "custom", message })
    }),
    explanation: z.custom<QuestionContent>(),
    referenceAnswer: z.custom<QuestionContent>(),
    gradingNotes: z.custom<QuestionContent>(),
    ids: z.array(z.string()),
    score: z
      .number({ error: "请输入分值" })
      .int("请输入整数分值")
      .min(1, "分值至少为 1")
      .max(QuestionPoints.Max, `分值不能超过 ${QuestionPoints.Max}`),
  })
  .superRefine((form, ctx) => {
    if (form.editor.type !== QuestionKind.FillBlank) return
    const ids = blankIds(form.stem.doc)
    if (!ids.length)
      ctx.addIssue({
        code: "custom",
        path: ["stem"],
        message: "请在题干中插入至少一个空位",
      })
  })

export const studioQuestionSchema = questionFormSchema.superRefine(
  (form, ctx) => {
    const editor = form.editor
    if ("rows" in editor && !editor.rows.some((row) => row.correct))
      ctx.addIssue({
        code: "custom",
        path: ["editor"],
        message: "请选择正确答案",
      })
    if (
      editor.type === QuestionKind.FillBlank &&
      blankIds(form.stem.doc).some(
        (id) => !form.blankSettings[id]?.answer.trim()
      )
    )
      ctx.addIssue({
        code: "custom",
        path: ["stem"],
        message: "请填写每空的标准答案",
      })
    if (editor.type === QuestionKind.Essay) {
      if (!contentText(form.referenceAnswer).trim())
        ctx.addIssue({
          code: "custom",
          path: ["referenceAnswer"],
          message: "请填写参考答案",
        })
      if (!contentText(form.gradingNotes).trim())
        ctx.addIssue({
          code: "custom",
          path: ["gradingNotes"],
          message: "请填写评分要点",
        })
    }
  }
)
