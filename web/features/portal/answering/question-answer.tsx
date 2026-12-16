import { QuestionHTML } from "@/components/question-html"
import optionStyles from "@/components/question-options.module.css"
import { useId, useRef, useState } from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import { Controller, useForm } from "react-hook-form"
import { z } from "zod"
import { Check } from "lucide-react"
import { errorMessage } from "@/api/client"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from "@/components/ui/field"
import { cn } from "@/lib/utils"
import { QuestionKind } from "@/src/generated/enums"
import type { AnsweringItem, AnsweringMode } from "./types"

const answerSchema = z.object({
  selected: z.array(z.number()).min(1, "请选择答案后提交"),
})

export function QuestionAnswer({
  item,
  formId,
  mode,
  initial,
  locked,
  showAnswers,
  busy,
  failedDraft,
  onDraft,
  onAnswer,
}: {
  item: AnsweringItem
  formId: string
  mode: AnsweringMode
  initial: number[]
  locked: boolean
  showAnswers: boolean
  busy: boolean
  failedDraft?: boolean
  onDraft: (selected: number[]) => void
  onAnswer: (selected: number[]) => Promise<void>
}) {
  const prefix = useId()
  const submitting = useRef(false)
  const [error, setError] = useState("")
  const { control, handleSubmit, formState } = useForm({
    resolver: zodResolver(answerSchema),
    defaultValues: { selected: initial },
  })
  const multiple = item.question.kind === QuestionKind.MultipleChoice
  const exam = mode === "exam"
  const instant = exam
  const disabled = busy || locked || formState.isSubmitting

  async function save(selected: number[]) {
    if (submitting.current || busy || locked) return
    submitting.current = true
    setError("")
    try {
      await onAnswer(selected)
    } catch (error) {
      setError(errorMessage(error, "保存答案失败，请重试"))
    } finally {
      submitting.current = false
    }
  }

  return (
    <form
      id={formId}
      className="flex flex-col gap-3"
      onSubmit={(event) => {
        if (instant) {
          event.preventDefault()
          return
        }
        void handleSubmit(({ selected }) => save(selected))(event)
      }}
    >
      <Controller
        name="selected"
        control={control}
        render={({ field, fieldState }) => (
          <>
            <FieldSet disabled={disabled} aria-busy={busy}>
              <FieldLegend className="sr-only">
                {multiple ? "选择所有正确答案" : "选择一个答案"}
              </FieldLegend>
              <FieldGroup className={cn(optionStyles.options, "gap-2")}>
                {item.question.options.map((option, index) => {
                  const checked = field.value.includes(option.id)
                  const id = `${prefix}-${option.id}`
                  const letter = String.fromCharCode(65 + index)
                  const correct =
                    showAnswers &&
                    item.question.answerKey?.optionIds?.includes(option.id)
                  const incorrect = showAnswers && checked && !correct
                  const optionContent = (
                    <>
                      <span
                        aria-hidden="true"
                        className={cn(
                          "flex size-7 shrink-0 items-center justify-center rounded-md bg-(--answer-feedback) text-sm font-medium text-(--learner-muted)",
                          !showAnswers &&
                            checked &&
                            "bg-primary text-primary-foreground",
                          correct &&
                            "bg-success text-background dark:text-black",
                          incorrect &&
                            "bg-answer-incorrect text-background dark:text-black"
                        )}
                      >
                        {letter}
                      </span>
                      <div
                        id={id + "-body"}
                        className="min-w-0 flex-1 wrap-anywhere whitespace-pre-wrap [&_a]:relative [&_a]:z-10 [&_audio]:relative [&_audio]:z-10 [&_video]:relative [&_video]:z-10"
                      >
                        <QuestionHTML html={option.content} />
                      </div>
                      {!showAnswers && checked && (
                        <Check
                          className="size-4 shrink-0 text-(--learner-accent)"
                          aria-hidden="true"
                        />
                      )}
                    </>
                  )

                  function choose() {
                    if (disabled || submitting.current) return
                    let selected = [option.id]
                    if (multiple) {
                      selected = checked
                        ? field.value.filter((id) => id !== option.id)
                        : [...field.value, option.id]
                    }
                    field.onChange(selected)
                    onDraft(selected)
                    setError("")
                    if (instant) void save(selected)
                  }

                  const optionClass = cn(
                    "relative min-h-[50px] min-w-0 items-center justify-start rounded-md border border-(--learner-border) px-3 py-2 text-start text-sm ring-ring/50 focus-visible:ring-2 has-[:focus-visible]:ring-2 md:text-base",
                    !disabled && "hover:bg-muted/40",
                    !showAnswers &&
                      checked &&
                      "border-(--learner-accent) bg-(--learner-tint) hover:bg-(--learner-tint)",
                    correct && "border-success/45 bg-success/10",
                    incorrect &&
                      "border-answer-incorrect/40 bg-answer-incorrect/10"
                  )

                  if (!multiple && !locked) {
                    return (
                      <div
                        key={option.id}
                        className={cn(optionClass, "flex w-full gap-2")}
                      >
                        <button
                          type="button"
                          aria-pressed={checked}
                          aria-labelledby={id + "-body"}
                          className="absolute inset-0 cursor-pointer rounded-[inherit] disabled:cursor-default"
                          onClick={choose}
                          disabled={disabled}
                        />
                        {optionContent}
                      </div>
                    )
                  }

                  return (
                    <Field
                      key={option.id}
                      orientation="horizontal"
                      data-invalid={fieldState.invalid}
                      className={optionClass}
                    >
                      {multiple && !locked && (
                        <Checkbox
                          id={id}
                          className="relative z-10"
                          ref={index === 0 ? field.ref : undefined}
                          aria-labelledby={id + "-body"}
                          checked={checked}
                          onCheckedChange={choose}
                          onBlur={field.onBlur}
                          disabled={disabled}
                          aria-invalid={fieldState.invalid}
                          aria-describedby={
                            fieldState.error && `${prefix}-error`
                          }
                        />
                      )}
                      {locked ? (
                        <>
                          {optionContent}
                          {(correct || incorrect) && (
                            <span
                              className={cn(
                                "shrink-0 text-xs font-medium",
                                correct
                                  ? "text-success"
                                  : "text-answer-incorrect"
                              )}
                            >
                              {correct ? "正确答案" : "你的选择"}
                            </span>
                          )}
                        </>
                      ) : (
                        <>
                          <FieldLabel
                            htmlFor={id}
                            className="absolute inset-0 cursor-pointer"
                          >
                            <span className="sr-only">选择 {letter}</span>
                          </FieldLabel>
                          {optionContent}
                        </>
                      )}
                    </Field>
                  )
                })}
              </FieldGroup>
              <FieldError id={`${prefix}-error`} errors={[fieldState.error]} />
            </FieldSet>
            {busy && instant && !exam && (
              <p role="status" className="text-sm text-muted-foreground">
                正在保存答案…
              </p>
            )}
            {error && (
              <Alert variant="destructive">
                <AlertDescription>{error}</AlertDescription>
              </Alert>
            )}
            {exam && failedDraft && (
              <div className="flex min-h-11 items-center justify-between gap-2">
                <div
                  role="status"
                  className="flex items-center gap-1.5 text-sm text-muted-foreground"
                >
                  {failedDraft && "答案待保存"}
                </div>
                {failedDraft && !locked && !busy && (
                  <Button
                    className="min-h-11"
                    variant="outline"
                    type="button"
                    disabled={disabled}
                    onClick={() => void save(field.value)}
                  >
                    重试保存
                  </Button>
                )}
              </div>
            )}
          </>
        )}
      />
    </form>
  )
}
