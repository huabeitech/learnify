import { QuestionHTML } from "@/components/question-html"
import optionStyles from "@/components/question-options.module.css"
import type { ReactElement, ReactNode } from "react"
import { QuestionKindLabels } from "@/src/generated/enums"
import { letter } from "./question-form"
import type { Question } from "./api"

type DisplayOption = {
  id: number
  content: string | ReactElement
  correct?: boolean
  selected?: boolean
}

export function QuestionListCard({
  kind,
  stem,
  options,
  graded = false,
  onToggleOption,
  trailing,
  children,
}: {
  kind: Question["kind"]
  stem: ReactNode
  options: DisplayOption[]
  graded?: boolean
  onToggleOption?: (id: number) => void
  trailing?: ReactNode
  children?: ReactNode
}) {
  return (
    <div className="@container min-w-0 rounded-md bg-card px-5 pt-3.5 pb-4 text-sm leading-5.5 wrap-anywhere max-[575px]:px-3 max-[575px]:pt-2 max-[575px]:pb-3">
      <div className="flex items-start gap-2 @max-lg:flex-wrap @max-lg:items-center">
        <span className="mt-0.5 inline-flex h-5 shrink-0 items-center rounded-sm bg-muted px-2 text-xs font-medium text-muted-foreground @max-lg:mr-auto">
          {QuestionKindLabels[kind] || "题型待定"}
        </span>
        <div className="min-w-0 flex-1 text-base leading-[1.65] font-normal @max-lg:order-last @max-lg:basis-full">
          {stem}
        </div>
        {trailing}
      </div>
      <ol
        className={`${optionStyles.options} mt-2 grid gap-0.5`}
        aria-label="选项"
      >
        {options.map((option, index) => {
          const incorrect = graded && option.selected && !option.correct
          const label = option.correct
            ? option.selected
              ? "学员已选 · 正确答案"
              : "正确答案"
            : incorrect
              ? "学员误选"
              : option.selected
                ? "学员已选"
                : ""
          return (
            <li
              key={option.id}
              data-correct={option.correct || undefined}
              data-incorrect={incorrect || undefined}
              className="group relative flex min-w-0 items-baseline gap-2 px-2 py-1 has-[figure]:items-center data-correct:rounded-sm data-correct:bg-(--nav-selected-bg) data-incorrect:rounded-sm data-incorrect:bg-answer-incorrect/10"
            >
              <span className="min-w-[22px] shrink-0 text-center font-medium text-muted-foreground group-data-correct:text-(--nav-selected-text) group-data-incorrect:text-answer-incorrect">
                {letter(index)}
              </span>
              <div className="min-w-0 flex-1 whitespace-pre-wrap">
                {typeof option.content === "string" ? (
                  <QuestionHTML html={option.content} />
                ) : (
                  option.content
                )}
              </div>
              {onToggleOption && (
                <button
                  type="button"
                  aria-label={`正确答案 ${letter(index)}`}
                  aria-pressed={!!option.correct}
                  className="absolute inset-0 cursor-pointer rounded-sm hover:bg-foreground/5 focus-visible:ring-2 focus-visible:ring-ring"
                  onClick={() => onToggleOption(option.id)}
                />
              )}
              {label && (
                <span className="shrink-0 px-1 py-px text-xs font-medium text-(--nav-selected-text) group-data-incorrect:text-answer-incorrect">
                  {label}
                </span>
              )}
            </li>
          )
        })}
      </ol>
      {children}
    </div>
  )
}
