"use client"

import { FavoriteButton } from "../review/actions"
import { notifyLearningChange } from "../use-learning-refresh"
import { MessageDialog } from "@/components/dialog"
import { useEffect, useRef, useState } from "react"
import {
  ArrowLeft,
  BookOpen,
  ChevronRight,
  PencilLine,
  RotateCcw,
} from "lucide-react"
import Link from "next/link"
import { ApiError, errorMessage, request } from "@/api/client"
import { type Detail } from "@/api/practices"
import { useAccount } from "@/components/account-provider"
import { BrandLogo } from "@/components/brand-logo"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import { cn } from "@/lib/utils"
import type { LearnerAnswer } from "@/api/questions"
import type { AnsweringItem } from "../answering/types"
import { learnerDate } from "../task-list"
import { useLearnerPageTitle } from "../use-learner-page-title"
import { AnsweringWorkspace } from "../answering/workspace"
import { LearnerStatus } from "../learner-section"
import {
  practicePreferenceKey,
  readPracticePreferences,
  savePracticePreferences,
  type PracticeMode,
} from "./preferences"
import {
  PracticeAccess,
  PracticeError,
  PracticeLoading,
  progressLabel,
} from "./shared"

type View =
  | { stage: "choose"; detail: Detail }
  | { stage: "session"; detail: Detail; mode: PracticeMode; activeId?: number }
  | { stage: "error"; message: string }

export function PracticeDetailPage({
  id,
  showResult,
}: {
  id: string
  showResult: boolean
}) {
  const { profile } = useAccount()
  const preferenceKey = practicePreferenceKey(
    profile?.id ?? profile?.username,
    id
  )
  return (
    <main className="learner-ui flow-root min-h-dvh text-foreground [background:var(--page-background)]">
      <PracticeAccess
        path={`/learn/practice/${id}${showResult ? "?mode=answer" : ""}`}
      >
        <PracticeSession
          key={`${preferenceKey}-${showResult}`}
          id={id}
          preferenceKey={preferenceKey}
          initialMode={showResult ? "answer" : undefined}
        />
      </PracticeAccess>
    </main>
  )
}

