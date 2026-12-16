import { memo, useRef, useLayoutEffect, useState, type ReactNode } from "react"
import {
  ArrowUp,
  ArrowDown,
  CircleAlert,
  CircleMinus,
  RotateCcw,
  SquarePen,
} from "lucide-react"
import {
  blankIds,
  contentText,
  QuestionPreview,
  type QuestionContent,
} from "@learnify/question-editor"
import { BlankAnswers } from "@/components/blank-answers"
import { Button } from "@/components/ui/button"
import { ButtonGroup } from "@/components/ui/button-group"
import { ProjectDialog } from "@/components/project-dialog"
import { cn } from "@/lib/utils"
import { QuestionKind } from "@/src/generated/enums"
import type { EditableQuestion } from "@/api/questions"
import { QuestionListCard } from "./question-list-card"
import { QuestionPointsInput } from "./question-rows"
import { useQuestionImage } from "./question-images"
import { ReviewPanelHeader } from "./paper-import-source"
import { issue, type ImportItem } from "./paper-import-types"

export function ReviewList({
  items,
  selected,
  jumpRevision,
  onActive,
  children,
}: {
  items: ImportItem[]
  selected?: string
  jumpRevision: number
  onActive: (item: ImportItem) => void
  children: ReactNode
}) {
  const list = useRef<HTMLDivElement>(null)
  const jumpOffset = useRef<number | null>(null)
  // Repeated clicks on the same number should realign it. Scrolling only changes the highlight.
  useLayoutEffect(() => {
    const viewport = list.current
    const target = viewport?.querySelector<HTMLElement>(
      '[aria-current="location"]'
    )
    if (!viewport || !target) return
    viewport.scrollTop +=
      target.getBoundingClientRect().top - viewport.getBoundingClientRect().top
    jumpOffset.current = viewport.scrollTop
  }, [jumpRevision])

  function trackScroll(viewport: HTMLDivElement) {
    if (
      !items.length ||
      viewport.scrollTop === jumpOffset.current ||
      !viewport.clientHeight
    )
      return
    jumpOffset.current = null
    const line =
      viewport.getBoundingClientRect().top +
      Math.min(80, viewport.clientHeight / 4)
    let first = 0,
      last = items.length - 1
    if (
      viewport.scrollTop > 0 &&
      viewport.scrollHeight - viewport.scrollTop - viewport.clientHeight <= 1
    )
      first = last
    while (first < last) {
      const middle = Math.ceil((first + last) / 2)
      if (viewport.children[middle].getBoundingClientRect().top <= line)
        first = middle
      else last = middle - 1
    }
    if (items[first].key !== selected) onActive(items[first])
  }
  return (
    <div
      ref={list}
      aria-label="试题校对"
      role="region"
      className="min-h-0 flex-1 [scrollbar-width:thin] overflow-auto overscroll-contain bg-muted/50 text-sm wrap-anywhere"
      onScroll={(event) => trackScroll(event.currentTarget)}
    >
      {items.length ? (
        children
      ) : (
        <p className="p-5 text-muted-foreground">
          未识别到题目，请核对原文后重新导入。
        </p>
      )}
    </div>
  )
}

// Imported text would otherwise mount a Tiptap editor for every paragraph and option.
function ReviewContent({ value }: { value: QuestionContent }) {
  const resolveAsset = useQuestionImage()
  const [image, setImage] = useState<{ src: string; alt: string } | null>(null)
  const plain = value.doc.content?.every(
    (node) =>
      node.type === "paragraph" &&
      !node.attrs &&
      !node.content?.some(
        (child) => child.type !== "text" || child.marks?.length
      )
  )
  return plain ? (
    <div className="question-view whitespace-pre-wrap">
      {value.doc.content?.map((node, i) => (
        <p key={i}>{node.content?.map((part) => part.text).join("")}</p>
      ))}
    </div>
  ) : (
    <div>
      <QuestionPreview
        value={value}
        resolveAsset={resolveAsset}
        onImageOpen={setImage}
      />
      <ProjectDialog
        open={!!image}
        onOpenChange={(open) => {
          if (!open) setImage(null)
        }}
        title="图片预览"
        size="xxl"
      >
        {image && (
          // eslint-disable-next-line @next/next/no-img-element -- Workspace images already have a preview URL.
          <img
            src={image.src}
            alt={image.alt}
            className="mx-auto max-h-[75dvh] max-w-full object-contain"
          />
        )}
      </ProjectDialog>
    </div>
  )
}

