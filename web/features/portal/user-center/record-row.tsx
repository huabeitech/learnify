import { learnerDate } from "../learner-date"
import Link from "next/link"
import type { ReactNode } from "react"
import type { PracticeRecord } from "@/api/practices"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import { cn } from "@/lib/utils"
import { LearnerStatus, type LearnerTone } from "../learner-section"
import type { ExamAttempt } from "../exams/api"
import { examWindowBlocked, openExamWindow } from "../exams/exam-window"

export type ExamRecord = ExamAttempt & {
  examId: string
  title: string
  startedAt: string
  deadlineAt: string
  totalScore: number | null
  awaitingAutoSubmit: boolean
}

const dateTime = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
})

const clockFormat = new Intl.DateTimeFormat("zh-CN", {
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
})

function saveScroll() {
  window.history.replaceState(
    { ...window.history.state, learnerRecordsScroll: window.scrollY },
    ""
  )
}

function RecordRow({
  overview,
  title,
  time,
  timeLabel,
  status,
  tone,
  iteration,
  result,
  action,
  href,
  newTab = false,
  onContinue,
}: {
  overview?: boolean
  title: string
  time: string
  timeLabel: string
  status: string
  tone?: LearnerTone
  iteration: string
  result: ReactNode
  action: string
  href: string
  newTab?: boolean
  onContinue?: () => void
}) {
  return (
    <li className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1.5 py-2.5 text-[13px] md:py-3 md:text-sm @min-[700px]:min-h-19 @min-[700px]:grid-cols-[52px_minmax(0,1fr)_minmax(0,1fr)_104px]">
      <time
        dateTime={time}
        className="col-start-2 row-start-1 self-start justify-self-end text-xs text-muted-foreground tabular-nums @min-[700px]:col-start-1 @min-[700px]:self-center @min-[700px]:justify-self-start"
      >
        <span className="sr-only">{timeLabel} </span>
        {overview
          ? learnerDate(new Date(time))
          : clockFormat.format(new Date(time))}
      </time>
      <div className="col-start-1 row-start-1 min-w-0 @min-[700px]:col-start-2">
        <h3
          className={cn(
            "font-semibold wrap-anywhere",
            !overview && "text-sm md:text-base"
          )}
        >
          {title}
        </h3>
        <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <LearnerStatus tone={tone}>{status}</LearnerStatus>
          {iteration}
        </div>
      </div>
      <div className="col-start-1 row-start-2 min-w-0 text-muted-foreground tabular-nums @min-[700px]:col-start-3 @min-[700px]:row-start-1">
        {result}
      </div>
      {action && (
        <Button
          variant={tone === "active" ? "default" : "secondary"}
          className="learner-action col-start-2 row-start-2 min-w-22 justify-self-end md:h-8 md:min-w-24 @min-[700px]:col-start-4 @min-[700px]:row-start-1 @min-[700px]:w-full"
          aria-label={action + " · " + title + "，" + iteration}
          nativeButton={!!onContinue}
          onClick={onContinue}
          render={
            onContinue ? undefined : (
              <Link
                href={href}
                target={newTab ? "_blank" : undefined}
                rel={newTab ? "noopener noreferrer" : undefined}
                onNavigate={newTab ? undefined : saveScroll}
              />
            )
          }
        >
          {action}
        </Button>
      )}
    </li>
  )
}
export function PracticeRecordRow({
  record: r,
  overview,
}: {
  record: PracticeRecord
  overview?: boolean
}) {
  const active = !r.completed && r.canAnswer
  const status = r.completed
    ? "已完成"
    : active
      ? "进行中"
      : r.expired
        ? "已截止"
        : "已停止作答"
  const iteration = `第 ${r.round} 轮${r.completed && r.expired ? " · 已截止" : ""}`
  const action = r.completed
    ? "查看结果"
    : active
      ? "继续练习"
      : r.answered
        ? "回看作答"
        : ""
  const href = `/learn/practice/${r.id}?mode=answer`
  const result = r.completed ? (
    <div className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 text-[13px]">
      {r.graded > 0 && (
        <span className="font-medium text-foreground">
          首答正确率 {Math.round((100 * r.correct) / r.graded)}%
        </span>
      )}
      <span className="text-xs">
        已答 {r.answered} / {r.count} 题
      </span>
      {r.graded !== 0 && (
        <span className="text-xs">首次答对 {r.correct} 题</span>
      )}
      {r.graded < r.answered && (
        <span className="text-xs">{r.answered - r.graded} 题不计正确率</span>
      )}
    </div>
  ) : (
    <div className="w-48 max-w-full">
      <span className="font-medium text-foreground">
        已答 {r.answered} / {r.count} 题
      </span>
      <progress
        aria-label="作答进度"
        value={r.answered}
        max={Math.max(1, r.count)}
        className={cn(
          "mt-1.5 block h-1 w-full appearance-none overflow-hidden rounded-md bg-muted [&::-moz-progress-bar]:bg-current [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:bg-current",
          active ? "text-primary" : "text-muted-foreground"
        )}
      />
    </div>
  )

  return (
    <RecordRow
      overview={overview}
      title={r.title}
      time={r.lastAnsweredAt ?? r.startedAt}
      timeLabel={r.lastAnsweredAt ? "最近作答" : "开始练习"}
      tone={active ? "active" : r.completed ? "success" : undefined}
      newTab={active || r.completed}
      {...{ status, iteration, result, action, href }}
    />
  )
}

