"use client"
import { QuestionPoints } from "@/src/generated/enums"
import { MessageDialog } from "@/components/dialog"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm, useController } from "react-hook-form"
import { FieldError, FieldLabel } from "@/components/ui/field"
import { requiredText } from "@/lib/account-validation"

import {
  type CSSProperties,
  useLayoutEffect,
  useRef,
  useState,
  type DragEvent,
  type MouseEvent,
} from "react"
import {
  ArrowDown,
  ArrowUp,
  Check,
  Eye,
  FileText,
  GripVertical,
  Pencil,
  Trash2,
} from "lucide-react"
import { cn } from "@/lib/utils"
import { SplitPanel } from "@/components/split-panel"
import { ProjectDialog } from "@/components/project-dialog"
import { Separator } from "@/components/ui/separator"
import { ScrollArea } from "@/components/ui/scroll-area"
import { QuestionBank } from "./question-bank"
import {
  QuestionContent,
  QuestionPointsInput,
  questionRowClass,
  dragHandleClass,
  dropBeforeClass,
  dropAfterClass,
} from "./question-rows"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"

import { training, write, type Material, type Question } from "./api"

import { useAction, useDebouncedValue, useUnsavedChanges } from "./shared"

import { CategorySelect } from "./paper-categories"
import type { Named } from "./api"

const url = training + "/papers"
const limit = 1000
type Item = Material["items"][number]
type DragItem = { source: "bank" | "paper"; item: Item }

function bankItem(question: Question): Item {
  return {
    questionId: question.id,
    title: question.stem,
    kind: question.kind,
    options: question.options,
    points: 10,
  }
}

