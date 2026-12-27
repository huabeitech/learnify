"use client"

import { CertificateLink } from "@/features/certificates/records"
import { ProgressLine, useGradingRefresh } from "@/components/grading-progress"
import { useCallback, useEffect } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { Check, TriangleAlert } from "lucide-react"
import { BlankAnswers } from "@/components/blank-answers"
import { QuestionHTML } from "@/components/question-html"
import type { AnswerKey, LearnerAnswer } from "@/api/questions"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { EmptyState } from "@/components/empty-state"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  PortalTaskAccess,
  PortalTaskError,
  PortalTaskLoading,
} from "../task-access"
import { GuardedExam } from "./guarded-exam"
import { ActiveExam } from "./active"
import type { ExamAttempt, LearnerExamDetail } from "./api"
import { notifyLearningChange } from "../use-learning-refresh"
import { ExamBack } from "./back"
import { useLearnerPageTitle } from "../use-learner-page-title"

export function ExamAttemptPage({
  id,
  attemptId,
}: {
  id: string
  attemptId?: string
}) {
  const path = `/exams/${id}`
  return (
    <main className="learner-ui flow-root min-h-dvh bg-(--answer-feedback) text-foreground">
      <PortalTaskAccess
        path={`${path}/attempt${attemptId ? `?attemptId=${encodeURIComponent(attemptId)}` : ""}`}
        label="考试"
      >
        <ExamAttemptContent path={path} attemptId={attemptId} />
      </PortalTaskAccess>
    </main>
  )
}

function ExamAttemptContent({
  path,
  attemptId,
}: {
  path: string
  attemptId?: string
}) {
  const exam = useResource<LearnerExamDetail>(path)
  const data = exam.error ? undefined : exam.data
  const active = data?.active
  const answering = active && (!attemptId || active.id === attemptId)
  const submitted = answering
    ? undefined
    : data?.attempts.find(
        (attempt) =>
          attempt.status === "submitted" &&
          (!attemptId || attempt.id === attemptId)
      )
  useGradingRefresh(!!submitted?.gradingTotal, exam.reload)
  const stage = answering ? "答题" : submitted ? "交卷回执" : undefined
  useLearnerPageTitle(data?.title, stage)

  if (exam.error)
    return (
      <div className="mx-auto flex max-w-lg flex-col gap-3">
        <ExamBack />
        <PortalTaskError error={exam.error} retry={exam.reload} />
      </div>
    )
  if (!data) return <PortalTaskLoading label="考试" />
  if (answering && data.integrity)
    return (
      <GuardedExam
        key={active.id}
        id={active.id}
        path={path}
        reload={exam.reload}
      />
    )
  if (answering)
    return (
      <ActiveExam
        key={active.id}
        exam={data}
        paper={active}
        path={path}
        reload={exam.reload}
      />
    )

  return submitted ? (
    <ExamReceipt
      exam={data}
      attempt={submitted}
      fromRecords={Boolean(attemptId)}
    />
  ) : (
    <EmptyState
      className="mx-auto max-w-lg"
      text={attemptId ? "未找到这次考试记录" : "考试尚未开始"}
      action={
        <Button nativeButton={false} render={<Link href={`/learn${path}`} />}>
          查看考试详情
        </Button>
      }
    />
  )
}

