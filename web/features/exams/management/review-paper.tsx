import { hasObjectiveKey } from "@/api/questions"
import { BlankAnswers } from "@/components/blank-answers"
import { QuestionHTML } from "@/components/question-html"
import { useEffect, useRef, useState, type ReactNode } from "react"
import { flushSync } from "react-dom"
import { ChevronDown } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ScrollArea } from "@/components/ui/scroll-area"
import { cn } from "@/lib/utils"
import { QuestionListCard } from "../question-list-card"
import { Textarea } from "@/components/ui/textarea"
import { errorMessage } from "@/api/client"
import { toast } from "@/components/ui/toast"
import { examWrite, type ExamAttemptDetail } from "./api"

type ReviewItem = ExamAttemptDetail["items"][number]

const tones = {
  待给分: "border-dashed border-primary/60 text-primary",
  已给分: "border-success/40 bg-success/10 text-success",
  答对: "border-success/40 bg-success/10 text-success",
  答错: "border-answer-incorrect/45 bg-answer-incorrect/10 text-answer-incorrect",
  已答: "border-primary/40 bg-primary/10 text-primary",
  未答: "border-border bg-muted/40 text-muted-foreground",
}

function result(item: ReviewItem, submitted: boolean, score: number | null) {
  if (
    submitted &&
    item.gradeSource &&
    item.points === 0 &&
    item.correct != null
  )
    return item.correct ? "答对" : "答错"
  if (submitted && item.reviewReason && !item.gradeSource) return "待给分"
  if (item.content.kind === "essay") {
    if (!item.answer?.text?.trim()) return "未答"
    if (!submitted) return "已答"
    return score === null ? "待给分" : "已给分"
  }
  if (
    !(item.answer?.optionIds ?? []).length &&
    !Object.values(item.answer?.blanks ?? {}).some((value) => value.trim())
  )
    return "未答"
  if (!submitted || item.awardedPoints === null) return "已答"
  if (!hasObjectiveKey(item.content)) return "已给分"
  return item.awardedPoints === item.points ? "答对" : "答错"
}

