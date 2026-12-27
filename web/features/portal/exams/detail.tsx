"use client"

import { useLearningRefresh } from "../use-learning-refresh"
import { integrityLabels, integritySummary } from "@/features/exams/integrity"
import { MessageDialog } from "@/components/dialog"
import Link from "next/link"
import { useRef, useState } from "react"
import { ApiError, errorMessage } from "@/api/client"
import { ArrowRight } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  PortalTaskAccess,
  PortalTaskError,
  PortalTaskLoading,
} from "../task-access"
import { learnerDate } from "../task-list"
import {
  examPhases,
  formatExamMinutes,
  startExam,
  type LearnerExamDetail,
} from "./api"
import { cn } from "@/lib/utils"
import { examWindowBlocked, openExamWindow } from "./exam-window"
import { useLearnerPageTitle } from "../use-learner-page-title"

export function ExamDetailPage({ id }: { id: string }) {
  const path = `/exams/${id}`
  return (
    <PortalTaskAccess path={path} label="考试">
      <ExamDetail path={path} />
    </PortalTaskAccess>
  )
}

function ExamDetail({ path }: { path: string }) {
  const exam = useResource<LearnerExamDetail>(path)
  useLearnerPageTitle(exam.error ? undefined : exam.data?.title)
  if (exam.error)
    return <PortalTaskError error={exam.error} retry={exam.reload} />
  if (exam.loading || !exam.data) return <PortalTaskLoading label="考试" />
  if (exam.data.courseId)
    return (
      <Link
        className="text-primary"
        href={"/learn/courses/library/" + exam.data.courseId + "?tab=directory"}
      >
        返回课程查看考核
      </Link>
    )
  return <ExamOverview exam={exam.data} path={path} reload={exam.reload} />
}

