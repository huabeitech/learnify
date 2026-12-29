import { QuestionHTML } from "@/components/question-html"
import type { DragEventHandler } from "react"
import { Check, GripVertical, Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { cn } from "@/lib/utils"
import { QuestionKindLabels, QuestionPoints } from "@/src/generated/enums"
import type { Question } from "./api"

export const dragHandleClass =
  "grid min-h-8 min-w-5 place-items-center rounded-md text-muted-foreground aria-disabled:cursor-default [&[draggable=true]]:cursor-grab [&[draggable=true]]:hover:bg-accent [&[draggable=true]]:active:cursor-grabbing"
export const questionRowClass =
  "relative grid grid-cols-[var(--paper-number-width)_minmax(0,1fr)_auto] items-start gap-2 border-t py-4 text-base first:border-t-0 hover:bg-muted focus-within:bg-muted @max-[640px]:grid-cols-[var(--paper-number-width)_minmax(0,1fr)]"
export const dropBeforeClass =
  "before:absolute before:inset-x-0 before:-top-px before:h-0.5 before:bg-primary"
export const dropAfterClass =
  "after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:bg-primary"

export function QuestionPointsInput({
  index,
  value,
  disabled,
  onChange,
}: {
  index: number
  value: number | ""
  disabled: boolean
  onChange: (points: number) => void
}) {
  return (
    <label className="relative w-21 shrink-0">
      <Input
        type="number"
        min={1}
        max={QuestionPoints.Max}
        step={1}
        aria-label={`第 ${index + 1} 题分值`}
        className="pr-7"
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(Number(event.target.value))}
      />
      <span
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 right-2 -translate-y-1/2"
      >
        分
      </span>
    </label>
  )
}

function QuestionKindTag({ kind }: { kind: Question["kind"] }) {
  return (
    <span className="me-2 inline-block rounded-sm border px-1.5 align-[1px] text-xs/[18px] whitespace-nowrap text-muted-foreground">
      {QuestionKindLabels[kind]}
    </span>
  )
}

export function BankQuestionRow({
  question,
  added,
  inline = false,
  disabled,
  target,
  onAdd,
  onDragStart,
  onDragEnd,
}: {
  question: Question
  added: boolean
  inline?: boolean
  disabled: boolean
  target: string
  onAdd: () => void
  onDragStart: DragEventHandler<HTMLSpanElement>
  onDragEnd: () => void
}) {
  return (
    <article className="grid grid-cols-[1.25rem_minmax(0,1fr)_2rem] items-center gap-2 border-b py-3 last:border-b-0">
      <span
        className={cn(dragHandleClass, added && "invisible")}
        draggable={!disabled}
        title={`拖到${target}中`}
        onDragStart={(event) => onDragStart(event)}
        onDragEnd={onDragEnd}
      >
        <GripVertical className="size-4" />
      </span>
      {inline ? (
        <div className="min-w-0 leading-[22px] wrap-anywhere whitespace-pre-wrap">
          <QuestionKindTag kind={question.kind} />
          <QuestionHTML html={question.stem} />
        </div>
      ) : (
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
            <span>{QuestionKindLabels[question.kind]}</span>
            {added && (
              <span className="flex items-center gap-1 text-(--nav-selected-text)">
                <Check size={14} />
                已加入
              </span>
            )}
          </div>
          <div className="mt-1 leading-[22px] wrap-anywhere whitespace-pre-wrap">
            <QuestionHTML html={question.stem} />
          </div>
        </div>
      )}
      {(inline || !added) && (
        <Button
          size="icon-sm"
          variant="outline"
          disabled={disabled || added}
          title={added ? `已加入${target}` : `加入${target}`}
          aria-label={`${added ? "已加入" : "加入"}${target}：试题 #${question.id}`}
          onClick={onAdd}
        >
          {added ? <Check /> : <Plus />}
        </Button>
      )}
    </article>
  )
}

export function QuestionContent({
  kind,
  stem,
  options,
}: {
  kind?: Question["kind"]
  stem: Question["stem"]
  options?: Question["options"]
}) {
  return (
    <div data-question-content className="grid min-w-0 gap-2 text-base/6">
      <div className="wrap-anywhere whitespace-pre-wrap">
        {kind && <QuestionKindTag kind={kind} />}
        <QuestionHTML html={stem} />
      </div>
      {!!options?.length && (
        <ol
          aria-label="选项"
          type="A"
          className="grid list-[upper-alpha] gap-1 ps-6 @max-[640px]:ps-4"
        >
          {options.map((option) => (
            <li
              key={option.id}
              className="ps-1 wrap-anywhere whitespace-pre-wrap marker:font-semibold marker:text-muted-foreground"
            >
              <QuestionHTML html={option.content} />
            </li>
          ))}
        </ol>
      )}
    </div>
  )
}
