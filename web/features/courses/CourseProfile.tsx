import { useRef, useState } from "react"
import { ImagePlus, Trash2 } from "lucide-react"
import {
  useController,
  type Control,
  type UseFormClearErrors,
} from "react-hook-form"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldError,
} from "@/components/ui/field"
import { CourseCategorySelect } from "./CourseCategories"
import { CourseCover } from "./media"
import { CourseTextEditor } from "./CourseTextEditor"
import type { CourseFields } from "./course-authoring"
import type { CourseCategory } from "./api"
import { FinalExamSettings, type FinalPapers } from "./FinalExamSettings"
import { DurationInput } from "./DurationInput"

const coverHelp = "建议 16:9 · JPG / PNG · 最大 5 MiB"

function LearningChoice({
  label,
  options,
  value,
  onChange,
}: {
  label: string
  options: [string, string]
  value: boolean
  onChange: (second: boolean) => void
}) {
  return (
    <div className="grid min-w-0 content-start gap-2">
      <span className="text-sm font-medium">{label}</span>
      <div
        role="group"
        aria-label={label}
        className="grid grid-cols-2 gap-1 rounded-md bg-muted p-1"
      >
        {options.map((option, i) => (
          <Button
            key={option}
            type="button"
            variant="ghost"
            aria-pressed={value === (i === 1)}
            className="h-11 rounded-sm px-1 text-muted-foreground aria-pressed:bg-background aria-pressed:text-(--nav-selected-text) aria-pressed:shadow-xs md:h-8"
            onClick={() => onChange(i === 1)}
          >
            {option}
          </Button>
        ))}
      </div>
    </div>
  )
}