function ExamOverview({
  exam,
  path,
  reload,
}: {
  exam: LearnerExamDetail
  path: string
  reload: () => void
}) {
  const [confirm, setConfirm] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  useLearningRefresh(reload, confirm ? undefined : path)
  const starting = useRef(false)
  const attemptPath = `/learn${path}/attempt?from=detail`
  const startLabel = exam.attempts.length ? "再次开考" : "开始考试"
  const duration = formatExamMinutes(exam.durationSeconds)
  const times = [
    ["开放时间", learnerDate(exam.startAt)],
    ["截止时间", learnerDate(exam.endAt)],
  ] as const
  const showStartPanel =
    Boolean(exam.active) || exam.nextAttempt > 0 || exam.phase === "scheduled"
  const missed = exam.phase === "closed" && exam.attempts.length === 0
  const facts = [
    ["单次时限", `${duration} 分钟`],
    [
      missed ? "次数上限" : "剩余次数",
      `${missed ? exam.maxAttempts : Math.max(0, exam.maxAttempts - exam.attempts.length)} 次`,
    ],
    ...(exam.totalScore
      ? [
          ["试卷满分", `${exam.totalScore} 分`],
          ["及格分数", `${exam.passScore} 分`],
        ]
      : [["阅卷结果", "只判对错"]]),
  ]

  function resume() {
    setError(openExamWindow(attemptPath) ? "" : examWindowBlocked)
  }

  async function start() {
    if (starting.current) return

    // Open during the click, before awaiting the start request.
    const examWindow = openExamWindow()
    if (!examWindow) {
      setError(examWindowBlocked)
      return
    }

    starting.current = true
    setBusy(true)
    setError("")
    try {
      await startExam(path, exam.nextAttempt)
      if (!examWindow.closed) examWindow.location.replace(attemptPath)
      setConfirm(false)
      reload()
    } catch (error) {
      examWindow.close()
      setError(errorMessage(error, "开考失败，请重试"))
      if (error instanceof ApiError && error.status === 409) setConfirm(false)
    } finally {
      starting.current = false
      setBusy(false)
    }
  }

  return (
    <div className="flex flex-col gap-3 md:gap-4">
      <header className="flex flex-col gap-2 pb-1">
        <div className="flex min-h-11 flex-wrap items-center gap-x-3 gap-y-1">
          <h1 className="text-xl leading-8 font-semibold wrap-anywhere md:text-2xl">
            {exam.title}
          </h1>
          <Badge
            variant="secondary"
            className={cn(
              "min-h-6",
              exam.phase !== "closed" &&
                "bg-(--learner-tint) text-(--learner-accent)"
            )}
          >
            {examPhases[exam.phase]}
          </Badge>
        </div>
        {exam.description && (
          <p className="text-sm leading-6 wrap-anywhere whitespace-pre-wrap text-(--learner-muted)">
            {exam.description}
          </p>
        )}
      </header>
      <dl
        className={cn(
          "grid grid-cols-2 divide-x divide-(--learner-control-border) rounded-[10px] py-3 md:py-4",
          exam.phase === "closed"
            ? "bg-card text-muted-foreground"
            : "bg-(--learner-tint)"
        )}
      >
        {times.map(([label, { date, time }]) => (
          <div
            key={label}
            className="flex min-w-0 flex-col gap-2 px-3 md:gap-3 md:px-7"
          >
            <dt
              className={cn(
                "text-sm font-medium",
                exam.phase !== "closed" && "text-(--learner-accent)"
              )}
            >
              {label}
            </dt>
            <dd className="flex flex-wrap gap-x-2 text-base font-medium tabular-nums md:text-xl">
              <span>{time ? date : "—"}</span>
              {time && <span>{time}</span>}
            </dd>
          </div>
        ))}
      </dl>
      <div
        className={cn(
          "grid gap-3 md:gap-6",
          showStartPanel && "md:grid-cols-[minmax(0,5fr)_minmax(15rem,3fr)]"
        )}
      >
        <section
          className={cn(
            "learner-panel p-3 md:px-6 md:py-5",
            showStartPanel && "md:min-h-[225px]"
          )}
        >
          <h2 className="mb-3 text-base font-semibold md:mb-4 md:text-lg">
            考试规则
          </h2>
          <dl
            className={cn(
              "grid grid-cols-2 gap-x-4 gap-y-1.5 md:gap-y-4",
              !showStartPanel && "md:grid-cols-4"
            )}
          >
            {facts.map(([label, value]) => (
              <div key={label}>
                <dt className="text-[13px] text-(--learner-muted)">{label}</dt>
                <dd className="mt-1 text-base font-semibold md:text-xl">
                  {value}
                </dd>
              </div>
            ))}
          </dl>
        </section>
        {showStartPanel && (
          <section className="learner-panel flex flex-col gap-3 p-3 md:px-6 md:py-5">
            <h2 className="text-base font-semibold md:text-lg">开考须知</h2>
            <div className="flex flex-col gap-1 text-sm leading-6 text-(--learner-muted)">
              <p>开考后开始计时，离开页面仍会计时。</p>
              <p>到达个人时限或考试截止时间时自动交卷。</p>
              {exam.integrity && <p>{integritySummary(exam.integrity)}</p>}
              {exam.integrity?.switching && (
                <p>
                  切换标签、锁屏或接听来电可能计次。系统记录离开时长、题号和窗口接管情况。
                </p>
              )}
            </div>
            {exam.active ? (
              <Button
                className="learner-submit mt-auto md:h-11"
                onClick={resume}
              >
                继续考试{" "}
                <ArrowRight data-icon="inline-end" aria-hidden="true" />
              </Button>
            ) : exam.nextAttempt > 0 ? (
              <Button
                className="learner-submit mt-auto md:h-11"
                onClick={() => {
                  setError("")
                  setConfirm(true)
                }}
              >
                {startLabel}{" "}
                <ArrowRight data-icon="inline-end" aria-hidden="true" />
              </Button>
            ) : (
              <Button
                variant="outline"
                className="learner-submit mt-auto md:h-11"
                onClick={reload}
              >
                刷新状态
              </Button>
            )}
            {error && !confirm && (
              <PortalTaskError
                error={error}
                retry={exam.active ? resume : reload}
              />
            )}
          </section>
        )}
      </div>
      {(!showStartPanel || exam.attempts.length > 0) && (
        <ExamRecords exam={exam} reload={reload} />
      )}
      {confirm && (
        <MessageDialog
          title={startLabel + "？"}
          content={`开考后开始计时，离开页面仍会计时。单次最多 ${duration} 分钟，到个人时限或考试截止时自动交卷。${exam.integrity ? integritySummary(exam.integrity) : ""}`}
          confirmText="确认开考"
          loadingText="正在开考…"
          busy={busy}
          error={error}
          onCancel={() => setConfirm(false)}
          onConfirm={start}
        />
      )}
    </div>
  )
}