export function ReviewPaper({
  detail,
  summary,
  grading,
  standardAction,
}: {
  detail: ExamAttemptDetail
  summary: ReactNode
  standardAction?: StandardAction
  grading?: {
    score: (item: ReviewItem) => number | null
    fields: (item: ReviewItem) => ReactNode
    actions: ReactNode
  }
}) {
  const paper = useRef<HTMLDivElement>(null)
  const [expanded, setExpanded] = useState(false)
  const submitted = detail.status === "submitted"
  const { items } = detail
  const score = (item: ReviewItem) =>
    grading && item.content.kind === "essay" && item.answer?.text?.trim()
      ? grading.score(item)
      : item.awardedPoints
  const states = items.map((item) => result(item, submitted, score(item)))
  const [activeId, setActiveId] = useState(items[0]?.id)
  const answerCard = useRef<HTMLElement>(null)
  const jumpOffset = useRef<number | null>(null)

  useEffect(() => {
    const button = answerCard.current?.querySelector<HTMLElement>(
      '[aria-current="location"]'
    )
    const viewport = button?.closest<HTMLElement>(
      '[data-slot="scroll-area-viewport"]'
    )
    if (!button || !viewport || !viewport.clientHeight) return
    const bounds = viewport.getBoundingClientRect()
    const target = button.getBoundingClientRect()
    if (target.top < bounds.top)
      viewport.scrollTop += target.top - bounds.top - 4
    else if (target.bottom > bounds.bottom)
      viewport.scrollTop += target.bottom - bounds.bottom + 4
  }, [activeId, expanded])

  function trackScroll(viewport: HTMLElement) {
    if (jumpOffset.current === viewport.scrollTop) return
    jumpOffset.current = null
    const questions = paper.current?.getElementsByTagName("article")
    if (!questions?.length) return
    const readingLine =
      viewport.getBoundingClientRect().top +
      Math.min(80, viewport.clientHeight / 4)
    let first = 0
    let last = questions.length - 1
    if (viewport.scrollHeight - viewport.scrollTop - viewport.clientHeight <= 1)
      first = last
    while (first < last) {
      const middle = Math.ceil((first + last) / 2)
      if (questions[middle].getBoundingClientRect().top <= readingLine)
        first = middle
      else last = middle - 1
    }
    setActiveId(Number(questions[first].dataset.questionId))
  }

  function locate(id: number) {
    if (expanded) flushSync(() => setExpanded(false))
    const question = paper.current?.querySelector<HTMLElement>(
      `[data-question-id="${id}"]`
    )
    const viewport = question?.closest<HTMLElement>(
      '[data-slot="scroll-area-viewport"]'
    )
    if (!question || !viewport) return
    question.focus({ preventScroll: true })
    viewport.scrollTop +=
      question.getBoundingClientRect().top -
      viewport.getBoundingClientRect().top
    jumpOffset.current = viewport.scrollTop
    setActiveId(id)
  }
  function nextPending() {
    const index = items.findIndex((item) => item.id === activeId)
    const next = states.indexOf("待给分", index + 1)
    const target = next >= 0 ? next : states.indexOf("待给分")
    if (target >= 0) locate(items[target].id)
  }

  return (
    <div className="mx-auto grid min-h-0 w-full max-w-[1440px] flex-1 grid-rows-[auto_minmax(0,1fr)] gap-3 bg-muted p-3 md:grid-cols-[minmax(0,1fr)_16rem] md:grid-rows-[minmax(0,1fr)] md:gap-4 md:p-4">
      <ScrollArea
        onScrollCapture={(event) => trackScroll(event.target as HTMLElement)}
        className="order-2 min-h-0 min-w-0 md:order-1"
      >
        <div ref={paper} className="mx-auto grid max-w-5xl gap-4 p-1">
          <header className="grid gap-3 rounded-md border bg-card px-5 py-4">
            <div className="flex items-baseline justify-between gap-3">
              <h2 className="font-semibold">试卷 · 共 {items.length} 题</h2>
              {submitted && detail.totalScore > 0 && (
                <span className="text-sm">
                  本次得分　
                  <strong className="text-xl tabular-nums">
                    {detail.score ?? "—"}
                  </strong>{" "}
                  / {detail.totalScore}
                </span>
              )}
            </div>
            {summary}
          </header>
          {items.map((item, index) => (
            <article
              key={item.id}
              data-question-id={item.id}
              tabIndex={-1}
              aria-label={`第 ${item.position} 题`}
              onClick={() => setActiveId(item.id)}
              onFocus={() => setActiveId(item.id)}
              className={cn(
                "rounded-md border bg-card shadow-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                activeId === item.id && "border-primary/60"
              )}
            >
              <QuestionListCard
                kind={item.content.kind}
                stem={
                  <div className="whitespace-pre-wrap">
                    {item.position}. <QuestionHTML html={item.content.stem} />
                  </div>
                }
                options={item.content.options.map((option) => ({
                  ...option,
                  selected: (item.answer?.optionIds ?? []).includes(option.id),
                  correct:
                    submitted &&
                    (item.content.answerKey?.optionIds ?? []).includes(
                      option.id
                    ),
                }))}
                graded={submitted && hasObjectiveKey(item.content)}
                trailing={
                  <span className="mt-0.5 shrink-0 text-xs text-muted-foreground tabular-nums">
                    {states[index] === "答错" && (
                      <span className="mr-2 text-answer-incorrect">答错</span>
                    )}
                    {states[index] === "未答" && (
                      <span className="mr-2">未答</span>
                    )}
                    {states[index] === "待给分" && (
                      <span className="mr-2 text-primary">待给分</span>
                    )}
                    {!item.points
                      ? "只判对错"
                      : submitted && score(item) !== null
                        ? `${score(item)} / ${item.points} 分`
                        : `${item.points} 分`}
                  </span>
                }
              >
                {item.content.standard?.text || item.content.rubric ? (
                  <p className="mt-2 text-sm wrap-anywhere whitespace-pre-wrap">
                    {item.content.standard ? "人工核定标准" : "AI 评分标准"}　
                    {item.content.standard?.text ?? item.content.rubric}
                  </p>
                ) : null}
                {submitted &&
                  standardAction &&
                  detail.rule.aiGrading &&
                  (item.gradeSource === "ai" ||
                    item.gradeSource === "ai_key" ||
                    (!item.gradeSource && item.reviewReason)) && (
                    <StandardEditor
                      key={detail.reviewRevision}
                      action={standardAction}
                      detail={detail}
                      item={item}
                    />
                  )}
                {item.reviewReason && (
                  <p className="mt-2 text-sm text-muted-foreground">
                    {item.reviewReason}
                  </p>
                )}
                {item.gradeSource && (
                  <p className="mt-2 text-xs text-muted-foreground">
                    {
                      {
                        rule: "系统判定",
                        human: "人工阅卷",
                        ai: "AI 阅卷",
                        ai_key: "AI 补充答案",
                      }[item.gradeSource]
                    }
                  </p>
                )}
                {item.content.kind !== "essay" && item.reviewComment && (
                  <p className="mt-2 text-sm">{item.reviewComment}</p>
                )}
                {!detail.rule.aiGrading &&
                  submitted &&
                  item.content.kind !== "essay" &&
                  !hasObjectiveKey(item.content) && (
                    <p className="mt-2 text-xs text-muted-foreground">
                      未设完整答案，作答即得满分，未答得 0 分。
                    </p>
                  )}
                {item.content.kind === "essay" && (
                  <EssayReviewContent item={item}>
                    {grading?.fields(item)}
                  </EssayReviewContent>
                )}
                {item.content.kind !== "essay" && grading?.fields(item)}
                <BlankAnswers
                  ids={item.content.blankIds}
                  settings={
                    submitted ? item.content.answerKey?.blanks : undefined
                  }
                  responses={item.answer?.blanks ?? {}}
                  graded={submitted && hasObjectiveKey(item.content)}
                />
              </QuestionListCard>
            </article>
          ))}
          {!items.length && (
            <p className="py-6 text-sm text-muted-foreground">暂无试题</p>
          )}
        </div>
      </ScrollArea>
      <aside
        ref={answerCard}
        className="order-1 flex min-h-0 flex-col self-start rounded-md border bg-card p-4 md:order-2 md:max-h-full"
      >
        <div className="flex items-center justify-between">
          <h2 className="font-semibold">答题卡</h2>
          {activeId != null && (
            <span className="ml-auto text-xs text-muted-foreground">
              当前第 {items.find((item) => item.id === activeId)?.position} 题
            </span>
          )}
          <Button
            size="sm"
            variant="ghost"
            className="md:hidden"
            aria-expanded={expanded}
            onClick={() => setExpanded(!expanded)}
          >
            {expanded ? "收起" : "展开"}
            <ChevronDown className={cn(expanded && "rotate-180")} />
          </Button>
        </div>
        <div className="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-xs">
          {(Object.keys(tones) as (keyof typeof tones)[]).map((state) => {
            const count = states.filter((s) => s === state).length
            return (
              count > 0 && (
                <span key={state} className="inline-flex items-center gap-1">
                  <i
                    aria-hidden
                    className={cn("size-2.5 rounded-xs border", tones[state])}
                  />
                  {state} {count}
                </span>
              )
            )
          })}
        </div>
        {grading && (
          <div className="mt-3 grid gap-2">
            {states.includes("待给分") && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={nextPending}
              >
                下一道待给分题
              </Button>
            )}
            {grading.actions}
          </div>
        )}
        <ScrollArea
          render={<nav aria-label="按题号定位" />}
          className={cn(
            "mt-3 min-h-0 grid-rows-[minmax(0,1fr)] max-md:max-h-[28dvh] md:grid",
            expanded ? "grid" : "hidden"
          )}
        >
          <div className="grid grid-cols-6 gap-1.5 p-1 md:grid-cols-5">
            {items.map((item, i) => (
              <Button
                key={item.id}
                variant="outline"
                aria-current={activeId === item.id ? "location" : undefined}
                className={cn(
                  "px-0 tabular-nums",
                  tones[states[i]],
                  activeId === item.id &&
                    "ring-2 ring-primary ring-offset-1 ring-offset-card"
                )}
                aria-label={`第 ${item.position} 题，${states[i]}`}
                onClick={() => locate(item.id)}
              >
                {item.position}
              </Button>
            ))}
          </div>
        </ScrollArea>
      </aside>
    </div>
  )
}

