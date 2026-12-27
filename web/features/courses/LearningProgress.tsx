import { cn } from "@/lib/utils"
import type { Progress } from "./api"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

export const learningStates = [
  { value: "", label: "全部状态" },
  { value: "pending", label: "未开始" },
  { value: "active", label: "学习中" },
  { value: "exam", label: "待考核" },
  { value: "done", label: "已完成" },
]

export function LearningStateSelect(props: {
  value: string
  onChange: (value: string) => void
  className?: string
}) {
  return <CourseFilter {...props} label="学习状态" options={learningStates} />
}
export function CourseFilter({
  label,
  options,
  value,
  onChange,
  className,
}: {
  label: string
  options: typeof learningStates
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

export const finalStates = {
  locked: "未解锁",
  pending: "待考核",
  in_progress: "考核中",
  grading: "待阅卷",
  failed: "未通过",
  exhausted: "次数用尽",
  passed: "已通过",
}
export function studyStatus(data: Progress) {
  if (data.finalExam && data.finalExam.state !== "locked" && !data.completedAt)
    return finalStates[data.finalExam.state]
  return data.completedAt ? "已完成" : data.startedAt ? "学习中" : "未开始"
}

export function ProgressMeter({
  value,
  label = "课程学习进度",
  complete = value >= 100,
}: {
  value: number
  label?: string
  complete?: boolean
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
          complete ? "bg-success" : "bg-primary"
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
          {data.standalone ? (
            "课件进度"
          ) : (
            <>
              {data.finalExam ? "章节进度" : "已完成"}{" "}
              {data.completedChapterCount}/{data.chapterCount} 章
            </>
          )}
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
      <ProgressMeter value={value} complete={!!data.completedAt} />
      {!inlineDuration && (
        <span className="text-xs text-muted-foreground">{studyTime}</span>
      )}
    </div>
  )
}
