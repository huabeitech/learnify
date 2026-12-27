import { hasObjectiveKey, type LearnerAnswer } from "@/api/questions"
import { Textarea } from "@/components/ui/textarea"
import { TextAnswerForm } from "./text-answer-form"
import { BlankQuestion } from "./blank-question"
import { BlankAnswers } from "@/components/blank-answers"
import { Watermark } from "@/components/watermark"
import { QuestionHTML } from "@/components/question-html"
import { useEffect, useId, useRef, useState, type ReactNode } from "react"
import { List } from "lucide-react"
import { EmptyState } from "@/components/empty-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { cn } from "@/lib/utils"
import { QuestionKind, QuestionKindLabels } from "@/src/generated/enums"
import { AnswerCard } from "./answer-card"
import { QuestionAnswer } from "./question-answer"
import type { AnsweringItem } from "./types"

type AnswerDraft = LearnerAnswer

type SaveAnswer = (
  item: AnsweringItem,
  answer: LearnerAnswer
) => Promise<AnsweringItem[] | void>

type AnsweringWorkspaceProps = {
  items: AnsweringItem[]
  activeId?: number
  onSelect: (id: number) => void
  answered: number
  total: number
  busy?: boolean
  status?: string
  summary?: ReactNode
  questionAction?: (item: AnsweringItem) => ReactNode
  feedbackAction?: (item: AnsweringItem) => ReactNode
} & (
  | {
      mode: "exam"
      readOnly?: boolean
      title: ReactNode
      timer: ReactNode
      submit: (hasDrafts: boolean) => ReactNode
      onAnswer: SaveAnswer
    }
  | { mode: "practice"; onAnswer: SaveAnswer }
  | { mode: "study" | "review"; onAnswer?: never }
)