export function EssayReviewContent({
  item,
  children,
}: {
  item: ReviewItem
  children?: ReactNode
}) {
  return (
    <div className="mt-3 grid gap-3 text-sm">
      <dl className="grid gap-1.5">
        <dt className="font-medium">学员答案</dt>
        <dd className="rounded-md bg-muted/60 p-3 wrap-anywhere whitespace-pre-wrap">
          {item.answer?.text?.trim() ? item.answer?.text : "未作答"}
        </dd>
        {item.content.answerKey?.reference && (
          <>
            <dt className="mt-2 font-medium">参考答案</dt>
            <dd>
              <QuestionHTML html={item.content.answerKey?.reference} />
            </dd>
          </>
        )}
        {item.content.gradingNotes && (
          <>
            <dt className="mt-2 font-medium">评分要点</dt>
            <dd>
              <QuestionHTML html={item.content.gradingNotes} />
            </dd>
          </>
        )}
        {!children && item.reviewComment && (
          <>
            <dt className="mt-2 font-medium">阅卷评语</dt>
            <dd className="wrap-anywhere whitespace-pre-wrap">
              {item.reviewComment}
            </dd>
          </>
        )}
      </dl>
      {children}
    </div>
  )
}

type StandardAction = {
  examId: string
  onSaved: () => void
  disabled?: boolean
}

