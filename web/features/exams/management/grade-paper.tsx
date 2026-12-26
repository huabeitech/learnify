import { useEffect, useState, type ReactNode } from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm, useWatch } from "react-hook-form"
import { PaperProgress, useGradingRefresh } from "@/components/grading-progress"
import { z } from "zod"
import { ApiError, errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { toast } from "@/components/ui/toast"
import { useUnsavedChanges } from "../shared"
import { examWrite, type ExamAttemptDetail } from "./api"
import { ReviewPaper } from "./review-paper"

function parseScore(value: string | undefined, max: number) {
  if (!value || !/^\d+$/.test(value)) return null
  const score = Number(value)
  return score <= max ? score : null
}

const reviewSchema = z
  .object({
    complete: z.boolean(),
    marks: z.record(
      z.string(),
      z.object({
        score: z.string(),
        max: z.number(),
        comment: z.string(),
      })
    ),
  })
  .superRefine(({ complete, marks }, ctx) => {
    for (const [id, { score, max }] of Object.entries(marks)) {
      if (score === "" && !complete) continue
      if (max === 0) {
        if (!["yes", "no"].includes(score))
          ctx.addIssue({
            code: "custom",
            path: ["marks", id, "score"],
            message: "请选择对错",
          })
        if (!marks[id].comment.trim())
          ctx.addIssue({
            code: "custom",
            path: ["marks", id, "comment"],
            message: "请填写评语",
          })
        continue
      }
      if (parseScore(score, max) === null) {
        ctx.addIssue({
          code: "custom",
          path: ["marks", id, "score"],
          message: score ? `请输入 0 至 ${max} 的整数` : "请填写本题得分",
        })
      }
    }
  })

type ReviewValues = z.infer<typeof reviewSchema>
export type ReviewGuard = "dirty" | "busy" | null

export function GradePaper({
  examId,
  detail,
  summary,
  reloading,
  reload,
  onSaved,
  setGuard,
}: {
  examId: string
  detail: ExamAttemptDetail
  summary: ReactNode
  reloading: boolean
  reload: () => void
  onSaved: () => void
  setGuard: (value: ReviewGuard) => void
}) {
  const [error, setError] = useState("")
  const [conflict, setConflict] = useState(false)
  const editable = detail.items.filter((item) =>
    detail.rule.aiGrading
      ? !item.gradeSource || item.gradeSource === "human"
      : item.content.kind === "essay" && item.answer?.text?.trim()
  )
  const form = useForm<ReviewValues>({
    resolver: zodResolver(reviewSchema),
    defaultValues: {
      complete: false,
      marks: Object.fromEntries(
        editable.map((item) => [
          `q${item.id}`,
          {
            score: item.points
              ? (item.awardedPoints?.toString() ?? "")
              : item.correct == null
                ? ""
                : item.correct
                  ? "yes"
                  : "no",
            max: item.points,
            comment: item.reviewComment ?? "",
          },
        ])
      ),
    },
  })
  const marks = useWatch({ control: form.control, name: "marks" })
  const { isSubmitting, isDirty, errors } = form.formState
  useGradingRefresh(
    detail.gradingState === "running" &&
      !isDirty &&
      !isSubmitting &&
      !reloading &&
      !conflict,
    reload
  )
  useUnsavedChanges(isDirty || isSubmitting)
  useEffect(() => {
    setGuard(isSubmitting ? "busy" : isDirty ? "dirty" : null)
    return () => setGuard(null)
  }, [isDirty, isSubmitting, setGuard])
  const disabled = isSubmitting || reloading || conflict

  async function save(values: ReviewValues) {
    setError("")
    try {
      await examWrite(
        `/${examId}/attempts/${detail.id}/review`,
        {
          revision: detail.reviewRevision,
          complete: values.complete,
          items: editable.map(({ id }) => {
            const mark = values.marks[`q${id}`]
            return {
              id,
              awardedPoints:
                !mark.max || mark.score === "" ? null : Number(mark.score),
              correct:
                !mark.max && mark.score ? mark.score === "yes" : undefined,
              reviewComment: mark.comment,
            }
          }),
        },
        "PUT"
      )
      form.reset({ ...values, complete: false })
      toast.add({
        title: values.complete ? "已完成阅卷" : "评分已暂存",
        type: "success",
      })
      onSaved()
    } catch (e) {
      setError(errorMessage(e, "评分保存失败，请重试"))
      setConflict(e instanceof ApiError && e.status === 409)
    }
  }
  function submit(complete: boolean) {
    if (disabled) return
    form.setValue("complete", complete)
    void form.handleSubmit(save)()
  }

  return (
    <ReviewPaper
      detail={detail}
      summary={
        <>
          {summary}
          {detail.gradingState === "running" && (
            <PaperProgress items={detail.items} />
          )}
        </>
      }
      standardAction={{ examId, onSaved, disabled: disabled || isDirty }}
      grading={{
        score: (item) =>
          marks[`q${item.id}`]
            ? parseScore(marks[`q${item.id}`]?.score, item.points)
            : item.awardedPoints,
        fields: (item) => {
          if (!Object.hasOwn(marks, `q${item.id}`)) return null
          const input = `grade-${item.id}`
          const error = errors.marks?.[`q${item.id}`]?.score
          return (
            <FieldGroup className="gap-3 border-t pt-3">
              <Field data-invalid={!!error} className="gap-1">
                {item.points === 0 ? (
                  <>
                    <FieldLabel htmlFor={input}>判定</FieldLabel>
                    <select
                      className="h-8 w-28 rounded-md border bg-background px-2"
                      id={input}
                      disabled={disabled}
                      {...form.register(`marks.q${item.id}.score`)}
                    >
                      <option value="">请选择</option>
                      <option value="yes">正确</option>
                      <option value="no">错误</option>
                    </select>
                  </>
                ) : (
                  <>
                    <FieldLabel htmlFor={input}>本题得分</FieldLabel>
                    <div className="flex items-center gap-2">
                      <Input
                        id={input}
                        className="w-24"
                        inputMode="numeric"
                        autoComplete="off"
                        disabled={disabled}
                        aria-invalid={!!error}
                        aria-describedby={error ? input + "-error" : undefined}
                        {...form.register(`marks.q${item.id}.score`)}
                      />
                      <span className="text-muted-foreground">
                        / {item.points} 分
                      </span>
                    </div>
                  </>
                )}
                <FieldError id={input + "-error"} errors={[error]} />
              </Field>
              <Field className="gap-1">
                <FieldLabel htmlFor={input + "-comment"}>
                  {item.points ? "评语（选填）" : "评语（必填）"}
                </FieldLabel>
                <Textarea
                  id={input + "-comment"}
                  disabled={disabled}
                  {...form.register(`marks.q${item.id}.comment`)}
                />
                <FieldError>
                  {errors.marks?.[`q${item.id}`]?.comment?.message}
                </FieldError>
              </Field>
            </FieldGroup>
          )
        },
        actions: (
          <>
            {detail.gradingState === "running" && (
              <p className="text-sm">AI 正在阅卷。保存后将由你接管剩余题目。</p>
            )}
            <div className="flex gap-2">
              <Button
                className="flex-1"
                variant="outline"
                disabled={disabled || !isDirty}
                onClick={() => submit(false)}
              >
                暂存
              </Button>
              <Button
                className="flex-1"
                disabled={disabled}
                onClick={() => submit(true)}
              >
                {isSubmitting ? "正在保存…" : "完成阅卷"}
              </Button>
            </div>
            {error && (
              <p role="alert" className="text-sm text-destructive">
                {error}
              </p>
            )}
            {conflict && (
              <Button variant="outline" onClick={reload}>
                重新读取最新评分
              </Button>
            )}
          </>
        ),
      }}
    />
  )
}
