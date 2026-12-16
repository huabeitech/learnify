import { answerProgress } from "./types"
import type { ReactNode } from "react"
import { Button } from "@/components/ui/button"
import { ScrollArea } from "@/components/ui/scroll-area"
import { cn } from "@/lib/utils"
import type { AnsweringItem, AnsweringMode } from "./types"

export function AnswerCard({
  items,
  activeId,
  onSelect,
  busy,
  answered,
  total,
  mode,
  summary,
  compact = false,
}: {
  items: AnsweringItem[]
  activeId?: number
  onSelect: (id: number) => void
  busy: boolean
  answered: number
  total: number
  mode: AnsweringMode
  summary?: ReactNode
  compact?: boolean
}) {
  const studying = mode === "study"
  const legend = [
    { label: "当前", style: "bg-primary" },
    { label: "已答", style: "bg-(--learner-tint)" },
    {
      label: "未答",
      style: "border border-(--learner-control-border) bg-card",
    },
  ]
  return (
    <div className="flex min-w-0 flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1">
        <h2 className="text-[17px] font-semibold">
          {studying ? "题号" : "答题卡"}
        </h2>
        {!studying && (
          <div className="text-[13px] leading-5 text-(--learner-muted) tabular-nums">
            {summary || `已答 ${answered} / ${total} 题`}
          </div>
        )}
      </div>
      {!studying && !compact && (
        <progress
          aria-label="作答进度"
          value={answered}
          max={Math.max(1, total)}
          className="h-1 w-full appearance-none overflow-hidden rounded-md bg-(--learner-tint) [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:rounded-md [&::-webkit-progress-value]:bg-primary"
        />
      )}
      <ScrollArea
        render={<nav aria-label="选择题目" />}
        className="grid max-h-[42dvh] min-h-0 min-w-0 grid-cols-[minmax(0,1fr)] grid-rows-[minmax(0,1fr)] [&>[data-slot=scroll-area-viewport]]:overscroll-contain"
      >
        <div className="grid grid-cols-5 gap-2 p-0.5 lg:gap-y-2.5 [[data-has-overflow-y]_&]:pr-3">
          {items.map((item, i) => {
            const current = item.id === activeId
            const done =
              !studying &&
              Boolean(
                answerProgress(item) !== "未答" ||
                item.answer?.correct !== undefined
              )
            const state = done
              ? item.answer?.correct === undefined
                ? answerProgress(item)
                : item.answer.correct
                  ? "回答正确"
                  : "回答错误"
              : "未答"
            return (
              <Button
                key={item.id}
                variant="ghost"
                className={cn(
                  "h-11 w-full border border-(--learner-border) bg-card px-0 text-(--learner-muted) tabular-nums lg:h-9",
                  done &&
                    "border-transparent bg-(--learner-tint) text-(--learner-accent)",
                  state === "部分填写" &&
                    !current &&
                    "border-dashed border-primary",
                  current &&
                    "border-transparent bg-primary text-primary-foreground hover:bg-primary/85"
                )}
                title={studying ? undefined : state}
                aria-current={current ? "step" : undefined}
                aria-label={
                  studying ? `第 ${i + 1} 题` : `第 ${i + 1} 题，${state}`
                }
                disabled={busy}
                onClick={() => onSelect(item.id)}
              >
                {i + 1}
              </Button>
            )
          })}
        </div>
      </ScrollArea>
      {!studying && !compact && (
        <div className="flex flex-wrap gap-x-5 gap-y-2 pt-1 text-xs text-(--learner-muted) lg:pt-2">
          {legend.map(({ label, style }) => (
            <span key={label} className="flex items-center gap-1.5">
              <span
                aria-hidden="true"
                className={cn("size-2.75 rounded-[3px]", style)}
              />
              {label}
            </span>
          ))}
        </div>
      )}
    </div>
  )
}