function ReviewQuestionCard({
  question,
  excluded,
  pointsInput,
  onAnswer,
}: {
  question: EditableQuestion
  excluded: boolean
  pointsInput: ReactNode
  onAnswer: (id: number) => void
}) {
  return (
    <div className="[&_.qe-preview]:bg-transparent! [&_.qe-preview]:[font:inherit]! [&_.qe-prose]:min-h-0! [&_.qe-prose]:p-0! [&_.qe-prose]:leading-[1.65]! [&_.qe-prose]:[font:inherit]!">
      <QuestionListCard
        kind={question.kind}
        stem={<ReviewContent value={question.stem} />}
        trailing={pointsInput}
        options={(question.options ?? []).map((o) => ({
          id: o.id,
          content: <ReviewContent value={o.content} />,
          correct: question.answerKey?.optionIds?.includes(o.id),
        }))}
        onToggleOption={excluded ? undefined : onAnswer}
      >
        {question.kind === QuestionKind.FillBlank && (
          <BlankAnswers
            ids={blankIds(question.stem.doc)}
            settings={question.answerKey?.blanks}
          />
        )}
        {(
          [
            ["参考答案", question.answerKey?.reference],
            ["评分要点", question.gradingNotes],
            ["解析", question.explanation],
          ] as const
        ).map(
          ([title, value]) =>
            value &&
            contentText(value).trim() && (
              <div
                key={title}
                className="mt-3 flex items-baseline gap-3 border-t pt-3"
              >
                <span className="shrink-0 text-muted-foreground">{title}</span>
                <div className="min-w-0 flex-1">
                  <ReviewContent value={value} />
                </div>
              </div>
            )
        )}
      </QuestionListCard>
    </div>
  )
}

export const ReviewItem = memo(function ReviewItem({
  item,
  index,
  current,
  onMove,
  last,
  onActivate,
  onEdit,
  onModify,
}: {
  item: ImportItem
  index: number
  current: boolean
  onMove: (index: number, offset: number) => void
  last: boolean
  onActivate: (item: ImportItem) => void
  onEdit: (item: ImportItem) => void
  onModify: (key: string, changes: Partial<ImportItem>) => void
}) {
  const { question } = item
  const problem = issue(item)
  function activate() {
    if (!current) onActivate(item)
  }
  function chooseAnswer(id: number) {
    const selected = question.answerKey?.optionIds ?? []
    const optionIds = selected.includes(id)
      ? selected.filter((value) => value !== id)
      : question.kind === QuestionKind.MultipleChoice
        ? [...selected, id]
        : [id]
    onModify(item.key, {
      question: { ...question, answerKey: { optionIds } },
      problem: undefined,
    })
  }

  return (
    <article
      aria-label={`第 ${index + 1} 题`}
      aria-current={current ? "location" : undefined}
      className="mb-3 bg-background last:mb-0"
      onFocusCapture={activate}
      onClickCapture={activate}
    >
      <ReviewPanelHeader>
        <strong className={cn("mr-auto", current && "text-primary")}>
          第 {index + 1} 题
        </strong>
        <ButtonGroup aria-label={`第 ${index + 1} 题操作`}>
          <Button
            size="icon-sm"
            variant="outline"
            aria-label="上移题目"
            disabled={index === 0}
            onClick={() => onMove(index, -1)}
          >
            <ArrowUp />
          </Button>
          <Button
            size="icon-sm"
            variant="outline"
            aria-label="下移题目"
            disabled={last}
            onClick={() => onMove(index, 1)}
          >
            <ArrowDown />
          </Button>
          <Button size="sm" variant="outline" onClick={() => onEdit(item)}>
            <SquarePen />
            编辑试题
          </Button>
          <Button
            size="sm"
            variant="outline"
            onClick={() => onModify(item.key, { excluded: !item.excluded })}
          >
            {item.excluded ? <RotateCcw /> : <CircleMinus />}
            {item.excluded ? "恢复题目" : "排除此题"}
          </Button>
        </ButtonGroup>
      </ReviewPanelHeader>
      <div className="mx-5 mt-4 space-y-2 empty:hidden">
        {item.excluded ? (
          <p>此题已排除，不计入试卷。</p>
        ) : (
          problem && (
            <p className="flex items-center gap-2 rounded-md bg-[var(--warning-background)] p-3 text-[var(--warning-foreground)]">
              <CircleAlert className="size-4 shrink-0" />
              {problem === "缺少分值" ? "请填写本题分值。" : problem}
            </p>
          )
        )}
      </div>
      <ReviewQuestionCard
        question={question}
        excluded={item.excluded}
        onAnswer={chooseAnswer}
        pointsInput={
          <div className="flex shrink-0 items-center gap-1">
            {item.defaultPoints && (
              <span className="text-xs text-muted-foreground">默认</span>
            )}
            <QuestionPointsInput
              index={index}
              value={item.points || ""}
              disabled={item.excluded}
              onChange={(points) =>
                onModify(item.key, {
                  points,
                  defaultPoints: false,
                  problem: item.problem?.includes("分值")
                    ? undefined
                    : item.problem,
                })
              }
            />
          </div>
        }
      />
    </article>
  )
})