function examStatus(r: ExamRecord) {
  return r.awaitingAutoSubmit
    ? "考试已截止"
    : r.status === "in_progress"
      ? "考试中"
      : r.submitType === "forced"
        ? "切屏强制交卷"
        : r.submitType === "timeout"
          ? "已自动交卷"
          : "已交卷"
}

function examResult(r: ExamRecord) {
  if (r.awaitingAutoSubmit)
    return <span className="text-(--warning-foreground)">等待自动交卷</span>
  if (r.status === "in_progress")
    return <>本次截止 {dateTime.format(new Date(r.deadlineAt))}</>
  if (r.pendingReview)
    return <LearnerStatus tone="warning">待阅卷</LearnerStatus>
  if (r.score === null)
    return r.gradingState === "done" ? (
      "已阅卷"
    ) : (
      <span className="text-(--warning-foreground)">整场结束后公布成绩</span>
    )
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="font-medium text-foreground">
        {r.score}
        {r.totalScore !== null && ` / ${r.totalScore}`} 分
      </span>
      {r.passed !== null && (
        <LearnerStatus tone={r.passed ? "success" : "error"}>
          {r.passed ? "已通过" : "未通过"}
        </LearnerStatus>
      )}
    </div>
  )
}

export function ExamRecordRow({
  record: r,
  overview,
}: {
  record: ExamRecord
  overview?: boolean
}) {
  const active = !r.awaitingAutoSubmit && r.status === "in_progress"
  const href = `/learn/exams/${r.examId}/attempt?attemptId=${r.id}`
  function resume() {
    if (!openExamWindow(href))
      toast.add({ title: examWindowBlocked, type: "error" })
  }
  return (
    <RecordRow
      overview={overview}
      title={r.title}
      time={r.startedAt}
      timeLabel="开考"
      iteration={`第 ${r.attemptNo} 次`}
      status={examStatus(r)}
      tone={
        active
          ? "active"
          : r.awaitingAutoSubmit
            ? "warning"
            : r.submitType === "forced"
              ? "error"
              : undefined
      }
      result={examResult(r)}
      action={
        r.awaitingAutoSubmit
          ? ""
          : active
            ? "继续考试"
            : r.score === null || r.pendingReview
              ? "查看详情"
              : "查看成绩"
      }
      href={href}
      onContinue={active ? resume : undefined}
    />
  )
}