function PracticeSession({
  id,
  preferenceKey,
  initialMode,
}: {
  id: string
  preferenceKey: string
  initialMode?: PracticeMode
}) {
  const path = `/practices/${id}`
  const [view, setView] = useState<View>()
  const [requestedMode, setRequestedMode] = useState<PracticeMode | undefined>(
    initialMode
  )
  const [revision, setRevision] = useState(0)
  const [busy, setBusy] = useState(false)
  const restartTrigger = useRef<HTMLButtonElement>(null)
  const [restartOpen, setRestartOpen] = useState(false)
  const actionPending = useRef(false)
  const modeLabel =
    view?.stage !== "session"
      ? undefined
      : view.mode === "study"
        ? "背题模式"
        : view.detail.canAnswer
          ? "答题模式"
          : "练习回看"
  useLearnerPageTitle(
    view?.stage === "error" ? undefined : view?.detail.title,
    modeLabel
  )

  useEffect(() => {
    const controller = new AbortController()
    const options = { signal: controller.signal, cache: "no-store" } as const

    async function load() {
      try {
        let detail = await request<Detail>(path, options)
        if (controller.signal.aborted) return
        const preferences = readPracticePreferences(preferenceKey)
        const canStudy = detail.allowStudy && detail.canAnswer
        if (
          canStudy &&
          !detail.started &&
          !requestedMode &&
          !preferences.mode
        ) {
          setView({ stage: "choose", detail })
          return
        }

        let mode: PracticeMode = canStudy
          ? (requestedMode ?? preferences.mode ?? "answer")
          : "answer"
        if (mode === "study") {
          try {
            detail = await request<Detail>(`${path}/study`, options)
          } catch (error) {
            if (!(error instanceof ApiError && error.status === 403))
              throw error
            detail = await request<Detail>(path, options)
            mode = "answer"
          }
        }

        if (mode === "answer" && detail.canAnswer && !detail.started) {
          await request(`${path}/start`, { ...options, method: "POST" })
          notifyLearningChange("/practice-records")
          detail = await request<Detail>(path, options)
        }
        if (controller.signal.aborted) return

        const sameRound = (preferences.round ?? 1) === detail.round
        const savedItem =
          mode === "study"
            ? preferences.study
            : sameRound
              ? preferences.answer
              : undefined
        const target = Number(
          new URLSearchParams(window.location.search).get("item")
        )
        const activeId =
          detail.items.find((item) => item.itemId === target)?.itemId ??
          detail.items.find((item) => item.itemId === savedItem)?.itemId ??
          (mode === "answer"
            ? detail.items.find((item) => !item.first)?.itemId
            : undefined) ??
          detail.items[0]?.itemId
        if (detail.canAnswer)
          savePracticePreferences(
            preferenceKey,
            mode === "study"
              ? { mode, study: activeId }
              : { mode, answer: activeId, round: detail.round }
          )
        setView({ stage: "session", detail, mode, activeId })
      } catch (error) {
        if (!controller.signal.aborted) {
          setView({
            stage: "error",
            message: errorMessage(error, "加载练习失败"),
          })
        }
      }
    }
    void load()
    return () => controller.abort()
  }, [path, preferenceKey, requestedMode, revision])

  function openMode(mode: PracticeMode) {
    setView(undefined)
    setRequestedMode(mode)
    setRevision((current) => current + 1)
  }

  function selectItem(itemId: number) {
    if (view?.stage !== "session") return
    if (view.detail.canAnswer) {
      savePracticePreferences(preferenceKey, { [view.mode]: itemId })
    }
    setView((current) =>
      current?.stage === "session" ? { ...current, activeId: itemId } : current
    )
  }

  async function submit(item: AnsweringItem, value: LearnerAnswer) {
    if (view?.stage !== "session") return
    setBusy(true)
    try {
      await request(`${path}/answers`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          itemId: item.id,
          round: view.detail.round,
          attemptNo: (item.answer?.revision ?? 0) + 1,
          answer: value,
        }),
      })
      notifyLearningChange("/practice-records")
      const next = await request<Detail>(path, { cache: "no-store" })
      if (next.round !== view.detail.round) {
        openMode("answer")
        return
      }
      setView((current) =>
        current?.stage === "session" ? { ...current, detail: next } : current
      )
      if (next.completed && !view.detail.completed) {
        toast.add({ title: "本次练习已完成", type: "success" })
      }
      if (next.canAnswer) return answeringItems(next)
    } finally {
      setBusy(false)
    }
  }

  async function restart() {
    if (view?.stage !== "session" || actionPending.current || busy) return
    actionPending.current = true
    setBusy(true)
    try {
      await request(`${path}/rounds`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ round: view.detail.round }),
      })
      savePracticePreferences(preferenceKey, {
        mode: "answer",
        answer: undefined,
      })
      notifyLearningChange("/practice-records")
      setRestartOpen(false)
      openMode("answer")
    } finally {
      actionPending.current = false
      setBusy(false)
    }
  }

  if (!view) return <PracticeLoading />
  if (view.stage === "error") {
    return (
      <PracticeError
        error={view.message}
        retry={() => {
          setView(undefined)
          setRevision((current) => current + 1)
        }}
      />
    )
  }

  const { detail } = view
  const canStudy = detail.allowStudy && detail.canAnswer
  const mode = view.stage === "session" ? view.mode : undefined
  const status = mode === "study" ? "背题模式" : progressLabel(detail)
  const objectiveCount = detail.items.filter(
    (item) => item.first?.correct !== undefined
  ).length
  const readOnly = !detail.canAnswer
  const canRestart = mode === "answer" && detail.started && detail.canAnswer
  const canSwitchMode = Boolean(mode && canStudy)
  const interaction =
    mode === "study"
      ? ({ mode: "study" } as const)
      : readOnly
        ? ({ mode: "review" } as const)
        : ({ mode: "practice", onAnswer: submit } as const)

  const { date, time } = learnerDate(detail.deadlineAt)
  const validity = time ? `${date} ${time} 截止` : date

  return (
    <div>
      {view.stage === "choose" ? (
        <>
          <header className="border-b border-(--learner-border) bg-card">
            <Link
              href="/learn"
              className="portal-container flex h-14 items-center gap-2 font-semibold md:h-[71px]"
            >
              <BrandLogo />
            </Link>
          </header>
          <div className="practice-mode-picker portal-container flex flex-col items-start gap-3 pt-3 md:gap-4 md:pt-7">
            <Button
              variant="ghost"
              nativeButton={false}
              className="px-0 text-(--learner-accent)"
              render={<Link href="/learn/practice" />}
            >
              <ArrowLeft data-icon="inline-start" aria-hidden="true" />{" "}
              返回练习列表
            </Button>
            <h1 className="text-3xl font-semibold wrap-anywhere md:text-[36px]">
              {detail.title}
            </h1>
            <p className="text-sm text-(--learner-muted)">
              共 {detail.count} 题 · {validity}
            </p>
            {detail.description && (
              <p className="text-sm wrap-anywhere whitespace-pre-wrap text-(--learner-muted)">
                {detail.description}
              </p>
            )}
            <section
              className="mt-3 w-full rounded-md border border-(--learner-border) bg-card"
              aria-labelledby="practice-mode-heading"
            >
              <h2
                id="practice-mode-heading"
                className="border-b border-(--learner-border) px-3 py-3 text-base font-semibold md:px-5 md:py-4 md:text-lg"
              >
                选择练习模式
              </h2>
              <div className="divide-y divide-(--learner-border) px-3 md:px-5">
                {(
                  [
                    ["答题模式", "逐题作答，提交后查看答案和解析。", "answer"],
                    ["背题模式", "直接查看题目、正确答案和解析。", "study"],
                  ] as const
                ).map(([label, description, nextMode]) => (
                  <div
                    key={nextMode}
                    className="flex min-h-20 flex-wrap items-center justify-between gap-3 py-3 md:min-h-[106px] md:py-4"
                  >
                    <div>
                      <h3 className="text-lg font-semibold">{label}</h3>
                      <p className="mt-2 text-sm text-(--learner-muted)">
                        {description}
                      </p>
                    </div>
                    <Button
                      variant={nextMode === "answer" ? "default" : "outline"}
                      className={cn(
                        "learner-submit min-w-32 md:min-w-38",
                        nextMode !== "answer" &&
                          "border-(--learner-control-border) text-(--learner-accent)"
                      )}
                      onClick={() => openMode(nextMode)}
                    >
                      进入{label}{" "}
                      <ChevronRight aria-hidden="true" data-icon="inline-end" />
                    </Button>
                  </div>
                ))}
              </div>
            </section>
          </div>
        </>
      ) : (
        <>
          <header className="portal-container relative space-y-3 pt-3 md:pt-4 min-[68rem]:-mb-4 min-[68rem]:pt-5">
            <div className="learner-panel flex flex-wrap items-center justify-between gap-x-4 gap-y-2 p-3 md:flex-nowrap md:px-[15px] md:py-4 min-[68rem]:pr-[23px] min-[68rem]:pl-[29px]">
              <div className="min-w-0 text-lg leading-8 wrap-anywhere md:text-xl md:leading-[34px]">
                <h1 className="inline font-semibold">{detail.title}</h1>
                {readOnly && (
                  <LearnerStatus className="ml-2.5 align-middle">
                    {modeLabel}
                  </LearnerStatus>
                )}
              </div>
              {(canSwitchMode || canRestart) && (
                <div className="flex shrink-0 items-center gap-2">
                  {canSwitchMode && (
                    <Button
                      variant="outline"
                      className="learner-action text-(--learner-accent)"
                      disabled={busy}
                      onClick={() =>
                        openMode(mode === "study" ? "answer" : "study")
                      }
                    >
                      {mode === "study" ? (
                        <PencilLine aria-hidden="true" />
                      ) : (
                        <BookOpen aria-hidden="true" />
                      )}
                      {mode === "study" ? "切换到答题模式" : "切换到背题模式"}
                    </Button>
                  )}
                  {canRestart && (
                    <Button
                      ref={restartTrigger}
                      variant="outline"
                      className="learner-action"
                      disabled={busy}
                      onClick={() => setRestartOpen(true)}
                    >
                      <RotateCcw aria-hidden="true" />
                      {detail.completed ? "再练一次" : "重新开始"}
                    </Button>
                  )}
                </div>
              )}
            </div>
            {readOnly && (
              <Alert>
                <AlertDescription>
                  练习已截止或你已不在参与范围内，仅可回看已提交的题目。
                </AlertDescription>
              </Alert>
            )}
          </header>
          <AnsweringWorkspace
            key={`${interaction.mode}-${detail.round}`}
            items={answeringItems(detail)}
            questionAction={({ id }) => {
              const item = detail.items.find((q) => q.itemId === id)!
              return (
                <FavoriteButton
                  key={id}
                  item={item}
                  onChange={(favorite) => {
                    setView((current) =>
                      current?.stage === "session"
                        ? {
                            ...current,
                            detail: {
                              ...current.detail,
                              items: current.detail.items.map((q) =>
                                q.itemId === id ? { ...q, favorite } : q
                              ),
                            },
                          }
                        : current
                    )
                  }}
                />
              )
            }}
            activeId={view.activeId}
            onSelect={selectItem}
            answered={detail.answered}
            total={detail.count}
            status={status}
            busy={busy}
            summary={
              mode !== "study" &&
              detail.completed && (
                <p className="text-[13px]">
                  {objectiveCount ? (
                    <>
                      本轮首次答对 <strong>{detail.correct}</strong> /{" "}
                      {objectiveCount} 道可判分题
                    </>
                  ) : (
                    "本轮首次正确率 —"
                  )}
                </p>
              )
            }
            {...interaction}
          />
        </>
      )}
      {restartOpen && (
        <MessageDialog
          type="danger"
          finalFocus={restartTrigger}
          title={detail.completed ? "再练一次？" : "重新开始练习？"}
          content={
            detail.completed
              ? `开始第 ${detail.round + 1} 轮后，将清除本轮答案，无法再回看本轮解析。首次完成记录会保留。`
              : "当前作答将被清除，新一轮将从第 1 题开始。"
          }
          confirmText={detail.completed ? "开始新一轮" : "重新开始"}
          loadingText="正在开始…"
          busy={busy}
          onCancel={() => setRestartOpen(false)}
          onConfirm={restart}
        />
      )}
    </div>
  )
}

function answeringItems(detail: Detail): AnsweringItem[] {
  return detail.items.map(({ itemId, first, latest, ...question }) => ({
    id: itemId,
    question,
    answer: latest && {
      ...latest.answer,
      correct: latest.correct,
      revision: latest.attemptNo,
    },
    canRetry: detail.completed && first?.correct === false,
  }))
}
