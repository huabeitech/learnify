"use client"
import { useEffect } from "react"
import { Sparkles } from "lucide-react"

export function useGradingRefresh(active: boolean, reload: () => void) {
  useEffect(() => {
    if (!active) return
    const timer = setInterval(() => {
      if (!document.hidden) reload()
    }, 5000)
    return () => clearInterval(timer)
  }, [active, reload])
}
export function ProgressLine({
  done,
  total,
  manual = 0,
  unit,
}: {
  done: number
  total: number
  manual?: number
  unit: string
}) {
  return (
    <div className="grid w-full min-w-0 gap-2 py-1 text-sm">
      <div
        role="status"
        className="flex flex-wrap items-center gap-x-3 gap-y-1"
      >
        <span className="inline-flex items-center gap-2 font-medium">
          <Sparkles className="size-4 text-primary motion-safe:animate-pulse" />
          AI 正在阅卷
        </span>
        <span className="tabular-nums">
          已阅 {done} / {total} {unit}
        </span>
        {!!manual && (
          <span className="text-muted-foreground">
            {manual} {unit}待人工确认
          </span>
        )}
      </div>
      <progress
        aria-label="阅卷进度"
        className="h-1.5 w-full appearance-none overflow-hidden rounded-full bg-muted [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-muted [&::-webkit-progress-value]:bg-primary motion-safe:[&::-webkit-progress-value]:transition-all"
        value={done}
        max={total}
      />
    </div>
  )
}
export function PaperProgress({
  items,
}: {
  items: {
    gradeSource?: string
    reviewReason?: string
    position: number
    gradingStage?: string
  }[]
}) {
  const graded = items.filter((i) => i.gradeSource)
  const pending = items.filter((i) => !i.gradeSource && !i.reviewReason)
  const rules = items.filter((i) => i.gradeSource === "rule").length
  const ai = items.filter((i) => i.gradeSource?.startsWith("ai")).length
  return (
    <div className="grid w-full gap-1">
      <ProgressLine
        unit="题"
        done={graded.length}
        total={items.length}
        manual={items.length - pending.length - graded.length}
      />
      <p className="text-xs text-muted-foreground">
        规则判分 {rules} 题 · AI 评分 {ai} 题 · 待处理 {pending.length} 题
      </p>
      {pending
        .filter((i) => i.gradingStage)
        .slice(0, 3)
        .map((i) => (
          <p className="text-xs text-muted-foreground" key={i.position}>
            第 {i.position} 题 · {i.gradingStage}
          </p>
        ))}
    </div>
  )
}