export function AnsweringWorkspace(props: AnsweringWorkspaceProps) {
  const {
    items,
    activeId,
    onSelect,
    answered,
    total,
    mode,
    busy = false,
    status,
    summary,
  } = props
  const exam = props.mode === "exam" ? props : undefined
  const [drafts, setDrafts] = useState<Record<number, AnswerDraft>>({})
  const [failedDrafts, setFailedDrafts] = useState(() => new Set<number>())
  const [retryItems, setRetryItems] = useState<Record<number, boolean>>({})
  const [cardOpen, setCardOpen] = useState(false)
  const formId = useId()
  const heading = useRef<HTMLDivElement>(null)
  const feedback = useRef<HTMLDivElement>(null)
  const focusHeading = useRef(false)
  const focusAfterSheet = useRef(false)
  const focusFeedback = useRef(false)

  const activeIndex = items.findIndex((item) => item.id === activeId)
  const index = Math.max(activeIndex, 0)
  const item = items[index]
  const draft = item ? drafts[item.id] : undefined
  const essay = item?.question.kind === QuestionKind.Essay
  const essayValue = draft?.text ?? item?.answer?.text ?? ""
  const currentSaveFailed = !!item && failedDrafts.has(item.id)
  const savingText =
    !!exam &&
    !currentSaveFailed &&
    (draft?.text !== undefined || draft?.blanks !== undefined)
  const navigationDisabled = busy || savingText
  const studying = mode === "study"
  const cardTitle = studying ? "题号" : "答题卡"
  const retrying = Boolean(item && retryItems[item.id])
  const showResult = Boolean(
    item && !retrying && item.answer && !studying && mode !== "exam"
  )
  const showAnswers = studying || showResult
  const locked =
    !props.onAnswer ||
    (mode === "practice" && Boolean(item?.answer) && !retrying)
  const keyed = !!item && hasObjectiveKey(item.question)
  const correctOptions = item?.question.answerKey?.optionIds ?? []

  useEffect(() => {
    if (focusHeading.current && !cardOpen) {
      heading.current?.focus()
      focusHeading.current = false
    }
  }, [activeId, cardOpen])

  useEffect(() => {
    if (focusFeedback.current && showResult) {
      feedback.current?.focus()
      focusFeedback.current = false
    }
  }, [showResult, item?.answer])

  function select(id: number) {
    if (id !== item?.id) {
      if (cardOpen) focusAfterSheet.current = true
      else focusHeading.current = true
      onSelect(id)
    }
    setCardOpen(false)
  }

  function clearSaveError(id: number) {
    if (!failedDrafts.has(id)) return
    setFailedDrafts((failed) => {
      const next = new Set(failed)
      next.delete(id)
      return next
    })
  }

  function saveDraft(id: number, draft: AnswerDraft) {
    setDrafts((current) => ({ ...current, [id]: draft }))
    clearSaveError(id)
  }

  async function saveAnswer(current: AnsweringItem, answer: LearnerAnswer) {
    if (!props.onAnswer) return
    clearSaveError(current.id)
    let updatedItems
    try {
      updatedItems = await props.onAnswer(current, answer)
    } catch (error) {
      if (exam) setFailedDrafts((failed) => new Set(failed).add(current.id))
      throw error
    }
    setDrafts((drafts) => {
      // An autosave can finish after the learner has already typed more.
      const draft = drafts[current.id]
      if (draft?.blanks !== answer.blanks || draft?.text !== answer.text)
        return drafts
      const next = { ...drafts }
      delete next[current.id]
      return next
    })
    if (retryItems[current.id]) {
      setRetryItems((items) => ({ ...items, [current.id]: false }))
    }
    if (mode === "practice") {
      const next = updatedItems && nextUnansweredItem(updatedItems, current.id)
      if (next) select(next.id)
      else focusFeedback.current = true
    }
  }

  const firstFailedIndex = failedDrafts.size
    ? items.findIndex((entry) => failedDrafts.has(entry.id))
    : -1
  const submit = exam && (
    <div className="flex items-center gap-2">
      {firstFailedIndex >= 0 && firstFailedIndex !== index && (
        <Button
          variant="link"
          className="h-11 gap-0 px-0 text-xs text-(--learner-accent) min-[68rem]:text-sm"
          disabled={navigationDisabled}
          onClick={() => select(items[firstFailedIndex].id)}
        >
          第 {firstFailedIndex + 1} 题未保存
          <span className="hidden min-[68rem]:inline">，返回重试</span>
        </Button>
      )}
      {exam.submit(Object.keys(drafts).length > 0)}
    </div>
  )
  const cardProps = {
    items,
    activeId: item?.id,
    onSelect: select,
    answered,
    total,
    mode,
    busy: navigationDisabled,
    summary,
  }

  return (
    <div className="pb-[calc(5.5rem+env(safe-area-inset-bottom))] min-[68rem]:pb-0">
      {exam && (
        <AnsweringHeader
          detail={exam.title}
          tool={exam.timer}
          action={submit}
        />
      )}
      <div className="portal-container grid items-start gap-6 pt-3 md:pt-4 min-[68rem]:grid-cols-[minmax(0,1fr)_312px] min-[68rem]:pt-[35px]">
        <section
          className="learner-panel relative flex min-w-0 flex-col gap-3 px-3 py-3 md:gap-5 md:px-[15px] md:pt-4 md:pb-5 min-[68rem]:px-[29px] min-[68rem]:pt-3.5 min-[68rem]:pb-8"
          aria-label={studying ? "背题区域" : "答题区域"}
        >
          {exam && <Watermark />}
          {item ? (
            <>
              <div
                ref={heading}
                tabIndex={-1}
                className="flex scroll-mt-6 flex-col gap-4 text-base leading-[1.65] font-normal md:gap-6"
              >
                <h2 className="flex flex-wrap items-center justify-between gap-2 text-sm font-medium">
                  <span className="text-(--learner-accent)">
                    第 {index + 1} 题 / 共 {items.length} 题
                  </span>
                  <span className="flex flex-wrap items-center gap-2">
                    <Badge
                      variant="secondary"
                      className="min-h-6 px-2.5 text-(--learner-muted)"
                    >
                      {QuestionKindLabels[item.question.kind]}题
                      {exam &&
                        item.points !== undefined &&
                        ` · ${item.points} 分`}
                    </Badge>
                    {props.questionAction?.(item)}
                  </span>
                </h2>
                {!item.question.blankIds?.length && (
                  <div className="wrap-anywhere whitespace-pre-wrap">
                    <QuestionHTML html={item.question.stem} />
                  </div>
                )}
              </div>
              {essay ? (
                !studying && (
                  <TextAnswerForm
                    key={item.id}
                    formId={formId}
                    exam={!!exam}
                    busy={busy}
                    dirty={draft?.text !== undefined}
                    failed={currentSaveFailed}
                    readOnly={locked || !!exam?.readOnly}
                    value={essayValue}
                    hasAnswer={Boolean(essayValue.trim())}
                    requiredMessage="请填写答案后提交"
                    progress={`${Array.from(essayValue).length} 字`}
                    onSave={() => saveAnswer(item, { text: essayValue })}
                  >
                    <label
                      htmlFor={formId + "-essay"}
                      className="mb-2 block text-sm font-medium"
                    >
                      我的作答
                    </label>
                    <Textarea
                      id={formId + "-essay"}
                      rows={7}
                      className="min-h-40 text-base leading-7"
                      value={essayValue}
                      readOnly={locked || !!exam?.readOnly || (!exam && busy)}
                      onChange={(event) => {
                        saveDraft(item.id, {
                          text: event.target.value,
                        })
                      }}
                    />
                  </TextAnswerForm>
                )
              ) : item.question.blankIds?.length ? (
                <BlankQuestion
                  key={`${item.id}-${retrying}`}
                  formId={formId}
                  ids={item.question.blankIds}
                  html={item.question.stem}
                  exam={!!exam}
                  busy={busy}
                  dirty={draft?.blanks !== undefined}
                  failed={currentSaveFailed}
                  readOnly={locked || !!exam?.readOnly || (!exam && busy)}
                  value={
                    draft?.blanks ??
                    (retrying || studying ? {} : (item.answer?.blanks ?? {}))
                  }
                  onChange={(blankResponses) =>
                    saveDraft(item.id, { blanks: blankResponses })
                  }
                  onSave={() =>
                    saveAnswer(item, { blanks: draft?.blanks ?? {} })
                  }
                />
              ) : (
                <QuestionAnswer
                  key={
                    exam
                      ? item.id
                      : `${item.id}-${item.answer?.revision ?? 0}-${retrying}`
                  }
                  formId={formId}
                  item={item}
                  mode={mode}
                  locked={locked}
                  showAnswers={
                    showAnswers &&
                    keyed &&
                    (studying || item.answer?.correct !== undefined)
                  }
                  initial={
                    studying
                      ? correctOptions
                      : (draft?.optionIds ??
                        (retrying ? [] : (item.answer?.optionIds ?? [])))
                  }
                  busy={busy}
                  failedDraft={currentSaveFailed}
                  onDraft={(selected) =>
                    saveDraft(item.id, { optionIds: selected })
                  }
                  onAnswer={(selected) =>
                    saveAnswer(item, { optionIds: selected })
                  }
                />
              )}
              {showAnswers ? (
                <div
                  ref={feedback}
                  tabIndex={-1}
                  className="flex flex-col gap-3 rounded-md bg-(--answer-feedback) p-4"
                  aria-live="polite"
                >
                  <h3
                    className={cn(
                      "text-sm font-semibold",
                      showResult &&
                        item.answer?.correct !== undefined &&
                        (item.answer.correct
                          ? "text-success"
                          : "text-answer-incorrect")
                    )}
                  >
                    {feedbackTitle(item, studying, keyed)}
                  </h3>
                  {essay && item.question.answerKey?.reference && (
                    <QuestionHTML html={item.question.answerKey?.reference} />
                  )}
                  <BlankAnswers
                    ids={item.question.blankIds}
                    graded={keyed && item.answer?.correct !== undefined}
                    settings={item.question.answerKey?.blanks}
                    responses={
                      studying ? undefined : (item.answer?.blanks ?? {})
                    }
                  />
                  {item.question.explanation ? (
                    <div className="text-sm leading-6 wrap-anywhere whitespace-pre-wrap text-foreground">
                      {(essay || !keyed) && (
                        <h4 className="font-semibold">解析</h4>
                      )}
                      <QuestionHTML html={item.question.explanation} />
                    </div>
                  ) : (
                    keyed &&
                    !item.question.blankIds?.length && (
                      <p className="text-sm text-(--learner-muted)">
                        正确答案 {answerLetters(item, correctOptions)}
                      </p>
                    )
                  )}
                  {props.feedbackAction?.(item)}
                </div>
              ) : null}
              <Separator className="bg-(--learner-border)" />
              <div className="flex flex-wrap items-center justify-between gap-2">
                <Button
                  className="learner-submit min-w-22 border-(--learner-control-border) text-(--learner-accent) md:h-11 md:min-w-28"
                  variant="outline"
                  disabled={navigationDisabled || index === 0}
                  onClick={() => select(items[index - 1].id)}
                >
                  上一题
                </Button>
                <div className="ml-auto flex items-center gap-2">
                  {showAnswers && mode === "practice" && item.canRetry && (
                    <Button
                      className="learner-submit md:h-11"
                      variant="outline"
                      disabled={busy}
                      onClick={() => {
                        setRetryItems((current) => ({
                          ...current,
                          [item.id]: true,
                        }))
                        if (!item.question.blankIds?.length)
                          saveDraft(item.id, { optionIds: [] })
                        heading.current?.focus()
                      }}
                    >
                      重练本题
                    </Button>
                  )}
                  {mode === "practice" && !locked ? (
                    <Button
                      type="submit"
                      form={formId}
                      className="learner-submit min-w-26 md:h-11 md:min-w-31"
                      disabled={busy}
                    >
                      {busy ? "正在提交…" : "提交答案"}
                    </Button>
                  ) : (
                    <Button
                      className={cn(
                        "learner-submit min-w-26 md:h-11 md:min-w-31",
                        exam &&
                          "border-(--learner-control-border) text-(--learner-accent)"
                      )}
                      variant={exam ? "outline" : "default"}
                      disabled={navigationDisabled || index >= items.length - 1}
                      onClick={() => select(items[index + 1].id)}
                    >
                      下一题
                    </Button>
                  )}
                </div>
              </div>
            </>
          ) : (
            <EmptyState
              text={mode === "review" ? "暂无可回看的答题记录" : "暂无题目"}
            />
          )}
        </section>
        {items.length > 0 && (
          <aside
            aria-label={cardTitle}
            className="learner-panel hidden min-w-0 px-[23px] py-[17px] min-[68rem]:sticky min-[68rem]:top-6 min-[68rem]:block min-[68rem]:min-h-[315px]"
          >
            <AnswerCard {...cardProps} />
          </aside>
        )}
      </div>
      {items.length > 0 && (
        <Sheet open={cardOpen} onOpenChange={setCardOpen}>
          <div className="fixed inset-x-0 bottom-0 z-20 border-t border-(--learner-border) bg-card pt-2 pb-[calc(0.5rem+env(safe-area-inset-bottom))] md:pt-3.5 md:pb-[calc(1rem+env(safe-area-inset-bottom))] min-[68rem]:hidden">
            <div className="portal-container flex min-h-12 items-center justify-between gap-3">
              <SheetTrigger
                render={
                  <Button
                    variant="ghost"
                    className="h-12 gap-3 px-1 text-(--learner-accent) has-data-[icon=inline-start]:pl-1"
                  />
                }
              >
                <List data-icon="inline-start" />
                <span className="flex flex-col items-start gap-1">
                  <span>{cardTitle}</span>
                  <span className="text-xs text-(--learner-muted)">
                    {studying
                      ? `第 ${index + 1} / ${items.length} 题`
                      : `已答 ${answered} / ${total} 题`}
                  </span>
                </span>
              </SheetTrigger>
              {submit ??
                (status && (
                  <span className="text-sm text-(--learner-muted)">
                    {status}
                  </span>
                ))}
            </div>
          </div>
          <SheetContent
            side="bottom"
            showCloseButton={false}
            overlayClassName="bg-slate-950/35 supports-backdrop-filter:backdrop-blur-none"
            finalFocus={() => {
              if (!focusAfterSheet.current) return true
              focusAfterSheet.current = false
              return heading.current ?? true
            }}
            className="learner-ui mx-auto max-h-[calc(100dvh-1rem)] w-full max-w-md overflow-y-auto rounded-t-md bg-card px-5 pt-3 pb-[calc(1.25rem+env(safe-area-inset-bottom))]"
          >
            <span
              aria-hidden="true"
              className="mx-auto block h-1 w-10 rounded-full bg-(--learner-control-border)"
            />
            <SheetTitle className="sr-only">{cardTitle}</SheetTitle>
            <AnswerCard {...cardProps} compact />
            <div className="flex items-center justify-between gap-3 text-[13px] text-(--learner-muted)">
              <span>当前第 {index + 1} 题</span>
              <Button
                variant="outline"
                className="learner-action border-(--learner-control-border) px-5 text-(--learner-accent) md:h-11"
                onClick={() => setCardOpen(false)}
              >
                返回答题
              </Button>
            </div>
          </SheetContent>
        </Sheet>
      )}
    </div>
  )
}

