"use client"
import Link from "next/link"
import { questionStudio } from "@/lib/dashboard-menu"

import { MessageDialog } from "@/components/dialog"
import { useWorkbenchAction } from "@/hooks/use-workbench-action"
import { QuestionImages, useQuestionImage } from "./question-images"
import { QuestionHTML } from "@/components/question-html"
import {
  emptyContent,
  contentText,
  QuestionEditor,
  blankIds,
  type QuestionEditorHandle,
  type QuestionContent,
} from "@learnify/question-editor"
import type { EditableQuestion } from "@/api/questions"
import { BlankAnswers } from "@/components/blank-answers"
import { DashboardContent } from "@/components/dashboard-content"

import { zodResolver } from "@hookform/resolvers/zod"
import { useController, useForm } from "react-hook-form"
import { errorMessage } from "@/api/client"
import { toast } from "@/components/ui/toast"
import { Fragment, useLayoutEffect, useRef, useState } from "react"
import {
  FilePenLine,
  ChevronLeft,
  ChevronRight,
  Pencil,
  Plus,
  Search as SearchIcon,
  Trash2,
  X,
} from "lucide-react"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { TreeSelect } from "@/components/tree-select"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
  FieldTitle,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { QuestionKind, QuestionPoints } from "@/src/generated/enums"
import { get, training, write, type Question, type KnowledgePoint } from "./api"
import {
  changeQuestionKind,
  type ChoiceEditor,
  questionFormSchema,
  studioQuestionSchema,
  encodeEditor,
  letter,
  makeRows,
  questionEditor,
} from "./question-form"
import {
  KindFilter,
  kindOptions,
  pointOptions,
  useUnsavedChanges,
} from "./shared"
import { QuestionListCard } from "./question-list-card"
import { QuestionImport } from "./question-import"