export function PaperEditor({
  paper,
  defaultCategoryId = 0,
  categories,
  onClose,
  onPublished,
}: {
  paper?: Material
  defaultCategoryId?: number
  categories?: Named[]
  onClose: () => void
  onPublished: () => void
}) {
  const { run, busy } = useAction()
  const {
    control,
    setValue,
    handleSubmit,
    setError,
    clearErrors,
    formState: { errors },
  } = useForm({
    defaultValues: {
      categoryId: defaultCategoryId,
      name: paper?.name ?? "",
      count: paper?.items.length ?? 0,
    },
    resolver: zodResolver(
      z.object({
        categoryId: z.number().int().nonnegative(),
        name: requiredText("请输入试卷名称"),
        count: z.number().min(1, "请至少选择一道试题"),
      })
    ),
  })
  const {
    field: { value: name, onChange: setName },
  } = useController({ control, name: "name" })
  const { field: category } = useController({ control, name: "categoryId" })
  function confirmPublish() {
    setValue("count", items.length)
    void handleSubmit(
      () => setConfirmation("publish"),
      (invalid) => {
        setPreview(false)
        requestAnimationFrame(() =>
          document
            .getElementById(invalid.name ? "paper-name" : "paper-count")
            ?.focus()
        )
      }
    )()
  }
  const [items, setItems] = useState<Item[]>(paper?.items ?? [])
  const [search, setSearch] = useState("")
  const keyword = useDebouncedValue(search.trim())
  const [kind, setKind] = useState("")
  const [preview, setPreview] = useState(false)
  const [published, setPublished] = useState(false)
  const [drag, setDrag] = useState<DragItem>()
  const [target, setTarget] = useState<number>()
  const [activeQuestionId, setActiveQuestionId] = useState<string>()
  const bankQuery = new URLSearchParams({ keyword })
  if (kind) bankQuery.set("kind", kind)
  const bank = useDashboardPagedList<Question>(
    `${training}/questions?${bankQuery}`,
    50
  )
  const dirty =
    !published &&
    (category.value !== defaultCategoryId ||
      name !== (paper?.name ?? "") ||
      (paper ? items !== paper.items : items.length > 0))
  useUnsavedChanges(dirty)
  const total = items.reduce((sum, item) => sum + item.points, 0)
  const selected = new Set(items.map((item) => item.questionId))
  const locked = busy || published

  const [confirmation, setConfirmation] = useState<"discard" | "publish">()
  const pendingMove = useRef<{
    question: HTMLLIElement
    button: HTMLElement
    restoreFocus: boolean
    pointerAnchor?: { scroller: HTMLElement; top: number }
    positions: { row: HTMLElement; top: number }[]
  }>(null)
  const repeatClick = useRef<{ button: HTMLElement; x: number; y: number }>(
    null
  )
  const moveAnimations = useRef<Animation[]>([])
  function closeEditor() {
    if (busy) return
    if (dirty) setConfirmation("discard")
    else onClose()
  }

  useLayoutEffect(() => {
    const move = pendingMove.current
    if (!move) return
    pendingMove.current = null
    const { question, button, restoreFocus, pointerAnchor, positions } = move
    if (pointerAnchor) {
      pointerAnchor.scroller.scrollBy({
        top: button.getBoundingClientRect().top - pointerAnchor.top,
        behavior: "instant",
      })
    } else {
      question.scrollIntoView({ block: "nearest", inline: "nearest" })
    }
    if (restoreFocus) {
      const focusTarget = button.matches(":disabled")
        ? question.querySelector<HTMLInputElement>("input")
        : button
      focusTarget?.focus({ preventScroll: true })
    }
    moveAnimations.current = positions.flatMap(({ row, top }) => {
      const distance = top - row.offsetTop
      // Keep the controls clickable at their final positions while the question content moves.
      return Array.from(
        row.querySelectorAll("[data-question-content]"),
        (content) =>
          content.animate(
            [{ translate: `0 ${distance}px` }, { translate: "0 0" }],
            {
              duration: 180,
              easing: "ease-out",
            }
          )
      )
    })
  }, [items])

  function moveQuestion(
    item: Item,
    index: number,
    direction: -1 | 1,
    event: MouseEvent<HTMLElement>
  ) {
    const button = event.currentTarget
    const question = button.closest<HTMLLIElement>("[data-question-row]")
    const neighbor =
      direction === -1
        ? question?.previousElementSibling
        : question?.nextElementSibling
    if (locked || !question || !(neighbor instanceof HTMLElement)) return
    moveAnimations.current.forEach((animation) => animation.cancel())
    const scroller = button.closest<HTMLElement>(
      '[data-slot="scroll-area-viewport"]'
    )
    const clickedWithMouse =
      event.nativeEvent instanceof PointerEvent &&
      event.nativeEvent.pointerType === "mouse"
    repeatClick.current = clickedWithMouse
      ? { button, x: event.clientX, y: event.clientY }
      : null
    pendingMove.current = {
      question,
      button,
      restoreFocus: document.activeElement === button,
      pointerAnchor:
        clickedWithMouse && scroller
          ? { scroller, top: button.getBoundingClientRect().top }
          : undefined,
      positions: window.matchMedia("(prefers-reduced-motion: reduce)").matches
        ? []
        : [question, neighbor].map((row) => ({ row, top: row.offsetTop })),
    }
    setActiveQuestionId(item.questionId)
    insert(item, direction === -1 ? index - 1 : index + 2, "paper")
  }

  function releaseRepeatClick(x: number, y: number) {
    const previous = repeatClick.current
    if (previous && Math.hypot(x - previous.x, y - previous.y) >= 4) {
      repeatClick.current = null
    }
  }

  function blockMisplacedClick(event: MouseEvent<HTMLElement>) {
    const nativeEvent = event.nativeEvent
    if (
      !(nativeEvent instanceof PointerEvent) ||
      nativeEvent.pointerType !== "mouse"
    )
      return false
    releaseRepeatClick(event.clientX, event.clientY)
    const previous = repeatClick.current
    // A stationary repeat may hit a different control when scrolling reaches its limit.
    if (
      previous &&
      event.target instanceof Element &&
      event.target.closest("[data-question-tools]") &&
      !previous.button.contains(event.target)
    ) {
      event.preventDefault()
      event.stopPropagation()
      return true
    }
    return false
  }

  function insert(item: Item, index: number, source: DragItem["source"]) {
    if (locked) return
    setItems((current) => {
      const from = current.findIndex(
        (row) => row.questionId === item.questionId
      )
      if (source === "bank" && (from >= 0 || current.length >= limit))
        return current
      if (
        source === "paper" &&
        (from < 0 || from === index || from + 1 === index)
      )
        return current
      const next = [...current]
      if (from >= 0) next.splice(from, 1)
      next.splice(from >= 0 && from < index ? index - 1 : index, 0, item)
      return next
    })
  }

  function endDrag() {
    setDrag(undefined)
    setTarget(undefined)
  }

  function startDrag(event: DragEvent, item: Item, source: DragItem["source"]) {
    event.dataTransfer.effectAllowed = source === "paper" ? "move" : "copy"
    event.dataTransfer.setData("text/plain", String(item.questionId))
    setDrag({ source, item })
  }

  function dropIndex(event: DragEvent<HTMLElement>) {
    const row =
      event.target instanceof Element
        ? event.target.closest<HTMLElement>("[data-paper-index]")
        : null
    if (!row) return items.length
    const index = Number(row.dataset.paperIndex)
    const rect = row.getBoundingClientRect()
    return event.clientY < rect.top + rect.height / 2 ? index : index + 1
  }

  const publishError = errors.root?.server?.message
  function publish() {
    if (locked || !name.trim() || !items.length) return
    clearErrors("root.server")
    void run(
      async () => {
        await write(url, {
          id: paper?.id,
          versionId: paper?.versionId,
          categoryId: !paper && category.value ? category.value : undefined,
          name: name.trim(),
          items: items.map(({ questionId, points, defaultPoints }) => ({
            defaultPoints,
            questionId,
            points,
          })),
        })
        setPublished(true)
        onPublished()
        setPreview(true)
        setConfirmation(undefined)
      },
      "试卷已发布",
      (message) => {
        setError("root.server", { message })
      }
    )
  }

  return (
    <ProjectDialog
      open
      defaultFullscreen
      title={published ? "试卷详情" : paper ? "试卷编辑" : "新建试卷"}
      bodyScrollable={false}
      bodyClassName="min-h-0 overflow-hidden"
      contentClassName="workspace-editor"
      headerClassName="flex-row flex-wrap items-center max-md:pr-14"
      closeOnEsc={!busy}
      showCloseButton={!busy}
      onOpenChange={(open, details) => {
        if (!open && details.reason !== "outside-press") closeEditor()
      }}
      headerActions={
        <>
          <span
            role="status"
            data-state={published ? "published" : dirty ? "dirty" : "idle"}
            className="mr-auto text-[13px] text-muted-foreground empty:hidden data-[state=dirty]:before:me-1.5 data-[state=dirty]:before:inline-block data-[state=dirty]:before:size-1.5 data-[state=dirty]:before:rounded-md data-[state=dirty]:before:bg-yellow-500 data-[state=published]:text-(--nav-selected-text)"
          >
            {published
              ? "已发布"
              : dirty
                ? "有未发布的修改"
                : paper
                  ? "已发布版本"
                  : null}
          </span>
          <div className="ms-auto flex items-center gap-2 max-[690px]:[&_button]:min-h-11">
            {!published && (
              <Button
                variant="outline"
                disabled={busy || (!preview && !items.length)}
                onClick={() => setPreview(!preview)}
              >
                {preview ? (
                  <Pencil data-icon="inline-start" />
                ) : (
                  <Eye data-icon="inline-start" />
                )}
                {preview ? "返回编辑" : "预览试卷"}
              </Button>
            )}
            <Button
              disabled={busy}
              onClick={published ? closeEditor : confirmPublish}
            >
              {published && <Check data-icon="inline-start" />}
              {published ? "完成" : "发布试卷"}
            </Button>
          </div>
        </>
      }
    >
      <SplitPanel
        resizeLabel="调整题库宽度"
        className={cn(
          "border-t bg-card",
          preview && "mx-auto max-w-245 p-6 max-[690px]:p-3"
        )}
        onPointerMoveCapture={(event) => {
          if (event.pointerType === "mouse")
            releaseRepeatClick(event.clientX, event.clientY)
        }}
        onPointerDownCapture={(event) => {
          if (blockMisplacedClick(event)) return
          if (
            event.target instanceof Element &&
            !event.target.closest("[data-question-row][data-active=true]")
          ) {
            setActiveQuestionId(undefined)
          }
        }}
        onClickCapture={blockMisplacedClick}
        left={
          !preview && (
            <QuestionBank
              list={bank}
              search={search}
              setSearch={setSearch}
              kind={kind}
              setKind={setKind}
              added={selected}
              disabled={locked || items.length >= limit}
              target="试卷"
              onAdd={(question) =>
                insert(bankItem(question), items.length, "bank")
              }
              onDragStart={(event, question) =>
                startDrag(event, bankItem(question), "bank")
              }
              onDragEnd={endDrag}
            />
          )
        }
      >
        <section
          className={cn(
            "@container relative min-h-0 min-w-0 overflow-hidden motion-safe:transition-colors",
            target !== undefined && "bg-muted/60"
          )}
          onDragOver={(event) => {
            if (!drag || locked || preview) return
            event.preventDefault()
            event.dataTransfer.dropEffect =
              drag.source === "bank" ? "copy" : "move"
            setTarget(dropIndex(event))
          }}
          onDrop={(event) => {
            if (!drag || locked || preview) return
            event.preventDefault()
            insert(drag.item, dropIndex(event), drag.source)
            endDrag()
          }}
          aria-label={preview ? "试卷预览" : "试卷内容"}
          onDragLeave={(event) => {
            if (
              !(event.relatedTarget instanceof Node) ||
              !event.currentTarget.contains(event.relatedTarget)
            )
              setTarget(undefined)
          }}
        >
          <ScrollArea className="h-full">
            <div
              className={cn(
                "flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-5 max-[690px]:px-3",
                preview || !paper ? "py-4" : "min-h-16 py-2"
              )}
            >
              {preview ? (
                <h2 className="min-w-0 flex-[1_1_220px] text-2xl wrap-anywhere">
                  {name.trim() || "未命名试卷"}
                </h2>
              ) : (
                <Input
                  id="paper-name"
                  aria-invalid={!!errors.name}
                  aria-describedby={errors.name && "paper-name-error"}
                  className="min-w-0 flex-[1_1_12rem] font-semibold placeholder:font-normal"
                  aria-label="试卷名称"
                  placeholder="输入试卷名称"
                  value={name}
                  disabled={locked}
                  onChange={(event) => setName(event.target.value)}
                />
              )}
              {!paper && !preview && categories && (
                <div className="flex min-w-0 items-center gap-2">
                  <FieldLabel
                    htmlFor="paper-category-select"
                    className="shrink-0"
                  >
                    试卷分类
                  </FieldLabel>
                  <CategorySelect
                    categories={categories}
                    value={category.value}
                    onChange={category.onChange}
                    onBlur={category.onBlur}
                    triggerRef={category.ref}
                    disabled={locked}
                  />
                </div>
              )}
              <div
                id="paper-count"
                tabIndex={-1}
                aria-describedby={
                  errors.count && !items.length
                    ? "paper-count-error"
                    : undefined
                }
                className="flex flex-wrap items-center gap-x-3 gap-y-1 [&_small]:font-normal [&_small]:text-[inherit] [&_small]:text-muted-foreground [&_strong]:text-sm [&_strong]:font-semibold [&_strong]:tabular-nums [&>span]:inline-flex [&>span]:items-baseline [&>span]:gap-1.5 [&>span]:text-[13px] [&>span]:whitespace-nowrap [&>span>span]:text-muted-foreground"
                aria-live="polite"
              >
                <span>
                  <span>题量</span>
                  <strong>
                    {items.length}
                    <small> 题</small>
                  </strong>
                </span>
                <Separator orientation="vertical" aria-hidden="true" />
                <span>
                  <span>总分</span>
                  <strong>
                    {total}
                    <small> 分</small>
                  </strong>
                </span>
              </div>
            </div>

            <Separator />
            <FieldError id="paper-name-error" className="px-6 max-[690px]:px-3">
              {errors.name?.message}
            </FieldError>
            {!items.length && (
              <FieldError id="paper-count-error">
                {errors.count?.message}
              </FieldError>
            )}
            <FieldError>{errors.root?.server?.message}</FieldError>
            {!preview && items.length >= limit && (
              <p className="mx-6 mt-4 mb-3 text-[13px] text-muted-foreground max-[690px]:mx-3">
                已达到 1000 道题上限
              </p>
            )}

            {items.length ? (
              <ol
                className={
                  preview
                    ? "px-6 pt-2 pb-4 max-[690px]:px-3"
                    : "px-6 pb-4 max-[690px]:px-3 pointer-fine:px-0"
                }
                style={
                  {
                    "--paper-number-width": `${Math.max(2, String(items.length).length) + 1}ch`,
                  } as CSSProperties
                }
              >
                {items.map((item, index) => (
                  <li
                    key={item.questionId}
                    data-paper-index={index}
                    data-question-row
                    data-active={
                      !preview && activeQuestionId === item.questionId
                    }
                    className={cn(
                      questionRowClass,
                      "group/question",
                      !preview && "pointer-fine:ps-12 pointer-fine:pe-6",
                      !preview &&
                        activeQuestionId === item.questionId &&
                        "z-1 bg-(--nav-selected-bg)",
                      !preview && target === index && dropBeforeClass,
                      !preview &&
                        target === items.length &&
                        index === items.length - 1 &&
                        dropAfterClass
                    )}
                  >
                    <span
                      data-question-content
                      className="leading-6 font-semibold tabular-nums"
                      aria-label={`第 ${index + 1} 题`}
                    >
                      {index + 1}.
                    </span>
                    <QuestionContent
                      kind={item.kind}
                      stem={item.title}
                      options={item.options}
                    />
                    {preview ? (
                      <span className="text-[13px]/6 text-muted-foreground tabular-nums @max-[640px]:col-start-2 @max-[640px]:justify-self-end">
                        {item.points} 分
                      </span>
                    ) : (
                      <div className="flex flex-wrap items-center justify-end gap-2 @max-[640px]:col-start-2 @max-[640px]:justify-self-end">
                        {item.defaultPoints && (
                          <span className="text-xs text-muted-foreground">
                            默认
                          </span>
                        )}
                        <QuestionPointsInput
                          index={index}
                          value={item.points}
                          disabled={locked}
                          onChange={(value) => {
                            const points = Math.min(
                              QuestionPoints.Max,
                              Math.max(1, Math.trunc(value) || 1)
                            )
                            setItems((current) =>
                              current.map((row) =>
                                row.questionId === item.questionId
                                  ? { ...row, points, defaultPoints: false }
                                  : row
                              )
                            )
                          }}
                        />
                        <div
                          data-question-tools
                          className="flex items-center pointer-fine:pointer-events-none pointer-fine:absolute pointer-fine:start-1 pointer-fine:top-2 pointer-fine:z-10 pointer-fine:flex-col pointer-fine:rounded-md pointer-fine:bg-card pointer-fine:opacity-0 pointer-fine:ring-1 pointer-fine:ring-border pointer-fine:group-focus-within/question:pointer-events-auto pointer-fine:group-focus-within/question:opacity-100 pointer-fine:group-hover/question:pointer-events-auto pointer-fine:group-hover/question:opacity-100 pointer-fine:group-data-[active=true]/question:pointer-events-auto pointer-fine:group-data-[active=true]/question:opacity-100 pointer-fine:[&_button]:size-9 any-pointer-coarse:[&_button]:size-11"
                        >
                          <span
                            className={cn(
                              dragHandleClass,
                              "hidden pointer-fine:grid pointer-fine:size-9"
                            )}
                            draggable={!locked}
                            title="拖动排序"
                            onDragStart={(event) =>
                              startDrag(event, item, "paper")
                            }
                            onDragEnd={endDrag}
                          >
                            <GripVertical size={16} aria-hidden="true" />
                          </span>
                          <span className="inline-flex" title="上移">
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              aria-label={`上移第 ${index + 1} 题`}
                              disabled={locked || index === 0}
                              onClick={(event) =>
                                moveQuestion(item, index, -1, event)
                              }
                            >
                              <ArrowUp size={16} />
                            </Button>
                          </span>

                          <span className="inline-flex" title="下移">
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              aria-label={`下移第 ${index + 1} 题`}
                              disabled={locked || index === items.length - 1}
                              onClick={(event) =>
                                moveQuestion(item, index, 1, event)
                              }
                            >
                              <ArrowDown size={16} />
                            </Button>
                          </span>

                          <span className="inline-flex" title="删除">
                            <Button
                              className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive focus-visible:text-destructive"
                              variant="ghost"
                              size="icon-sm"
                              aria-label={`移除第 ${index + 1} 题`}
                              disabled={locked}
                              onClick={() => {
                                setActiveQuestionId(undefined)
                                setItems(items.filter((row) => row !== item))
                              }}
                            >
                              <Trash2 size={16} />
                            </Button>
                          </span>
                        </div>
                      </div>
                    )}
                  </li>
                ))}
              </ol>
            ) : (
              <div
                className={cn(
                  "mx-6 mt-4 mb-6 grid min-h-60 place-content-center place-items-center gap-2 rounded-md border border-dashed p-4 text-center max-[690px]:m-3 [&_p]:text-muted-foreground [&_svg]:text-(--nav-selected-text)",
                  target === 0 && "border-muted-foreground/50"
                )}
              >
                <FileText size={30} aria-hidden="true" />
                <h3>试卷还没有题目</h3>
                <p>从题库拖入试题，或点击题目旁的「+」添加</p>
              </div>
            )}
          </ScrollArea>
        </section>
      </SplitPanel>
      {confirmation === "discard" && (
        <MessageDialog
          title="放弃修改？"
          type="warning"
          destructive
          content="当前试卷的修改尚未发布，关闭后将丢失本次修改。"
          cancelText="继续编辑"
          confirmText="放弃修改"
          onCancel={() => setConfirmation(undefined)}
          onConfirm={onClose}
        />
      )}
      {confirmation === "publish" && (
        <MessageDialog
          title={publishError ? "试卷发布失败" : "发布试卷？"}
          type={publishError ? "error" : "info"}
          content={`《${name.trim()}》共 ${items.length} 道题，总分 ${total} 分。`}
          confirmText={publishError ? "重新发布" : "确认发布"}
          cancelText={publishError ? "返回编辑" : "继续编辑"}
          loadingText="正在发布…"
          busy={busy}
          error={publishError}
          onCancel={() => setConfirmation(undefined)}
          onConfirm={publish}
        />
      )}
    </ProjectDialog>
  )
}