function ExamReceipt({
  exam,
  attempt,
  fromRecords,
}: {
  exam: LearnerExamDetail
  attempt: ExamAttempt
  fromRecords: boolean
}) {
  const focusTitle = useCallback(
    (node: HTMLHeadingElement | null) => node?.focus(),
    []
  )
  // The receipt covers manual, timed and forced submissions.
  useEffect(() => {
    notifyLearningChange("/exams/" + exam.id)
    notifyLearningChange("/exam-records")
    if (exam.courseId) notifyLearningChange("/courses")
  }, [exam.id, exam.courseId, attempt.id])
  const released = attempt.score !== null || attempt.gradingState === "done"
  const fromDetail = useSearchParams().get("from") === "detail"
  const back = exam.courseId
    ? {
        href: "/learn/courses/library/" + exam.courseId + "?tab=directory",
        label: "返回课程",
      }
    : fromDetail
      ? { href: `/learn/exams/${exam.id}`, label: "返回考试详情" }
      : fromRecords
        ? { href: "/learn/user/exam-records", label: "返回考试记录" }
        : { href: "/learn/exams", label: "返回考试列表" }
  return (
    <section className="mx-auto mt-[min(21vh,12rem)] flex w-[calc(100%-2rem)] max-w-[660px] flex-col items-start gap-5 rounded-md border border-(--learner-border) bg-card p-4 md:min-h-[404px] md:p-8">
      {attempt.submitType === "forced" ? (
        <span className="grid size-11 place-items-center rounded-md bg-(--warning-background) text-(--warning-foreground)">
          <TriangleAlert className="size-5" aria-hidden="true" />
        </span>
      ) : (
        <span className="grid size-11 place-items-center rounded-md bg-success/10 text-success">
          <Check className="size-5" aria-hidden="true" />
        </span>
      )}
      <div className="flex min-w-0 flex-col gap-2">
        <h1
          tabIndex={-1}
          ref={focusTitle}
          className="text-[35px] font-semibold"
        >
          {attempt.submitType === "forced"
            ? "已强制交卷"
            : attempt.submitType === "timeout"
              ? "已自动交卷"
              : "已交卷"}
        </h1>
        <p className="text-lg font-medium wrap-anywhere">
          {exam.title} · 第 {attempt.attemptNo} 次考试
        </p>
      </div>
      {attempt.submitType === "forced" && (
        <p className="rounded-md bg-(--warning-background) px-3 py-2 text-sm leading-6 text-(--warning-foreground)">
          切屏达到 {exam.integrity?.switching?.limit} 次，已提交{" "}
          {attempt.savedCount ?? 0}{" "}
          道题的答案。仅以已保存的答案计分，本次考试机会已使用。
        </p>
      )}
      <section
        aria-label="成绩"
        className="flex w-full flex-col gap-3 border-t border-(--learner-border) pt-4 text-sm"
      >
        <div className="flex items-center justify-between gap-3">
          <span className="text-(--learner-muted)">成绩</span>
          {!released ? (
            <Badge variant="secondary">
              {attempt.pendingReview ? "待阅卷" : "待公布"}
            </Badge>
          ) : (
            <span>
              {attempt.score === null
                ? "已阅卷"
                : `${attempt.score} / ${exam.totalScore} 分 · ${attempt.passed ? "已通过" : "未通过"}`}
            </span>
          )}
        </div>
        {released && attempt.passed && (
          <CertificateLink
            source={
              exam.courseId ? "course:" + exam.courseId : "exam:" + exam.id
            }
          />
        )}
        {!released && !!attempt.gradingTotal && (
          <ProgressLine
            done={attempt.graded ?? 0}
            total={attempt.gradingTotal}
            unit="题"
          />
        )}
        {!released && (
          <p className="text-(--learner-muted)">
            {exam.courseId
              ? "阅卷完成后即可查看成绩，系统会自动更新课程完成状态。"
              : attempt.pendingReview
                ? "本次答卷阅完且整场考试结束后公布成绩。"
                : "成绩将在整场考试结束后公布。"}
          </p>
        )}
      </section>
      {released && !exam.courseId && (
        <ExamAnswerResults
          path={`/exams/${exam.id}/attempts/${attempt.id}/results`}
        />
      )}
      <Button
        nativeButton={false}
        variant="outline"
        className="learner-action mt-3 border-(--learner-control-border) px-5 text-(--learner-accent) md:mt-4 md:h-11"
        render={<Link href={back.href} />}
      >
        {back.label}
      </Button>
    </section>
  )
}

type GradedQuestion = {
  position: number
  points: number
  awardedPoints: number
  stem: string
}
type WrittenResults = {
  graded?: {
    blankIds?: string[]
    position: number
    points?: number
    awardedPoints?: number
    stem: string
    correct: boolean | null
    reviewComment: string
    answer: LearnerAnswer | null
    options?: { id: number; content: string }[]
  }[]
  blanks: (GradedQuestion & {
    blankIds: string[]
    answerKey: AnswerKey
    answer: LearnerAnswer | null
  })[]
  essays: (GradedQuestion & {
    answer: LearnerAnswer | null
    reviewComment: string
  })[]
}