export function Questions() {
  const [search, setSearch] = useState("")
  const [kind, setKind] = useState("")
  const [point, setPoint] = useState("")
  const [editing, setEditing] = useState<EditableQuestion | null>()
  useWorkbenchAction((action) => {
    if (action === "new" && editing === undefined) setEditing(null)
  })
  const [importing, setImporting] = useState(false)
  const keyword = search.trim()
  const points = useResource<KnowledgePoint[]>(training + "/knowledge-points")
  const query = new URLSearchParams()
  if (keyword) query.set("keyword", keyword)
  if (kind) query.set("kind", kind)
  if (points.data?.some(({ id }) => String(id) === point))
    query.set("knowledgePointId", point)
  const list = useDashboardPagedList<Question>(training + "/questions?" + query)
  const names = new Map(points.data?.map(({ id, name }) => [id, name]))
  return (
    <DashboardContent className="grid content-start gap-3">
      {points.error && <ReadError error={points.error} retry={points.reload} />}
      <section aria-label="试题列表" className="min-w-0">
        <div
          data-slot="dashboard-toolbar"
          className="mb-3 flex flex-wrap items-center justify-between gap-2 rounded-md border bg-card p-3 md:mb-4 md:p-4"
        >
          <div className="flex min-w-0 flex-wrap items-center gap-2 max-[575px]:w-full">
            <div className="relative flex w-60 max-w-full items-center max-[575px]:w-full">
              <Input
                aria-label="搜索题干"
                placeholder="搜索题干"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="rounded-r-none pr-8"
              />
              {search && (
                <Button
                  size="icon-xs"
                  variant="ghost"
                  aria-label="清空搜索"
                  className="absolute right-9 max-md:right-11"
                  onClick={() => setSearch("")}
                >
                  <X />
                </Button>
              )}
              <Button
                variant="outline"
                size="icon"
                aria-label="搜索"
                className="-ml-px rounded-l-none"
                onClick={() => list.reload()}
              >
                <SearchIcon />
              </Button>
            </div>
            <div className="min-w-26 max-[575px]:flex-1 [&>button]:w-full">
              <KindFilter value={kind} onChange={setKind} />
            </div>
            <div className="w-44 max-w-full max-[575px]:min-w-0 max-[575px]:flex-1">
              <TreeSelect
                options={[
                  { value: "", label: "全部知识点" },
                  ...pointOptions(points.data ?? []),
                ]}
                value={point}
                onChange={setPoint}
                placeholder="知识点"
                searchPlaceholder="搜索知识点"
                emptyText="没有匹配的知识点"
              />
            </div>
          </div>
          <div className="ml-auto flex flex-wrap gap-2">
            <Button
              variant="outline"
              nativeButton={false}
              render={<Link href={questionStudio.href} />}
            >
              <FilePenLine />
              {questionStudio.title}
            </Button>
            <Button variant="outline" onClick={() => setImporting(true)}>
              批量导入
            </Button>
            <Button onClick={() => setEditing(null)}>新建试题</Button>
          </div>
        </div>
        {list.error ? (
          <ReadError error={list.error} retry={list.reload} />
        ) : (
          <>
            {list.rows.length ? (
              <ul className="grid gap-2" aria-busy={list.loading}>
                {list.rows.map((row) => (
                  <QuestionRow
                    key={row.id}
                    row={row}
                    names={names}
                    onEdit={async () => {
                      try {
                        setEditing(
                          await get<EditableQuestion>(
                            training + "/questions/" + row.id + "/source"
                          )
                        )
                      } catch (error) {
                        toast.add({
                          type: "error",
                          title: errorMessage(error, "读取试题失败"),
                        })
                      }
                    }}
                  />
                ))}
              </ul>
            ) : (
              <p
                role="status"
                className="grid min-h-40 place-items-center rounded-md border bg-card text-[13px] text-muted-foreground"
              >
                {list.loading
                  ? "正在加载…"
                  : query.size
                    ? "没有符合条件的试题"
                    : "暂无试题"}
              </p>
            )}
            {list.total > list.size && (
              <div className="flex justify-end py-3">
                <QuestionPagination list={list} />
              </div>
            )}
          </>
        )}
      </section>
      {editing !== undefined && (
        <QuestionImages value={editing?.images}>
          <EditQuestion
            question={editing}
            points={points.data ?? []}
            onClose={() => setEditing(undefined)}
            onSave={list.reload}
          />
        </QuestionImages>
      )}
      {importing && (
        <QuestionImport
          onClose={() => {
            setImporting(false)
            list.reload()
          }}
        />
      )}
    </DashboardContent>
  )
}

