"use client"

import { useState } from "react"
import Link from "next/link"
import { ClipboardCheck, Lock } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ProjectDialog } from "@/components/project-dialog"
import { errorMessage } from "@/api/client"
import { startExam, formatExamMinutes } from "@/features/portal/exams/api"
import {
  examWindowBlocked,
  openExamWindow,
} from "@/features/portal/exams/exam-window"
import type { FinalExam } from "./api"
import { finalStates } from "./LearningProgress"

function facts(exam: FinalExam) {
  return `满分 ${exam.totalScore} 分 · ${exam.passScore} 分及格 · ${formatExamMinutes(exam.durationSeconds)} 分钟 · ${exam.maxAttempts ? "剩余 " + Math.max(0, exam.maxAttempts - exam.attempts) + " 次" : "不限次数"}`
}
export function FinalExamAction({
  exam,
  outline = false,
}: {
  exam: FinalExam
  outline?: boolean
}) {
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const path = "/exams/" + exam.id
  const resume = exam.state === "in_progress"
  const action = resume
    ? "继续考核"
    : exam.state === "failed"
      ? "重新考核"
      : "开始考核"
  const variant = outline ? "outline" : "default"
  if (exam.state === "locked")
    return (
      <span className="flex items-center gap-1 text-xs text-muted-foreground">
        <Lock className="size-4" />
        未解锁
      </span>
    )
  if (
    exam.state === "passed" ||
    exam.state === "grading" ||
    exam.state === "exhausted"
  ) {
    return (
      <Button
        className="learner-submit h-9"
        variant={variant}
        nativeButton={false}
        render={<Link href="/learn/user/exam-records?source=course" />}
      >
        查看考核记录
      </Button>
    )
  }
  async function launch() {
    if (busy) return
    const popup = openExamWindow()
    if (!popup) {
      setError(examWindowBlocked)
      return
    }
    setBusy(true)
    setError("")
    try {
      if (!resume) await startExam(path, exam.attempts + 1)
      popup.location.replace(
        "/learn" +
          path +
          "/attempt" +
          (exam.activeId ? "?attemptId=" + exam.activeId : "")
      )
      setOpen(false)
    } catch (e) {
      popup.close()
      setError(errorMessage(e, "开考失败，请刷新后重试"))
    } finally {
      setBusy(false)
    }
  }
  return (
    <>
      <Button
        className="learner-submit h-9 gap-2"
        variant={variant}
        onClick={() => {
          setError("")
          setOpen(true)
        }}
      >
        <ClipboardCheck />
        {action}
      </Button>
      {open && (
        <ProjectDialog
          open
          title={action}
          onOpenChange={(v) => {
            if (!busy) setOpen(v)
          }}
          footerClassName="flex-row justify-end"
          footer={
            <>
              <Button
                variant="outline"
                disabled={busy}
                onClick={() => setOpen(false)}
              >
                取消
              </Button>
              <Button disabled={busy} onClick={launch}>
                {busy ? "正在打开…" : resume ? "继续作答" : "确认开始"}
              </Button>
            </>
          }
        >
          <div className="grid gap-3 text-sm">
            <p className="font-medium">{facts(exam)}</p>
            <p className="text-muted-foreground">
              {resume
                ? "将恢复上次保存的答案，计时不会重置。"
                : "确认后开始计时，关闭页面不会暂停计时。时间到后将自动交卷。"}
            </p>
            {error && (
              <p role="alert" className="text-destructive">
                {error}
              </p>
            )}
          </div>
        </ProjectDialog>
      )}
    </>
  )
}

export function FinalExamRow({
  exam,
  review,
}: {
  exam: FinalExam
  review: () => void
}) {
  return (
    <div className="mx-4 flex flex-wrap items-center justify-between gap-4 border-t py-5 md:mx-8">
      <div className="flex min-w-0 items-start gap-3 md:gap-4">
        <span className="grid size-8 shrink-0 place-items-center rounded-md bg-primary/10 text-primary md:size-10">
          <ClipboardCheck className="size-5" />
        </span>
        <div className="grid gap-1.5 text-sm">
          <div className="flex flex-wrap items-center gap-2">
            <strong className="font-medium md:text-base">结业考核</strong>
            {exam.state !== "locked" && (
              <span
                className={
                  exam.state === "passed"
                    ? "text-xs text-success"
                    : "text-xs text-primary"
                }
              >
                {finalStates[exam.state]}
                {exam.score != null ? " · 最高 " + exam.score + " 分" : ""}
              </span>
            )}
          </div>
          <p className="text-xs leading-5 text-muted-foreground">
            {facts(exam)}
          </p>
          {exam.state === "locked" && (
            <p className="text-xs text-muted-foreground">完成全部章节后解锁</p>
          )}
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-3 max-md:ml-11">
        {exam.state !== "locked" && exam.state !== "passed" && (
          <Button
            className="learner-submit h-9"
            variant="ghost"
            onClick={review}
          >
            复习课程
          </Button>
        )}
        <FinalExamAction exam={exam} outline />
      </div>
    </div>
  )
}