export function AnsweringHeader({
  detail,
  tool,
  action,
}: {
  detail: ReactNode
  tool?: ReactNode
  action?: ReactNode
}) {
  return (
    <header className="border-b border-(--learner-border) bg-card">
      <div className="portal-container relative flex min-h-[87px] flex-wrap items-center justify-between gap-x-6 gap-y-2 py-3.5 max-[68rem]:items-start max-md:min-h-[108px] md:max-[68rem]:min-h-[124px]">
        <div className="min-w-0 flex-1 max-[68rem]:basis-full max-[68rem]:[&_p]:mt-6">
          {detail}
        </div>
        {tool && (
          <div className="max-[68rem]:absolute max-[68rem]:right-(--portal-gutter) max-md:bottom-3 md:max-[68rem]:bottom-5">
            {tool}
          </div>
        )}
        {action && <div className="hidden min-[68rem]:block">{action}</div>}
      </div>
    </header>
  )
}

function feedbackTitle(item: AnsweringItem, studying: boolean, keyed: boolean) {
  if (item.question.kind === QuestionKind.Essay) {
    if (item.question.answerKey?.reference) return "参考答案"
    return studying ? "未提供参考答案" : "已记录作答"
  }
  if (studying) {
    if (!keyed) return "未提供完整标准答案"
    return item.question.explanation ? "答案解析" : "正确答案"
  }
  if (item.answer?.correct === undefined) return "已记录作答，不计入正确率"
  const verdict = item.answer.correct ? "回答正确" : "回答错误"
  return item.question.explanation ? verdict + " · 解析" : verdict
}

export function answerLetters(item: AnsweringItem, selected: number[]) {
  const letters = selected.map((id) => {
    const index = item.question.options.findIndex((option) => option.id === id)
    return index < 0 ? "已变更的选项" : String.fromCharCode(65 + index)
  })
  return letters.join("、") || "暂无"
}

function nextUnansweredItem(items: AnsweringItem[], currentId: number) {
  const index = items.findIndex((item) => item.id === currentId)
  if (index < 0 || !items[index].answer?.correct) return
  return (
    items.slice(index + 1).find((item) => !item.answer) ??
    items.slice(0, index).find((item) => !item.answer)
  )
}