function ExamRecords({
  exam,
  reload,
}: {
  exam: LearnerExamDetail
  reload: () => void
}) {
  return (
    <section
      aria-labelledby="exam-attempts"
      className="learner-panel px-3 md:px-6"
    >
      <div className="flex min-h-14 items-center justify-between gap-3 border-b border-(--learner-border)">
        <h2 id="exam-attempts" className="text-base font-semibold md:text-lg">
          我的考试记录
        </h2>
        {(exam.phase === "open" ||
          exam.attempts.some((attempt) => attempt.pendingReview)) && (
          <Button
            variant="ghost"
            className="learner-action text-(--learner-accent) md:h-11"
            onClick={reload}
          >
            刷新状态
          </Button>
        )}
      </div>
      {exam.attempts.length === 0 ? (
        <p className="py-5 font-medium">未参加此次考试</p>
      ) : (
        <ul className="divide-y divide-(--learner-border)">
          {exam.attempts.map((attempt) => (
            <li
              key={attempt.id}
              className="flex items-start justify-between gap-4 py-4 text-sm"
            >
              <div>
                <p className="text-base font-medium">
                  第 {attempt.attemptNo} 次考试
                </p>
                <p className="mt-1 text-(--learner-muted)">
                  {attempt.status === "in_progress"
                    ? "考试进行中"
                    : attempt.submitType === "forced"
                      ? "切屏强制交卷"
                      : attempt.submitType === "timeout"
                        ? "已自动交卷"
                        : "已交卷"}
                </p>
                {attempt.integrityStatus && (
                  <span className="text-sm text-muted-foreground">
                    切屏 {attempt.leaveCount} 次 ·{" "}
                    {integrityLabels[attempt.integrityStatus]}
                  </span>
                )}
              </div>
              {attempt.status === "submitted" && (
                <div className="text-right">
                  {attempt.score === null && attempt.gradingState !== "done" ? (
                    <>
                      <p className="text-base font-medium">
                        {attempt.pendingReview ? "待阅卷" : "成绩待公布"}
                      </p>
                      {exam.phase !== "closed" && (
                        <p className="mt-1 text-(--learner-muted)">
                          {attempt.pendingReview
                            ? "阅卷完成且考试结束后公布成绩"
                            : "考试结束后公布成绩"}
                        </p>
                      )}
                    </>
                  ) : (
                    <>
                      <p className="text-2xl font-semibold tabular-nums">
                        {attempt.score == null
                          ? "已阅卷"
                          : `${attempt.score} / ${exam.totalScore} 分`}
                      </p>
                      {attempt.passed !== null && (
                        <p
                          className={cn(
                            "mt-1",
                            attempt.passed ? "text-success" : "text-destructive"
                          )}
                        >
                          {attempt.passed ? "已通过" : "未通过"}
                        </p>
                      )}
                      <Button
                        nativeButton={false}
                        render={
                          <Link
                            href={`/learn/exams/${exam.id}/attempt?attemptId=${attempt.id}&from=detail`}
                          />
                        }
                        size="sm"
                        variant="link"
                      >
                        查看成绩详情
                      </Button>
                    </>
                  )}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
