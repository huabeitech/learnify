"use client"

import { CertificateLink } from "@/features/certificates/records"
import { ProgressLine, useGradingRefresh } from "@/components/grading-progress"
import { useCallback, useEffect } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { TriangleAlert } from "lucide-react"
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb"
import { BlankAnswers } from "@/components/blank-answers"
import { QuestionHTML } from "@/components/question-html"
import type { AnswerKey, LearnerAnswer, Option } from "@/api/questions"
import { PortalLayout } from "../layout"
import { LearnerSection, LearnerStatus } from "../learner-section"
import { ExamHeading, ExamScore } from "./summary"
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
    <PortalTaskAccess
      path={`${path}/attempt${attemptId ? `?attemptId=${encodeURIComponent(attemptId)}` : ""}`}
      label="考试"
    >
      <ExamAttemptContent path={path} attemptId={attemptId} />
    </PortalTaskAccess>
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
  const stage = answering
    ? "答题"
    : submitted
      ? attemptId
        ? "成绩详情"
        : "交卷回执"
      : undefined
  useLearnerPageTitle(data?.title, stage)

  // 交卷后回到学员门户，作答和窗口接管仍使用独立界面。
  if (submitted && data)
    return (
      <PortalLayout variant="tasks">
        <ExamReceipt
          exam={data}
          attempt={submitted}
          fromRecords={Boolean(attemptId)}
        />
      </PortalLayout>
    )

  return (
    <main className="learner-ui flow-root min-h-dvh bg-(--answer-feedback) text-foreground">
      {exam.error ? (
        <div className="mx-auto flex max-w-lg flex-col gap-3">
          <ExamBack />
          <PortalTaskError error={exam.error} retry={exam.reload} />
        </div>
      ) : !data ? (
        <PortalTaskLoading label="考试" />
      ) : answering && data.integrity ? (
        <GuardedExam
          key={active.id}
          id={active.id}
          path={path}
          reload={exam.reload}
        />
      ) : answering ? (
        <ActiveExam
          key={active.id}
          exam={data}
          paper={active}
          path={path}
          reload={exam.reload}
        />
      ) : (
        <EmptyState
          className="mx-auto max-w-lg"
          text={attemptId ? "未找到这次考试记录" : "考试尚未开始"}
          action={
            <Button
              nativeButton={false}
              render={<Link href={`/learn${path}`} />}
            >
              查看考试详情
            </Button>
          }
        />
      )}
    </main>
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
  const source = exam.courseId
    ? {
        href: "/learn/courses/library/" + exam.courseId + "?tab=directory",
        label: "课程目录",
      }
    : fromDetail
      ? { href: `/learn/exams/${exam.id}`, label: "考试详情" }
      : fromRecords
        ? { href: "/learn/user/exam-records", label: "考试记录" }
        : { href: "/learn/exams", label: "考试列表" }
  const forced = attempt.submitType === "forced"
  return (
    <div className="flex flex-col gap-3 md:gap-4">
      <section className="learner-panel flex flex-col gap-4 px-3.5 py-4 wrap-anywhere md:p-5">
        <div className="grid items-center gap-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:gap-8">
          <ExamHeading
            title={exam.title}
            ref={focusTitle}
            status={
              <LearnerStatus
                className="mt-1"
                tone={forced ? "warning" : undefined}
              >
                {forced
                  ? "已强制交卷"
                  : attempt.submitType === "timeout"
                    ? "已自动交卷"
                    : "已交卷"}
              </LearnerStatus>
            }
          >
            <Breadcrumb aria-label="考试导航">
              <BreadcrumbList className="text-[13px]">
                <BreadcrumbItem>
                  <BreadcrumbLink
                    render={<Link href={source.href} />}
                    aria-label={`返回${source.label}`}
                    className="relative rounded-sm text-(--learner-accent) underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring max-md:before:absolute max-md:before:inset-x-0 max-md:before:top-1/2 max-md:before:h-11 max-md:before:-translate-y-1/2"
                  >
                    {source.label}
                  </BreadcrumbLink>
                </BreadcrumbItem>
                <BreadcrumbSeparator />
                <BreadcrumbItem>
                  <BreadcrumbPage className="text-(--learner-muted)">
                    第 {attempt.attemptNo} 次考试
                  </BreadcrumbPage>
                </BreadcrumbItem>
              </BreadcrumbList>
            </Breadcrumb>
          </ExamHeading>
          <section
            aria-label="成绩"
            className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 max-sm:border-t max-sm:border-(--list-line) max-sm:pt-3 sm:flex-col sm:items-end"
          >
            {released ? (
              <ExamScore attempt={attempt} totalScore={exam.totalScore} />
            ) : (
              <LearnerStatus tone="warning">
                {attempt.pendingReview ? "待阅卷" : "待公布"}
              </LearnerStatus>
            )}
            {exam.passScore != null && (
              <p className="text-[13px] text-(--learner-muted) tabular-nums">
                及格分数 {exam.passScore} 分
              </p>
            )}
          </section>
        </div>
        {forced && (
          <div className="flex items-start gap-2 rounded-md bg-(--warning-background) px-3 py-2 text-sm leading-6 text-(--warning-foreground)">
            <TriangleAlert
              className="mt-1 size-4 shrink-0"
              aria-hidden="true"
            />
            <p>
              切屏达到 {exam.integrity?.switching?.limit} 次，已提交{" "}
              {attempt.savedCount ?? 0}{" "}
              道题的答案。仅以已保存的答案计分，本次考试机会已使用。
            </p>
          </div>
        )}
        {released && attempt.passed && (
          <CertificateLink
            source={
              exam.courseId ? "course:" + exam.courseId : "exam:" + exam.id
            }
          />
        )}
        {!released && (
          <div className="grid gap-2 border-t border-(--list-line) pt-4 text-sm">
            {!!attempt.gradingTotal && (
              <ProgressLine
                done={attempt.graded ?? 0}
                total={attempt.gradingTotal}
                unit="题"
              />
            )}
            <p className="text-(--learner-muted)">
              {exam.courseId
                ? "阅卷完成后即可查看成绩，系统会自动更新课程完成状态。"
                : attempt.pendingReview
                  ? "本次答卷阅完且整场考试结束后公布成绩。"
                  : "成绩将在整场考试结束后公布。"}
            </p>
          </div>
        )}
      </section>
      {released && !exam.courseId && (
        <ExamAnswerResults
          path={`/exams/${exam.id}/attempts/${attempt.id}/results`}
        />
      )}
    </div>
  )
}