function ExamAnswerResults({ path }: { path: string }) {
  const { data, loading, error, reload } = useResource<WrittenResults>(path)
  if (error) return <PortalTaskError error={error} retry={reload} />
  if (loading)
    return (
      <p role="status" className="text-sm">
        正在读取答题记录…
      </p>
    )
  if (data?.graded?.length) {
    const items = data.graded
    const feedback = items.filter((i) => !i.points)
    return (
      <section className="grid w-full gap-4" aria-label="逐题结果">
        <h2 className="font-semibold">逐题结果</h2>
        {feedback.length > 0 && (
          <p className="text-sm text-muted-foreground">
            只判对错 {feedback.length} 题 · 正确{" "}
            {feedback.filter((i) => i.correct === true).length} · 错误{" "}
            {feedback.filter((i) => i.correct === false).length} · 未答{" "}
            {feedback.filter((i) => i.correct == null).length}
          </p>
        )}
        {items.map((item) => (
          <article
            key={item.position}
            className="grid gap-2 border-t pt-3 text-sm"
          >
            <h3 className="font-medium">
              第 {item.position} 题 ·{" "}
              {item.correct === null
                ? "未答"
                : item.correct
                  ? "正确"
                  : item.awardedPoints
                    ? "部分正确"
                    : "错误"}
              {item.points
                ? ` · ${item.awardedPoints} / ${item.points} 分`
                : ""}
            </h3>
            <QuestionHTML html={item.stem} />
            {item.blankIds?.length ? (
              <BlankAnswers
                ids={item.blankIds}
                responses={item.answer?.blanks ?? {}}
                graded={false}
              />
            ) : (
              item.answer && (
                <div className="wrap-anywhere whitespace-pre-wrap">
                  <span className="text-muted-foreground">我的答案　</span>
                  {item.answer.text}
                  {item.options
                    ?.filter((o) => item.answer?.optionIds?.includes(o.id))
                    .map((o) => (
                      <QuestionHTML key={o.id} html={o.content} />
                    ))}
                </div>
              )
            )}
            {item.reviewComment && (
              <p className="rounded-md bg-muted p-3 wrap-anywhere">
                {item.reviewComment}
              </p>
            )}
          </article>
        ))}
      </section>
    )
  }
  if (!data || (!data.blanks.length && !data.essays.length)) return null
  const items = [...data.blanks, ...data.essays].sort(
    (a, b) => a.position - b.position
  )
  return (
    <section className="grid w-full gap-3" aria-label="作答详情">
      <h2 className="font-semibold">作答详情</h2>
      {items.map((item) => (
        <article className="grid gap-2 border-t pt-3" key={item.position}>
          <h3 className="text-sm font-medium">
            第 {item.position} 题 ·{" "}
            {"reviewComment" in item ? "问答题" : "填空题"} ·{" "}
            {item.awardedPoints} / {item.points} 分
          </h3>
          <QuestionHTML html={item.stem} />
          {"reviewComment" in item ? (
            <dl className="grid gap-1 text-sm">
              <dt className="text-muted-foreground">我的答案</dt>
              <dd className="wrap-anywhere whitespace-pre-wrap">
                {item.answer?.text?.trim() ? item.answer.text : "未作答"}
              </dd>
              {item.reviewComment && (
                <>
                  <dt className="mt-2 text-muted-foreground">阅卷评语</dt>
                  <dd className="wrap-anywhere whitespace-pre-wrap">
                    {item.reviewComment}
                  </dd>
                </>
              )}
            </dl>
          ) : (
            <BlankAnswers
              ids={item.blankIds}
              graded={item.blankIds.every(
                (id) => !!item.answerKey.blanks?.[id]?.answer.trim()
              )}
              settings={item.answerKey.blanks}
              responses={item.answer?.blanks ?? {}}
            />
          )}
        </article>
      ))}
    </section>
  )
}
