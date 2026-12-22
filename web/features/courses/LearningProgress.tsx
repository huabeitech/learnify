import { cn } from "@/lib/utils"
import type { Progress, Study } from "./api"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

const states = [
  { value: "", label: "全部状态" },
  { value: "pending", label: "未开始" },
  { value: "active", label: "学习中" },
  { value: "done", label: "已完成" },
]

export function LearningStateSelect(props: {
  value: string
  onChange: (value: string) => void
  className?: string
}) {
  return <CourseFilter {...props} label="学习状态" options={states} />
}
export function CourseFilter({
  label,
  options,
  value,
  onChange,
  className,
}: {
  label: string
  options: typeof states
  value: string
  onChange: (value: string) => void
  className?: string
}) {
  return (
    <Select
      value={value}
      onValueChange={(v) => {
        if (v !== null) onChange(v)
      }}
    >
      <SelectTrigger aria-label={label} className={cn("w-28", className)}>
        <SelectValue>
          {options.find((s) => s.value === value)?.label}
        </SelectValue>
      </SelectTrigger>
      <SelectContent align="end" alignItemWithTrigger={false}>
        {options.map((s) => (
          <SelectItem
            className="min-h-11 md:min-h-8"
            key={s.value}
            value={s.value}
          >
            {s.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

export function duration(seconds = 0) {
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  return (
    [
      hours && hours + " 小时",
      minutes && minutes + " 分",
      seconds % 60 && (seconds % 60) + " 秒",
    ]
      .filter(Boolean)
      .join(" ") || "0 秒"
  )
}

export function studyStatus(data: Study) {
  return data.completedAt ? "已完成" : data.startedAt ? "学习中" : "未开始"
}

export function ProgressMeter({
  value,
  label = "课程学习进度",
}: {
  value: number
  label?: string
}) {
  return (
    <span
      role="progressbar"
      aria-label={label}
      aria-valuenow={Math.floor(value)}
      className="block h-1.5 w-full overflow-hidden rounded-full bg-muted"
    >
      <span
        className={cn(
          "block h-full rounded-full transition-[width] motion-reduce:transition-none",
          value >= 100 ? "bg-success" : "bg-primary"
        )}
        style={{ width: value + "%" }}
      />
    </span>
  )
}

export function ProgressSummary({
  data,
  inlineDuration = false,
}: {
  data: Progress
  inlineDuration?: boolean
}) {
  const value = Math.floor(data.progress ?? 0)
  const studyTime = "累计学习 " + duration(data.studySeconds)
  return (
    <div className="grid gap-2 text-sm tabular-nums">
      <div className="flex items-baseline justify-between gap-x-3">
        <span className="text-muted-foreground">
          已完成 {data.completedChapterCount}/{data.chapterCount} 章
          {inlineDuration && " · " + studyTime}
        </span>
        <span
          className={cn(
            "font-semibold",
            data.completedAt ? "text-success" : "text-foreground"
          )}
        >
          {value}%
        </span>
      </div>
      <ProgressMeter value={value} />
      {!inlineDuration && (
        <span className="text-xs text-muted-foreground">{studyTime}</span>
      )}
    </div>
  )
}