export function CourseProfile({
  standalone,
  finalPapers,
  finalPaperTitle,
  control,
  clearErrors,
  categories,
  busy,
  cover,
  setCover,
}: {
  standalone: boolean
  finalPapers: FinalPapers
  finalPaperTitle?: string
  control: Control<CourseFields>
  clearErrors: UseFormClearErrors<CourseFields>
  categories?: CourseCategory[]
  busy: boolean
  cover: File | string
  setCover: (cover: File | string) => void
}) {
  const {
    field: title,
    fieldState: { error: titleError },
    formState: { isSubmitted },
  } = useController({ control, name: "title" })
  const {
    field: summary,
    fieldState: { error: summaryError },
  } = useController({ control, name: "summary" })
  const { field: seq } = useController({ control, name: "sequential" })
  const { field: mode } = useController({ control, name: "completionMode" })
  const { field: seconds } = useController({
    control,
    name: "defaultRequiredSeconds",
  })
  const { field: category } = useController({ control, name: "categoryId" })
  const { field: introduction } = useController({
    control,
    name: "introduction",
  })
  const coverPicker = useRef<HTMLInputElement>(null)
  const coverButton = useRef<HTMLButtonElement>(null)
  const [coverError, setCoverError] = useState(false)

  function chooseCover(file?: File) {
    if (!file || busy) return
    if (
      !file.size ||
      file.size > 5 * 1024 * 1024 ||
      !["image/jpeg", "image/png"].includes(file.type)
    ) {
      setCoverError(true)
      return
    }
    setCover(file)
    setCoverError(false)
  }
  return (
    <FieldGroup className="flex-1 gap-5 rounded-md bg-background p-4 sm:gap-6 sm:p-6 lg:p-8">
      <div className="grid min-w-0 items-start gap-5 lg:grid-cols-[minmax(0,1fr)_18rem] lg:gap-8">
        <div className="grid min-w-0 gap-5">
          <div className="grid min-w-0 items-start gap-5 sm:grid-cols-[minmax(0,1fr)_minmax(9rem,0.52fr)] sm:gap-4">
            <Field data-invalid={!!titleError || undefined}>
              <FieldLabel htmlFor="course-title">
                课程名称 <span className="text-destructive">*</span>
              </FieldLabel>
              <Input
                id="course-title"
                className="h-11 md:h-10"
                placeholder="为课程命名"
                aria-invalid={!!titleError}
                aria-describedby={titleError ? "course-title-error" : undefined}
                required
                maxLength={200}
                {...title}
                onChange={(e) => {
                  title.onChange(e)
                  if (!isSubmitted && titleError) clearErrors("title")
                }}
              />
              <FieldError id="course-title-error">
                {titleError?.message}
              </FieldError>
            </Field>
            <Field>
              <FieldLabel htmlFor="course-category-select">课程分类</FieldLabel>
              <CourseCategorySelect
                categories={categories ?? []}
                value={category.value}
                onChange={category.onChange}
                onBlur={category.onBlur}
                triggerRef={category.ref}
                disabled={busy || !categories}
              />
            </Field>
          </div>
          <Field data-invalid={!!summaryError || undefined}>
            <div className="flex items-center justify-between gap-2">
              <FieldLabel htmlFor="course-summary">
                课程摘要 <span className="text-destructive">*</span>
              </FieldLabel>
              <span
                id="course-summary-count"
                className="text-xs text-muted-foreground"
              >
                {Array.from(summary.value.trim()).length} / 200 字
              </span>
            </div>
            <Textarea
              {...summary}
              onChange={(e) => {
                summary.onChange(e)
                if (!isSubmitted && summaryError) clearErrors("summary")
              }}
              id="course-summary"
              required
              className="min-h-20 resize-y"
              rows={3}
              placeholder="用一两句话概括课程，显示在课程列表和封面旁"
              aria-invalid={!!summaryError}
              aria-describedby={
                summaryError
                  ? "course-summary-count course-summary-error"
                  : "course-summary-count"
              }
            />
            <FieldError id="course-summary-error">
              {summaryError?.message}
            </FieldError>
          </Field>
        </div>
        <Field
          data-invalid={coverError || undefined}
          className="min-w-0 lg:self-stretch"
        >
          <FieldLabel htmlFor="course-cover">
            课程封面{" "}
            <small className="text-xs text-muted-foreground">选填</small>
          </FieldLabel>
          <div
            className="grid min-w-0 grid-cols-[7rem_minmax(0,1fr)] items-center gap-3 sm:grid-cols-[9rem_minmax(0,1fr)] lg:flex lg:flex-1 lg:flex-col lg:items-stretch"
            onDragOver={(e) => e.preventDefault()}
            onDrop={(e) => {
              e.preventDefault()
              chooseCover(e.dataTransfer.files[0])
            }}
          >
            <div className="group/cover relative aspect-video overflow-hidden rounded-md bg-muted/40 lg:aspect-auto lg:min-h-40 lg:flex-1">
              {cover ? (
                <>
                  <CourseCover
                    source={cover}
                    className="absolute inset-0 size-full"
                  />
                  <div className="absolute inset-x-0 bottom-0 flex justify-end gap-1 bg-gradient-to-t from-black/65 to-transparent p-1 group-focus-within/cover:pointer-events-auto group-focus-within/cover:opacity-100 group-hover/cover:pointer-events-auto group-hover/cover:opacity-100 motion-safe:transition-opacity [@media(hover:hover)_and_(pointer:fine)]:pointer-events-none [@media(hover:hover)_and_(pointer:fine)]:opacity-0">
                    <Button
                      ref={coverButton}
                      type="button"
                      size="icon"
                      variant="ghost"
                      aria-label="更换封面"
                      aria-invalid={coverError || undefined}
                      aria-describedby={
                        coverError
                          ? "course-cover-help course-cover-error"
                          : "course-cover-help"
                      }
                      title="更换封面"
                      className="size-11 bg-black/45 text-white hover:bg-black/70 hover:text-white focus-visible:ring-white [@media(pointer:fine)]:size-9"
                      onClick={() => coverPicker.current?.click()}
                    >
                      <ImagePlus />
                    </Button>
                    <Button
                      type="button"
                      size="icon"
                      variant="ghost"
                      aria-label="移除封面"
                      title="移除封面"
                      className="size-11 bg-black/45 text-white hover:bg-black/70 hover:text-white focus-visible:ring-white [@media(pointer:fine)]:size-9"
                      onClick={() => {
                        setCover("")
                        setCoverError(false)
                        requestAnimationFrame(() =>
                          coverButton.current?.focus()
                        )
                      }}
                    >
                      <Trash2 />
                    </Button>
                  </div>
                </>
              ) : (
                <Button
                  ref={coverButton}
                  type="button"
                  variant="ghost"
                  aria-label="选择课程封面"
                  aria-invalid={coverError || undefined}
                  aria-describedby={
                    coverError
                      ? "course-cover-help course-cover-error"
                      : "course-cover-help"
                  }
                  className="absolute inset-0 size-full flex-col gap-1 border border-dashed border-border p-1 lg:gap-2"
                  onClick={() => coverPicker.current?.click()}
                >
                  <span className="grid size-7 place-items-center rounded-md bg-[var(--nav-selected-bg)] text-[var(--nav-selected-text)] lg:size-9">
                    <ImagePlus className="size-5" />
                  </span>
                  <span className="text-xs font-medium text-[var(--nav-selected-text)] lg:text-sm">
                    上传封面
                  </span>
                  <span
                    aria-hidden="true"
                    className="hidden text-xs font-normal text-muted-foreground lg:inline"
                  >
                    {coverHelp}
                  </span>
                </Button>
              )}
            </div>
            <input
              ref={coverPicker}
              id="course-cover"
              hidden
              type="file"
              accept="image/jpeg,image/png"
              onChange={(e) => {
                chooseCover(e.target.files?.[0])
                e.target.value = ""
              }}
            />
            <FieldDescription
              id="course-cover-help"
              className="text-xs lg:sr-only"
            >
              {coverHelp}
            </FieldDescription>
          </div>
          {coverError && (
            <FieldError id="course-cover-error">
              请选择 5 MiB 以内的 JPG 或 PNG 图片
            </FieldError>
          )}
        </Field>
      </div>
      {!standalone && (
        <fieldset className="grid min-w-0 gap-5 sm:grid-cols-2 sm:gap-4 lg:grid-cols-[1fr_1fr_18rem] lg:gap-8">
          <legend className="sr-only">学习设置</legend>
          <LearningChoice
            label="学习顺序"
            options={["自由学习", "顺序学习"]}
            value={seq.value}
            onChange={seq.onChange}
          />
          <LearningChoice
            label="章节完成方式"
            options={["手动完成", "按时长完成"]}
            value={mode.value === "duration"}
            onChange={(timed) => mode.onChange(timed ? "duration" : "manual")}
          />
          {mode.value === "duration" && (
            <Field>
              <FieldLabel htmlFor="course-duration">每章默认时长</FieldLabel>
              <DurationInput
                id="course-duration"
                value={seconds.value}
                onChange={seconds.onChange}
              />
            </Field>
          )}
        </fieldset>
      )}
      <FinalExamSettings
        standalone={standalone}
        optionsData={finalPapers}
        control={control}
        savedTitle={finalPaperTitle}
      />
      <Field className="flex-1">
        <FieldLabel id="course-introduction-label">
          课程简介 <small className="text-xs text-muted-foreground">选填</small>
        </FieldLabel>
        <div
          id="course-introduction"
          role="group"
          aria-labelledby="course-introduction-label"
          tabIndex={-1}
          className="relative min-h-56 flex-1"
        >
          <CourseTextEditor
            inputAria={{ "aria-label": "课程简介" }}
            placeholder="介绍学习目标、适合人群或课前准备，显示在「课程介绍」中。"
            disabled={busy}
            value={introduction.value}
            onChange={introduction.onChange}
          />
        </div>
      </Field>
    </FieldGroup>
  )
}