type QuestionResult = {
  position: number
  points?: number
  awardedPoints?: number
  stem: string
  answer: LearnerAnswer | null
  reviewComment?: string
  blankIds?: string[]
}

type GradedQuestion = QuestionResult & {
  correct: boolean | null
  options?: Option[]
}

type BlankResult = QuestionResult & { blankIds: string[]; answerKey: AnswerKey }

type WrittenResults = {
  graded?: GradedQuestion[]
  blanks: BlankResult[]
  essays: QuestionResult[]
}

function ExamAnswerResults({ path }: { path: string }) {
  const { data, loading, error, reload } = useResource<WrittenResults>(path)
  if (error) return <PortalTaskError error={error} retry={reload} />
  if (loading)
    return (
      <p
        role="status"
        className="learner-panel p-5 text-sm text-(--learner-muted)"
      >
        正在读取答题记录…
      </p>
    )
  if (!data) return null
  // 旧答卷按题型返回，沿用原有的填空答案展示范围。
  const graded = data.graded
  const items = graded?.length
    ? graded
    : [...data.blanks, ...data.essays].sort((a, b) => a.position - b.position)
  const feedback = graded?.filter((item) => !item.points)
  return (
    <LearnerSection
      title={graded?.length ? "逐题结果" : "作答详情"}
      actions={
        items.length > 0 && (
          <span className="text-[13px] text-(--learner-muted)">
            共 {items.length} 题
          </span>
        )
      }
    >
      {!items.length && (
        <p className="py-8 text-center text-sm text-(--learner-muted)">
          暂无可查看的作答详情
        </p>
      )}
      {feedback && feedback.length > 0 && (
        <p className="border-b border-(--list-line) px-3.5 py-3 text-[13px] leading-6 text-(--learner-muted) md:px-5">
          只判对错 {feedback.length} 题 · 正确{" "}
          {feedback.filter((i) => i.correct === true).length} · 错误{" "}
          {feedback.filter((i) => i.correct === false).length} · 未答{" "}
          {feedback.filter((i) => i.correct == null).length}
        </p>
      )}
      <div className="divide-y divide-(--list-line) px-3.5 md:px-5">
        {items.map((item) => (
          <AnswerResult key={item.position} item={item} />
        ))}
      </div>
    </LearnerSection>
  )
}

function QuestionStatus({ item }: { item: GradedQuestion }) {
  if (item.correct === null) return <LearnerStatus>未答</LearnerStatus>
  if (item.correct) return <LearnerStatus tone="success">正确</LearnerStatus>
  if (item.awardedPoints)
    return <LearnerStatus tone="warning">部分正确</LearnerStatus>
  return <LearnerStatus tone="error">错误</LearnerStatus>
}

function AnswerResult({
  item,
}: {
  item: GradedQuestion | BlankResult | QuestionResult
}) {
  const settings =
    !("correct" in item) && "answerKey" in item
      ? item.answerKey.blanks
      : undefined
  const selected =
    "options" in item
      ? item.options?.filter((option) =>
          item.answer?.optionIds?.includes(option.id)
        )
      : undefined
  return (
    <article className="flex min-w-0 flex-col gap-3 py-4 text-sm wrap-anywhere md:py-5">
      <header className="flex flex-wrap items-center gap-x-2.5 gap-y-1">
        <h3 className="font-semibold">第 {item.position} 题</h3>
        {"correct" in item ? (
          <QuestionStatus item={item} />
        ) : (
          <LearnerStatus>{item.blankIds ? "填空题" : "问答题"}</LearnerStatus>
        )}
        {!!item.points && (
          <p className="ml-auto text-(--learner-muted) tabular-nums">
            <span className="font-semibold text-foreground">
              {item.awardedPoints ?? "—"}
            </span>{" "}
            / {item.points} 分
          </p>
        )}
      </header>
      <div className="overflow-x-auto text-[15px] leading-6 whitespace-pre-wrap">
        <QuestionHTML html={item.stem} />
      </div>
      {item.blankIds?.length ? (
        <BlankAnswers
          ids={item.blankIds}
          graded={item.blankIds.every((id) => !!settings?.[id]?.answer.trim())}
          settings={settings}
          responses={item.answer?.blanks ?? {}}
        />
      ) : (
        <div className="flex items-start gap-3 leading-6">
          <span className="shrink-0 text-(--learner-muted)">我的答案</span>
          <div className="min-w-0 space-y-1 overflow-x-auto whitespace-pre-wrap">
            {selected?.length
              ? selected.map((option) => (
                  <QuestionHTML key={option.id} html={option.content} />
                ))
              : item.answer?.text?.trim()
                ? item.answer.text
                : "未作答"}
          </div>
        </div>
      )}
      {item.reviewComment && (
        <div className="rounded-md bg-muted px-3 py-2 leading-6">
          <p className="text-(--learner-muted)">阅卷评语</p>
          <p className="whitespace-pre-wrap">{item.reviewComment}</p>
        </div>
      )}
    </article>
  )
}