function QuestionPagination({
  list,
}: {
  list: ReturnType<typeof useDashboardPagedList<Question>>
}) {
  const { page, last, size, total, setPage, setSize, loading } = list
  const start = Math.max(1, Math.min(page - 2, last - 4))
  const pages = Array.from(
    new Set([
      1,
      ...Array.from({ length: Math.min(last, 5) }, (_, i) => start + i),
      last,
    ])
  )
  return (
    <nav
      aria-label="试题分页"
      className="flex flex-wrap items-center justify-end gap-1 text-sm"
    >
      <span className="mr-2">共 {total} 条</span>
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label="上一页"
        disabled={loading || page === 1}
        onClick={() => setPage(page - 1)}
      >
        <ChevronLeft />
      </Button>
      {pages.map((value, index) => (
        <Fragment key={value}>
          {index > 0 && value > pages[index - 1] + 1 && (
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={value < page ? "向前跳五页" : "向后跳五页"}
              disabled={loading}
              onClick={() =>
                setPage(
                  Math.max(1, Math.min(last, page + (value <= page ? -5 : 5)))
                )
              }
            >
              …
            </Button>
          )}
          <Button
            size="icon-sm"
            variant={value === page ? "outline" : "ghost"}
            aria-current={value === page ? "page" : undefined}
            aria-label={"第 " + value + " 页"}
            disabled={loading}
            onClick={() => setPage(value)}
          >
            {value}
          </Button>
        </Fragment>
      ))}
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label="下一页"
        disabled={loading || page === last}
        onClick={() => setPage(page + 1)}
      >
        <ChevronRight />
      </Button>
      <Select
        value={String(size)}
        onValueChange={(value) => {
          if (value) setSize(Number(value))
        }}
      >
        <SelectTrigger aria-label="每页条数">
          <SelectValue>{size} 条/页</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            {[10, 20, 50, 100].map((n) => (
              <SelectItem key={n} value={String(n)}>
                {n} 条/页
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    </nav>
  )
}

function QuestionRow({
  row,
  names,
  onEdit,
}: {
  row: Question
  names: ReadonlyMap<number, string>
  onEdit: () => void
}) {
  const [expanded, setExpanded] = useState(false)
  const [overflow, setOverflow] = useState(false)
  return (
    <li className="rounded-md border bg-card">
      <QuestionListCard
        kind={row.kind}
        options={row.options.map((o) => ({
          ...o,
          correct: row.answerKey?.optionIds?.includes(o.id),
        }))}
        stem={
          <>
            <div
              ref={(element) => {
                if (!element) return
                const observer = new ResizeObserver(() => {
                  // Compare both layouts at the same width. Inline formulas can
                  // overflow a line box even when the full stem is visible.
                  element.classList.add("line-clamp-3")
                  const collapsedHeight = element.getBoundingClientRect().height
                  element.classList.remove("line-clamp-3")
                  const fullHeight = element.getBoundingClientRect().height
                  element.classList.toggle("line-clamp-3", !expanded)
                  const canExpand = fullHeight > collapsedHeight
                  setOverflow(canExpand)
                  if (!canExpand) setExpanded(false)
                })
                observer.observe(element)
                return () => observer.disconnect()
              }}
              className={
                expanded
                  ? "wrap-anywhere whitespace-pre-wrap"
                  : "line-clamp-3 wrap-anywhere whitespace-pre-wrap"
              }
            >
              <QuestionHTML html={row.stem} />
            </div>
            {(overflow || expanded) && (
              <Button
                variant="link"
                size="sm"
                className="max-[575px]:min-h-11"
                aria-expanded={expanded}
                onClick={() => setExpanded(!expanded)}
              >
                {expanded ? "收起" : "展开"}
              </Button>
            )}
          </>
        }
        trailing={
          <Button
            variant="ghost"
            size="sm"
            className="text-muted-foreground max-[575px]:min-h-11"
            onClick={onEdit}
          >
            <Pencil data-icon="inline-start" />
            编辑
          </Button>
        }
      >
        {row.kind === QuestionKind.Essay &&
          (row.answerKey?.reference || row.gradingNotes) && (
            <dl className="grid gap-1 border-t pt-2 text-sm">
              {row.answerKey?.reference && (
                <>
                  <dt className="font-medium">参考答案</dt>
                  <dd>
                    <QuestionHTML html={row.answerKey?.reference} />
                  </dd>
                </>
              )}
              {row.gradingNotes && (
                <>
                  <dt className="font-medium">评分要点</dt>
                  <dd>
                    <QuestionHTML html={row.gradingNotes} />
                  </dd>
                </>
              )}
            </dl>
          )}
        <BlankAnswers ids={row.blankIds} settings={row.answerKey?.blanks} />
        {row.knowledgePointIds.length > 0 && (
          <p className="mt-2 flex items-baseline gap-2 border-t pt-2 text-xs text-muted-foreground">
            <span className="shrink-0 font-medium">知识点</span>
            {row.knowledgePointIds.map((id) => names.get(id) ?? id).join("、")}
          </p>
        )}
      </QuestionListCard>
    </li>
  )
}

export function EditQuestion({
  question,
  points,
  onClose,
  onSave,
  onDraft,
  score,
  suggestedTopic,
  nested,
}: {
  suggestedTopic?: string
  score?: number
  nested?: boolean
  onDraft?: (value: EditableQuestion, points: number) => void | Promise<void>
  question: EditableQuestion | null
  points: KnowledgePoint[]
  onClose: () => void
  onSave: () => void
}) {
  const studio = score !== undefined
  const [defaults] = useState(() => ({
    score: score ?? 1,
    stem: question?.stem ?? emptyContent(),
    blankSettings: question?.answerKey?.blanks ?? {},
    referenceAnswer: question?.answerKey?.reference ?? emptyContent(),
    gradingNotes: question?.gradingNotes ?? emptyContent(),
    explanation: question?.explanation ?? emptyContent(),
    ids: question?.knowledgePointIds?.map(String) ?? [],
    editor: questionEditor(question ?? undefined),
  }))
  const {
    control,
    register,
    setValue,
    setError,
    clearErrors,
    handleSubmit,
    formState: { errors, isDirty, isSubmitting: busy },
  } = useForm({
    resolver: studio
      ? zodResolver(studioQuestionSchema)
      : onDraft
        ? undefined
        : zodResolver(questionFormSchema),
    defaultValues: defaults,
    shouldFocusError: false,
  })
  const { field: editorField } = useController({ control, name: "editor" })
  const { field: stemField } = useController({ control, name: "stem" })
  const { field: explanationField } = useController({
    control,
    name: "explanation",
  })
  const { field: referenceField } = useController({
    control,
    name: "referenceAnswer",
  })
  const { field: notesField } = useController({ control, name: "gradingNotes" })
  const editor = editorField.value
  const { field: settingsField } = useController({
    control,
    name: "blankSettings",
  })
  const fillBlank = editor.type === QuestionKind.FillBlank
  const blankOrder = fillBlank ? blankIds(stemField.value.doc) : []
  const resolveAsset = useQuestionImage()
  const editorActions = useRef<QuestionEditorHandle>(null)
  const stemDrafts = useRef<{
    choice?: QuestionContent
    blank?: QuestionContent
  }>({})
  const previousChoice = useRef<ChoiceEditor | null>(null)
  function changeKind(kind: QuestionKind) {
    if (kind === editor.type) return
    const drafts = stemDrafts.current
    if ("rows" in editor) previousChoice.current = editor
    if (kind === QuestionKind.FillBlank) {
      drafts.choice = stemField.value
      stemField.onChange(drafts.blank ?? drafts.choice)
    } else if (fillBlank) {
      drafts.blank = stemField.value
      stemField.onChange(
        drafts.choice ?? (blankOrder.length ? emptyContent() : drafts.blank)
      )
    }
    update(
      kind === QuestionKind.FillBlank || kind === QuestionKind.Essay
        ? { type: kind }
        : changeQuestionKind(previousChoice.current, kind)
    )
    clearErrors("stem")
  }
  const { field: pointsField } = useController({ control, name: "ids" })
  const ids = pointsField.value
  useUnsavedChanges(isDirty)
  const [discard, setDiscard] = useState(false)
  const pending = useRef(false)
  const focusAfterValidation = useRef<(() => void) | null>(null)
  useLayoutEffect(() => {
    if (!busy && focusAfterValidation.current) {
      // The inputs are inert while the submission is in progress.
      focusAfterValidation.current()
      focusAfterValidation.current = null
    }
  }, [busy, errors])
  function close() {
    if (busy || pending.current) return
    if (isDirty) setDiscard(true)
    else onClose()
  }
  const save = (event: React.FormEvent<HTMLFormElement>) =>
    handleSubmit(
      async ({
        score,
        stem,
        explanation,
        editor,
        ids,
        blankSettings,
        referenceAnswer,
        gradingNotes,
      }) => {
        if (pending.current) return
        pending.current = true
        try {
          const encoded = encodeEditor(editor, blankSettings, referenceAnswer)
          const payload = {
            id: question?.id,
            updatedAt: question?.updatedAt,
            stem,
            explanation,
            ...(editor.type === QuestionKind.Essay && { gradingNotes }),
            knowledgePointIds: ids.map(Number),
            ...encoded,
          }
          if (onDraft) {
            await onDraft(
              {
                ...payload,
                id: "",
                updatedAt: "0001-01-01T00:00:00Z",
                options: ("options" in encoded
                  ? (encoded.options ?? [])
                  : []
                ).map((o) => ({ id: o.id ?? o.clientId!, content: o.content })),
              },
              score
            )
          } else {
            await write(training + "/questions", [payload])
          }
        } catch (error) {
          focusAfterValidation.current = () =>
            document.getElementById("exam-save-error")?.focus()
          setError("root.server", {
            message: errorMessage(error, "试题保存失败，请重试"),
          })
          return
        } finally {
          pending.current = false
        }
        if (!onDraft) toast.add({ title: "试题已保存", type: "success" })
        onSave()
        onClose()
      },
      (invalid) => {
        const first = invalid.score
          ? "exam-score"
          : invalid.stem
            ? "exam-stem"
            : invalid.referenceAnswer
              ? "exam-reference-answer"
              : invalid.gradingNotes
                ? "exam-grading-notes"
                : "exam-options"
        focusAfterValidation.current = () => {
          const container = document.getElementById(first)
          const input = container?.querySelector<HTMLElement>(
            '[contenteditable="true"], textarea'
          )
          const target = input ?? container
          target?.focus()
        }
      }
    )(event)
  function update(next: typeof editor) {
    setValue("editor", next, { shouldDirty: true })
    clearErrors("editor")
  }
  return (
    <ProjectDialog
      open
      backdropProps={nested ? nestedDialogBackdrop : undefined}
      title={question ? "编辑试题" : "新建试题"}
      size="xl"
      allowFullscreen
      closeOnEsc={!busy}
      showCloseButton={!busy}
      onOpenChange={(open, details) => {
        if (!open && details.reason !== "outside-press") close()
      }}
      footer={
        <>
          <Button variant="outline" onClick={close} disabled={busy}>
            取消
          </Button>
          <Button type="submit" form="exam-question" disabled={busy}>
            {busy
              ? "正在保存…"
              : studio
                ? "保存并采用"
                : onDraft
                  ? "应用到校对稿"
                  : "保存试题"}
          </Button>
        </>
      }
    >
      <form
        noValidate
        id="exam-question"
        className="mx-auto w-full max-w-4xl"
        onSubmit={save}
      >
        <FieldGroup>
          <div
            className={
              "grid items-start gap-4 border-b pb-4 " +
              (studio
                ? "sm:grid-cols-[minmax(0,2fr)_minmax(0,2fr)_6rem]"
                : "sm:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]")
            }
          >
            <Field
              className="min-w-0"
              role="radiogroup"
              aria-labelledby="exam-kind-label"
            >
              <FieldTitle id="exam-kind-label" className="leading-snug">
                题型
              </FieldTitle>
              <div className="grid w-full grid-cols-5">
                {kindOptions.map(([kind, label]) => (
                  <label
                    key={kind}
                    className="relative grid min-h-[var(--control-height,35px)] cursor-pointer place-items-center border border-input text-sm first:rounded-l-md last:rounded-r-md has-checked:z-1 has-checked:border-(--nav-selected-text) has-checked:text-(--nav-selected-text) has-focus-visible:ring-2 has-focus-visible:ring-ring [&+label]:-ml-px"
                  >
                    <input
                      type="radio"
                      className="sr-only"
                      name="exam-kind"
                      value={kind}
                      checked={editor.type === kind}
                      disabled={busy}
                      onChange={() => changeKind(kind)}
                    />
                    {label}
                  </label>
                ))}
              </div>
            </Field>
            <Field className="min-w-0">
              <FieldLabel htmlFor="exam-points">知识点</FieldLabel>
              <div
                data-selected={ids.length > 0 || undefined}
                className="grid items-center [&>#exam-points]:[grid-area:1/1] data-selected:[&>#exam-points]:h-full data-selected:[&>#exam-points]:justify-end data-selected:[&>#exam-points>span]:sr-only"
              >
                <TreeSelect
                  id="exam-points"
                  multiple
                  values={ids}
                  options={pointOptions(points)}
                  disabled={busy}
                  placeholder="选择一个或多个知识点"
                  searchPlaceholder="搜索知识点"
                  emptyText="没有匹配的知识点"
                  onValuesChange={pointsField.onChange}
                />
                {ids.length > 0 && (
                  <div className="pointer-events-none relative flex flex-wrap items-center gap-1 py-1 pr-14 pl-2 [grid-area:1/1]">
                    {ids.map((id) => {
                      const name =
                        points.find((point) => String(point.id) === id)?.name ??
                        id
                      return (
                        <span
                          key={id}
                          className="inline-flex max-w-full items-center gap-1 rounded-sm bg-muted pl-1.5 text-xs"
                        >
                          <span className="truncate">{name}</span>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon-xs"
                            className="pointer-events-auto size-5"
                            aria-label={"移除知识点" + name}
                            disabled={busy}
                            onClick={() => {
                              pointsField.onChange(
                                ids.filter((value) => value !== id)
                              )
                            }}
                          >
                            <X />
                          </Button>
                        </span>
                      )
                    })}
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-xs"
                      aria-label="清空知识点"
                      title="清空知识点"
                      disabled={busy}
                      className="pointer-events-auto absolute right-7"
                      onClick={() => {
                        pointsField.onChange([])
                      }}
                    >
                      <X />
                    </Button>
                  </div>
                )}
              </div>
              {suggestedTopic && !ids.length && (
                <p className="text-xs wrap-anywhere text-muted-foreground">
                  AI 建议「{suggestedTopic}」，尚未关联知识点
                </p>
              )}
            </Field>
            {studio && (
              <Field data-invalid={!!errors.score || undefined}>
                <FieldLabel htmlFor="exam-score">分值</FieldLabel>
                <Input
                  id="exam-score"
                  type="number"
                  min={1}
                  max={QuestionPoints.Max}
                  disabled={busy}
                  {...register("score", { valueAsNumber: true })}
                />
                {errors.score && (
                  <FieldError>{errors.score.message}</FieldError>
                )}
              </Field>
            )}
          </div>
          <Field data-invalid={!!errors.stem || undefined}>
            <FieldLabel htmlFor="exam-stem">
              题干
              <span aria-hidden="true" className="text-destructive">
                *
              </span>
            </FieldLabel>
            <div id="exam-stem" tabIndex={-1} inert={busy}>
              <QuestionEditor
                resolveAsset={resolveAsset}
                ariaLabel="题干"
                ariaInvalid={!!errors.stem}
                ariaDescribedBy={errors.stem ? "exam-stem-error" : undefined}
                role="stem"
                key={fillBlank ? "blank" : "choice"}
                actionsRef={editorActions}
                blankSettings={fillBlank ? settingsField.value : undefined}
                allowBlanks={fillBlank}
                hidePreviewButton={!fillBlank}
                value={stemField.value}
                onChange={(next, settings) => {
                  stemField.onChange(next)
                  if (fillBlank) {
                    settingsField.onChange(settings)
                  }
                }}
              />
            </div>
            {errors.stem && (
              <FieldError id="exam-stem-error">
                {errors.stem.message}
              </FieldError>
            )}
          </Field>
          {fillBlank ? (
            <Field inert={busy}>
              <div className="flex items-center justify-between gap-2">
                <strong className="text-sm">
                  {studio ? "填空答案（必填）" : "填空答案（选填）"}
                </strong>
                {blankOrder.length > 0 && (
                  <span className="text-sm text-muted-foreground">
                    {
                      blankOrder.filter((id) =>
                        settingsField.value[id]?.answer.trim()
                      ).length
                    }{" "}
                    / {blankOrder.length} 空已填写
                  </span>
                )}
              </div>
              {blankOrder.length ? (
                <>
                  <BlankAnswers
                    ids={blankOrder}
                    settings={settingsField.value}
                    onEdit={(id) => editorActions.current?.editBlank(id)}
                  />
                  <p className="text-xs text-muted-foreground">
                    {studio
                      ? "请为每个空位设置标准答案。"
                      : "所有空位都有标准答案时，全部答对才得分。缺少任一标准答案时，未启用 AI 阅卷的考试中作答即得满分，练习不计正确率。"}
                  </p>
                </>
              ) : (
                <p className="text-sm text-muted-foreground">
                  选中题干文字设为空位，或在光标处插入空位。
                </p>
              )}
            </Field>
          ) : editor.type === QuestionKind.Essay ? (
            <>
              <DocumentField
                id="exam-reference-answer"
                label={studio ? "参考答案（必填）" : "参考答案（选填）"}
                error={errors.referenceAnswer?.message}
                field={referenceField}
                busy={busy}
                hint="填写后，学员可在练习提交后对照。"
              />
              <DocumentField
                id="exam-grading-notes"
                label={studio ? "评分要点（必填）" : "评分要点（选填）"}
                error={errors.gradingNotes?.message}
                field={notesField}
                busy={busy}
                hint="供阅卷人使用。可按比例说明各要点的权重，以适用于不同卷面分值。"
              />
            </>
          ) : (
            <Field data-invalid={!!errors.editor || undefined}>
              <section
                role="group"
                id="exam-options"
                aria-labelledby="exam-options-title"
                aria-describedby={
                  errors.editor ? "exam-options-error" : undefined
                }
                tabIndex={-1}
                className="min-w-0"
              >
                <div className="mb-2 flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
                  <strong id="exam-options-title" className="text-sm">
                    选项与答案
                  </strong>
                  <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                    {studio ? "正确答案（必填）" : "正确答案（选填）"}
                    {editor.type === QuestionKind.MultipleChoice
                      ? studio
                        ? " · 至少选择两项"
                        : " · 如填写，至少选择两项"
                      : ""}
                    {editor.rows.some((row) => row.correct) && (
                      <Button
                        type="button"
                        size="sm"
                        variant="link"
                        disabled={busy}
                        onClick={() =>
                          update({
                            ...editor,
                            rows: editor.rows.map((row) => ({
                              ...row,
                              correct: false,
                            })),
                          })
                        }
                      >
                        清空答案
                      </Button>
                    )}
                  </div>
                </div>
                {!studio && !editor.rows.some((row) => row.correct) && (
                  <p className="mb-2 text-xs text-muted-foreground">
                    未设置正确答案时，未启用 AI
                    阅卷的考试中作答即得满分，练习不计正确率。
                  </p>
                )}
                <div className="grid gap-2">
                  {editor.rows.map((row, index) => (
                    <div
                      key={row.id}
                      data-correct={row.correct || undefined}
                      className="grid grid-cols-[24px_20px_minmax(0,1fr)_32px] items-center gap-2 rounded-md border bg-card p-1 data-correct:border-(--nav-selected-text)/40 data-correct:bg-(--nav-selected-bg) max-[575px]:grid-cols-[44px_16px_minmax(0,1fr)_44px] max-[575px]:gap-1"
                    >
                      <label className="relative grid min-h-8 place-items-center max-[575px]:min-h-11">
                        {editor.type === QuestionKind.MultipleChoice ? (
                          <Checkbox
                            aria-label={`将选项 ${letter(index)} 标为正确答案`}
                            checked={row.correct}
                            disabled={busy || !contentText(row.content).trim()}
                            onCheckedChange={(correct) =>
                              update({
                                ...editor,
                                rows: editor.rows.map((item) =>
                                  item === row ? { ...item, correct } : item
                                ),
                              })
                            }
                          />
                        ) : (
                          <Input
                            type="radio"
                            name="exam-correct"
                            className="size-4 shrink-0 appearance-auto p-0 accent-(--nav-selected-text) shadow-none"
                            aria-label={`将选项 ${letter(index)} 标为正确答案`}
                            checked={row.correct}
                            disabled={busy || !contentText(row.content).trim()}
                            onChange={() =>
                              update({
                                ...editor,
                                rows: editor.rows.map((item) => ({
                                  ...item,
                                  correct: item === row,
                                })),
                              })
                            }
                          />
                        )}
                      </label>
                      <span className="text-center text-sm font-semibold">
                        {letter(index)}
                      </span>
                      <div
                        className="min-w-0 has-[.qe-normal]:col-span-full has-[.qe-normal]:row-start-2"
                        inert={busy}
                      >
                        <QuestionEditor
                          resolveAsset={resolveAsset}
                          defaultMode="simple"
                          role="option"
                          hidePreviewButton
                          ariaLabel={`选项 ${letter(index)}`}
                          value={row.content}
                          onChange={(content) =>
                            update({
                              ...editor,
                              rows: editor.rows.map((item) =>
                                item === row
                                  ? {
                                      ...item,
                                      content,
                                      correct:
                                        item.correct &&
                                        !!contentText(content).trim(),
                                    }
                                  : item
                              ),
                            })
                          }
                        />
                      </div>
                      <Button
                        variant="ghost"
                        size="icon"
                        type="button"
                        className="col-start-4 row-start-1 max-[575px]:size-11"
                        aria-label={`删除选项 ${letter(index)}`}
                        disabled={busy || editor.rows.length <= 2}
                        onClick={() =>
                          update({
                            ...editor,
                            rows: editor.rows.filter((item) => item !== row),
                          })
                        }
                      >
                        <Trash2 />
                      </Button>
                    </div>
                  ))}
                </div>
                <Button
                  type="button"
                  variant="outline"
                  className="mt-2 border-dashed max-[575px]:min-h-11"
                  disabled={busy || editor.rows.length >= 26}
                  onClick={() =>
                    update({
                      ...editor,
                      rows: [...editor.rows, ...makeRows([""])],
                    })
                  }
                >
                  <Plus data-icon="inline-start" />
                  添加选项
                </Button>
              </section>
              {(!onDraft || studio) &&
                editor.type !== QuestionKind.TrueFalse && (
                  <FieldLabel>
                    <Checkbox
                      checked={!!editor.allowShuffle}
                      disabled={busy}
                      onCheckedChange={(allowShuffle) =>
                        update({ ...editor, allowShuffle })
                      }
                    />
                    允许考试时打乱选项
                  </FieldLabel>
                )}
              {errors.editor && (
                <FieldError id="exam-options-error">
                  {errors.editor.message}
                </FieldError>
              )}
            </Field>
          )}
          <DocumentField
            id="exam-explanation"
            label="解析（选填）"
            field={explanationField}
            busy={busy}
          />
          {errors.root?.server && (
            <FieldError id="exam-save-error" tabIndex={-1}>
              {errors.root.server.message}
            </FieldError>
          )}
        </FieldGroup>
      </form>
      {discard && (
        <MessageDialog
          title="放弃修改？"
          type="warning"
          destructive
          content="这道试题尚未保存，关闭后将丢失本次修改。"
          cancelText="继续编辑"
          confirmText="放弃修改"
          onCancel={() => setDiscard(false)}
          onConfirm={onClose}
        />
      )}
    </ProjectDialog>
  )
}

function DocumentField({
  id,
  label,
  field,
  busy,
  hint,
  error,
}: {
  error?: string
  id: string
  label: string
  field: { value: QuestionContent; onChange: (value: QuestionContent) => void }
  busy: boolean
  hint?: string
}) {
  const resolveAsset = useQuestionImage()
  return (
    <Field>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <div id={id} tabIndex={-1} inert={busy}>
        <QuestionEditor
          resolveAsset={resolveAsset}
          role="explanation"
          ariaLabel={label}
          ariaDescribedBy={hint ? id + "-message" : undefined}
          value={field.value}
          onChange={field.onChange}
          hidePreviewButton
        />
      </div>
      {error && <FieldError>{error}</FieldError>}
      {hint && (
        <p id={id + "-message"} className="text-xs text-muted-foreground">
          {hint}
        </p>
      )}
    </Field>
  )
}
