import { useExamWindow } from "./use-exam-window"
import { WatermarkContext } from "@/components/watermark"
import { MessageDialog } from "@/components/dialog"
import { useEffect, useRef, useState } from "react"
import { ApiError, errorMessage } from "@/api/client"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { AnsweringWorkspace } from "../answering/workspace"
import type { LearnerAnswer } from "@/api/questions"
import { answerProgress } from "../answering/types"
import type { AnsweringItem } from "../answering/types"
import {
  saveExamAnswer,
  saveExamCurrentQuestion,
  submitExam,
  type LearnerExamDetail,
  type ExamPaper,
} from "./api"

export function ActiveExam({
  exam,
  paper,
  path,
  reload,
  windowKey = "",
}: {
  windowKey?: string
  exam: LearnerExamDetail
  paper: ExamPaper
  path: string
  reload: () => void
}) {
  const [items, setItems] = useState<AnsweringItem[]>(() =>
    paper.items.map((item) => ({
      id: item.id,
      points: item.points,
      question: {
        kind: item.kind,
        blankIds: item.blankIds,
        stem: item.stem,
        options: item.options,
      },
      answer: {
        ...item.answer,
        revision: item.revision,
      },
    }))
  )
  const [activeId, setActiveId] = useState(
    () =>
      (
        items.find((item) => item.id === paper.currentPaperItemId) ??
        items.find((item) => answerProgress(item) !== "已答") ??
        items[0]
      )?.id
  )
  const [saving, setSaving] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [confirm, setConfirm] = useState(false)
  const [submitError, setSubmitError] = useState("")
  const [positionSaveFailed, setPositionSaveFailed] = useState(false)
  const [stale, setStale] = useState(false)
  const [remaining, setRemaining] = useState(() =>
    Math.max(
      0,
      Math.ceil(
        (Date.parse(paper.deadlineAt) - Date.parse(paper.serverNow)) / 1000
      )
    )
  )
  const pending = useRef(false)
  const positionSave = useRef<{ saving: boolean; nextId?: number }>({
    saving: false,
  })
  const submitTrigger = useRef<HTMLButtonElement>(null)
  const answered = items.filter(
    (item) => answerProgress(item) === "已答"
  ).length
  const attemptPath = `${path}/attempts/${paper.id}`

  useEffect(() => {
    const queue = positionSave.current
    return () => {
      queue.nextId = undefined
    }
  }, [])

  useEffect(() => {
    const duration = Date.parse(paper.deadlineAt) - Date.parse(paper.serverNow)
    const endsAt = performance.now() + duration
    function update() {
      const seconds = Math.max(
        0,
        Math.ceil((endsAt - performance.now()) / 1000)
      )
      setRemaining(seconds)
      if (seconds === 0) {
        window.clearInterval(timer)
        reload()
      }
    }
    const timer = window.setInterval(update, 250)
    update()
    return () => window.clearInterval(timer)
  }, [paper.deadlineAt, paper.serverNow, reload])

  const switching = exam.integrity?.switching ?? null
  const guard = useExamWindow(
    attemptPath,
    windowKey,
    switching,
    exam.attempts.find((a) => a.id === paper.id)?.leaveCount ?? 0,
    items.findIndex((i) => i.id === activeId) + 1,
    reload
  )
  const atLimit = switching && guard.count >= switching.limit
  const examInProgress = remaining > 0 && !guard.revoked
  useEffect(() => {
    if (!examInProgress) return

    const confirmLeaving = (event: BeforeUnloadEvent) => {
      event.preventDefault()
      event.returnValue = true
    }

    window.addEventListener("beforeunload", confirmLeaving)
    return () => window.removeEventListener("beforeunload", confirmLeaving)
  }, [examInProgress])

  async function savePosition(itemId: number) {
    const queue = positionSave.current
    queue.nextId = itemId
    setPositionSaveFailed(false)
    if (queue.saving) return

    queue.saving = true
    while (queue.nextId !== undefined) {
      const nextId = queue.nextId
      queue.nextId = undefined
      try {
        await saveExamCurrentQuestion(attemptPath, nextId, windowKey)
      } catch {
        if (queue.nextId === undefined) setPositionSaveFailed(true)
      }
    }
    queue.saving = false
  }

  async function save(item: AnsweringItem, value: LearnerAnswer) {
    if (guard.blocked || guard.revoked || pending.current || remaining === 0)
      throw new Error("考试状态正在更新")
    pending.current = true
    setSaving(true)
    try {
      const answer = await saveExamAnswer(
        attemptPath,
        item.id,
        {
          answer: value,
          revision: item.answer?.revision ?? 0,
        },
        windowKey
      )
      if (answer === null) {
        reload()
        return
      }
      setItems((current) =>
        current.map((entry) =>
          entry.id === item.id
            ? {
                ...entry,
                answer: { ...answer.answer, revision: answer.revision },
              }
            : entry
        )
      )
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) setStale(true)
      throw error
    } finally {
      pending.current = false
      setSaving(false)
    }
  }

  async function submit() {
    if (guard.blocked || guard.revoked || pending.current || remaining === 0)
      return
    pending.current = true
    setSubmitting(true)
    setSubmitError("")
    try {
      await submitExam(attemptPath, windowKey)
      reload()
    } catch (error) {
      setSubmitError(errorMessage(error, "交卷失败，请重试"))
    } finally {
      pending.current = false
      setSubmitting(false)
    }
  }

  if (guard.revoked)
    return (
      <section className="mx-auto mt-[15vh] grid w-[calc(100%-2rem)] max-w-md gap-3 rounded-md border bg-card p-6">
        <h1 className="text-lg font-semibold">已在其他窗口继续考试</h1>
        <p className="text-sm text-muted-foreground">
          本窗口已停止作答，请返回接管考试的窗口。
        </p>
      </section>
    )
  return (
    <WatermarkContext value={paper.watermark}>
      <div className="flex flex-col gap-3">
        {guard.notice && !guard.blocked && !atLimit && (
          <div className="container mx-auto px-3 pt-3 md:px-4">
            <Alert className="border-transparent bg-(--warning-background) text-(--warning-foreground)">
              <AlertDescription className="flex flex-wrap items-center justify-between gap-2 text-inherit">
                <span>{guard.notice}</span>
                <Button variant="outline" onClick={guard.dismiss}>
                  我知道了
                </Button>
              </AlertDescription>
            </Alert>
          </div>
        )}
        {guard.failed && !guard.blocked && (
          <div className="container mx-auto px-3 pt-3 md:px-4">
            <Alert>
              <AlertDescription className="flex flex-wrap items-center justify-between gap-2">
                暂时无法核对考试状态，计时仍在继续。
                <Button variant="outline" onClick={guard.retry}>
                  重试
                </Button>
              </AlertDescription>
            </Alert>
          </div>
        )}
        {stale && (
          <div className="container mx-auto px-3 md:px-4">
            <Alert variant="destructive">
              <AlertDescription className="flex flex-wrap items-center justify-between gap-2">
                答案已在其他页面更新，请重新加载已保存的答卷。
                <Button variant="outline" onClick={reload}>
                  重新加载
                </Button>
              </AlertDescription>
            </Alert>
          </div>
        )}
        {positionSaveFailed &&
          !stale &&
          remaining > 0 &&
          activeId !== undefined && (
            <div className="container mx-auto px-3 md:px-4">
              <Alert>
                <AlertDescription className="flex flex-wrap items-center justify-between gap-2">
                  当前题目位置未保存，刷新后可能返回上次保存的位置。
                  <Button
                    variant="outline"
                    onClick={() => void savePosition(activeId)}
                  >
                    重试保存位置
                  </Button>
                </AlertDescription>
              </Alert>
            </div>
          )}
        <div inert={guard.blocked}>
          <AnsweringWorkspace
            mode="exam"
            readOnly={guard.blocked || stale || submitting || remaining === 0}
            items={items}
            activeId={activeId}
            onSelect={(itemId) => {
              setActiveId(itemId)
              void savePosition(itemId)
            }}
            answered={answered}
            total={items.length}
            busy={saving || submitting || stale || remaining === 0}
            onAnswer={save}
            title={
              <div className="flex min-w-0 flex-col gap-1">
                <h1 className="text-[19px] leading-snug font-semibold wrap-anywhere lg:text-[22px]">
                  {exam.title}
                </h1>
                <p className="text-[13px] text-(--learner-muted)">
                  第 {paper.attemptNo} 次考试
                  {switching && ` · 已计切屏 ${guard.count} 次`}
                </p>
              </div>
            }
            timer={<ExamTimer seconds={remaining} />}
            submit={(drafts, hasFailedDrafts) => (
              <div className="flex items-center gap-2">
                {hasFailedDrafts && (
                  <span
                    className="text-xs text-muted-foreground lg:text-sm"
                    role="status"
                  >
                    有答案待保存
                  </span>
                )}
                <Button
                  className="h-11 min-w-[115px] lg:w-30"
                  disabled={
                    drafts > 0 ||
                    saving ||
                    submitting ||
                    stale ||
                    remaining === 0
                  }
                  onClick={(event) => {
                    submitTrigger.current = event.currentTarget
                    setSubmitError("")
                    setConfirm(true)
                  }}
                >
                  交卷
                </Button>
              </div>
            )}
          />
        </div>
        {guard.blocked && (
          <MessageDialog
            alert
            title="正在核对考试状态"
            content="可能已达到强制交卷次数。核对期间暂停作答，计时仍在继续。"
            confirmText="重试核对"
            onConfirm={guard.retry}
            onCancel={guard.retry}
          />
        )}
        {guard.notice && atLimit && !guard.blocked && (
          <MessageDialog
            alert
            title="切屏提醒"
            type="warning"
            content={guard.notice}
            confirmText="我知道了"
            onConfirm={guard.dismiss}
            onCancel={guard.dismiss}
          />
        )}
        {confirm && !(atLimit && guard.notice) && !guard.blocked && (
          <MessageDialog
            title="确认交卷？"
            type={answered < items.length ? "warning" : "info"}
            content={`${answered < items.length ? `还有 ${items.length - answered} 道题未作答。` : ""}交卷后无法修改答案。`}
            cancelText="继续答题"
            confirmText="确认交卷"
            loadingText="正在交卷…"
            busy={submitting}
            disabled={remaining === 0}
            error={submitError}
            finalFocus={submitTrigger}
            onCancel={() => setConfirm(false)}
            onConfirm={submit}
          />
        )}
      </div>
    </WatermarkContext>
  )
}

function ExamTimer({ seconds }: { seconds: number }) {
  const parts = [Math.floor(seconds / 60) % 60, seconds % 60]
  if (seconds >= 3600) parts.unshift(Math.floor(seconds / 3600))
  const time = parts.map((part) => String(part).padStart(2, "0")).join(":")
  return (
    <div
      role="timer"
      className={cn(
        "ml-auto flex min-h-11 w-[163px] shrink-0 items-center justify-between gap-3 rounded-md bg-(--learner-tint) px-3 text-(--learner-accent) lg:w-[175px]",
        seconds <= 60 && "bg-destructive/10 text-destructive"
      )}
    >
      <span className="text-[13px] font-medium">剩余时间</span>
      <span className="font-mono text-[23px] leading-none font-semibold tabular-nums">
        {time}
      </span>
    </div>
  )
}