function StandardEditor({
  action,
  detail,
  item,
}: {
  action: StandardAction
  detail: ExamAttemptDetail
  item: ReviewItem
}) {
  const [text, setText] = useState(
    item.content.standard?.text ?? item.content.rubric ?? ""
  )
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  async function save() {
    setBusy(true)
    setError("")
    try {
      await examWrite(
        "/" + action.examId + "/attempts/" + detail.id + "/review",
        {
          revision: detail.reviewRevision,
          standardItemId: item.id,
          standard: text.trim(),
        },
        "PUT"
      )
      toast.add({ title: "已更新标准，同题作答正在重新评阅", type: "success" })
      action.onSaved()
    } catch (e) {
      setError(errorMessage(e, "更新失败，请刷新重试"))
    } finally {
      setBusy(false)
    }
  }
  return (
    <details className="mt-3 text-sm">
      <summary className="cursor-pointer text-primary">
        补充或修正本场同题标准
      </summary>
      <div className="mt-2 grid gap-2 rounded-md border p-3">
        <Textarea
          aria-label="本场同题评分标准"
          placeholder="填写正确答案、制度依据或必要评分要点"
          value={text}
          onChange={(e) => setText(e.target.value)}
          disabled={busy}
        />
        <p className="text-muted-foreground">
          保存后重新评阅本场所有同题有效作答，包括已公布的成绩。期间相关成绩暂时隐藏，可能产生
          AI 费用。人工已判的题不变。
        </p>
        {action.disabled && <p>请先保存当前阅卷修改。</p>}
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        <Button
          className="justify-self-start"
          type="button"
          disabled={
            busy ||
            action.disabled ||
            !text.trim() ||
            text.trim() === item.content.standard?.text
          }
          onClick={save}
        >
          {busy ? "正在提交…" : "确认更新并重批同题"}
        </Button>
      </div>
    </details>
  )
}
