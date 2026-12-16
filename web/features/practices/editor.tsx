"use client"

import { MessageDialog } from "@/components/dialog"
import { useId, useState, type CSSProperties, type DragEvent } from "react"
import {
  ArrowDown,
  ArrowUp,
  Check,
  GripVertical,
  Info,
  Trash2,
} from "lucide-react"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { TreeSelect } from "@/components/tree-select"
import {
  departmentOptions,
  departmentTree,
} from "@/features/people/department-tree"
import { OptionCombobox } from "@/components/option-combobox"
import { ProjectDialog } from "@/components/project-dialog"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm, useController } from "react-hook-form"
import { FieldError } from "@/components/ui/field"
import { requiredText } from "@/lib/account-validation"

import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"
import {
  QuestionContent,
  questionRowClass,
  dragHandleClass,
  dropBeforeClass,
  dropAfterClass,
} from "@/features/exams/question-rows"
import { training, write, type Question } from "@/features/exams/api"
import { SplitPanel } from "@/components/split-panel"
import { Separator } from "@/components/ui/separator"
import { ScrollArea } from "@/components/ui/scroll-area"
import { QuestionBank } from "@/features/exams/question-bank"
import {
  useAction,
  useDebouncedValue,
  useUnsavedChanges,
} from "@/features/exams/shared"
import { emptyAudience, management, useAudienceSources } from "./api"
import { PracticeAudienceScope } from "./audience"
import { deadline, type Audience, type Detail } from "./types"

function hasAudience(value: Audience) {
  return value.all || !!value.users.length || !!value.departments.length
}

const requiredMark = (
  <span aria-hidden="true" className="text-destructive">
    *
  </span>
)

function SettingChoice({
  labels,
  second,
  change,
  disabled,
}: {
  labels: [string, string]
  second: boolean
  change: (second: boolean) => void
  disabled: boolean
}) {
  const name = useId()
  return (
    <div className="flex flex-wrap gap-x-5 gap-y-1">
      {labels.map((label, index) => (
        <label
          key={label}
          className="flex min-h-11 items-center gap-2 text-sm sm:min-h-8"
        >
          <input
            type="radio"
            name={name}
            checked={second === (index === 1)}
            onChange={() => change(index === 1)}
            disabled={disabled}
            className="size-4 accent-primary"
          />
          {label}
        </label>
      ))}
    </div>
  )
}

function InviteAudienceFields({
  value,
  change,
  disabled,
  ...source
}: ReturnType<typeof useAudienceSources> & {
  value: Audience
  change: (value: Audience) => void
  disabled: boolean
}) {
  return (
    <FieldSet>
      <FieldLegend>参与范围</FieldLegend>
      <SettingChoice
        labels={["指定人员 / 部门", "所有用户"]}
        second={value.all}
        change={(all) => change({ ...value, all })}
        disabled={disabled}
      />
      {!value.all && (
        <>
          {!source.sources && !source.error && (
            <p role="status" className="text-sm text-muted-foreground">
              正在加载人员和部门…
            </p>
          )}
          {source.error && (
            <ReadError error={source.error} retry={source.reload} />
          )}
          <div className="grid min-w-0 items-start gap-4 sm:grid-cols-2">
            <Field className="min-w-0">
              <FieldLabel htmlFor="practice-users">按人员邀请</FieldLabel>
              <OptionCombobox
                id="practice-users"
                multiple
                options={
                  source.sources?.people.map(({ id, name }) => ({
                    value: id,
                    label: name,
                  })) ?? []
                }
                values={value.users}
                disabled={disabled || !source.sources}
                placeholder="搜索并选择人员"
                onValuesChange={(users) => change({ ...value, users })}
              />
            </Field>
            <Field className="min-w-0">
              <FieldLabel htmlFor="practice-departments">按部门邀请</FieldLabel>
              <TreeSelect
                id="practice-departments"
                multiple
                options={departmentOptions(
                  departmentTree(source.sources?.departments ?? [])
                )}
                searchPlaceholder="搜索部门"
                emptyText="未找到部门"
                values={value.departments.map(String)}
                disabled={disabled || !source.sources}
                placeholder="搜索并选择部门"
                onValuesChange={(ids) =>
                  change({ ...value, departments: ids.map(Number) })
                }
              />
            </Field>
          </div>
        </>
      )}
    </FieldSet>
  )
}

export function Invite({
  id,
  close,
  saved,
}: {
  id: number
  close: () => void
  saved: () => void
}) {
  const [value, change] = useState(emptyAudience)
  const source = useAudienceSources()
  const { run, busy } = useAction()
  return (
    <ProjectDialog
      open
      title="补邀练习人员"
      closeOnEsc={!busy}
      showCloseButton={!busy}
      onOpenChange={(open, details) => {
        if (!open && !busy && details.reason !== "outside-press") close()
      }}
      footer={
        <>
          <Button variant="outline" disabled={busy} onClick={close}>
            取消
          </Button>
          <Button
            disabled={busy || !hasAudience(value)}
            onClick={() =>
              run(async () => {
                await write(`${management}/${id}/invite`, value)
                saved()
              }, "已补邀")
            }
          >
            {busy ? "正在邀请…" : "确认补邀"}
          </Button>
        </>
      }
    >
      <p className="text-muted-foreground">
        补邀仅追加新的参与人员或部门，不会移除已有的参与范围。
      </p>
      <InviteAudienceFields
        {...source}
        value={value}
        change={change}
        disabled={busy}
      />
    </ProjectDialog>
  )
}

function localDateTime(value?: string | null) {
  if (!value) return ""
  const date = new Date(value)
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16)
}

const practiceSchema = (
  originalEnd?: string | null,
  publishedAt?: string | null
) =>
  z
    .object({
      title: requiredText("请先填写练习名称"),
      end: z.string(),
      hasDeadline: z.boolean(),
      allowStudy: z.boolean(),
      audience: z.custom<Audience>(),
      count: z.number(),
      publish: z.boolean(),
    })
    .superRefine((value, ctx) => {
      if (value.hasDeadline && !Number.isFinite(Date.parse(value.end))) {
        ctx.addIssue({
          code: "custom",
          path: ["end"],
          message: "请选择具体的截止时间，或切换为长期有效",
        })
      } else if (
        value.publish &&
        value.hasDeadline &&
        Date.parse(
          originalEnd && value.end === localDateTime(originalEnd)
            ? originalEnd
            : value.end
        ) <= (publishedAt ? Date.parse(publishedAt) : Date.now())
      ) {
        ctx.addIssue({
          code: "custom",
          path: ["end"],
          message: publishedAt
            ? "截止时间须晚于发布时间"
            : "截止时间须晚于当前时间",
        })
      }
      if (value.publish && !hasAudience(value.audience))
        ctx.addIssue({
          code: "custom",
          path: ["audience"],
          message: "请选择所有用户，或至少选择一名人员或一个部门",
        })
      if (value.publish && !value.count)
        ctx.addIssue({
          code: "custom",
          path: ["count"],
          message: "发布前请至少选择一道练习题目",
        })
    })

export function PracticeEditor({
  initial,
  close,
  saved,
}: {
  initial?: Detail
  close: () => void
  saved: () => void
}) {
  const [step, setStep] = useState(0)
  const {
    control,
    setValue,
    trigger,
    getFieldState,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm({
    mode: "onChange",
    resolver: zodResolver(
      practiceSchema(initial?.deadlineAt, initial?.publishedAt)
    ),
    defaultValues: {
      title: initial?.title ?? "",
      end: localDateTime(initial?.deadlineAt),
      hasDeadline: !!initial?.deadlineAt,
      allowStudy: initial ? initial.allowStudy : true,
      audience: initial?.audience ?? emptyAudience(),
      count: initial?.items.length ?? 0,
      publish: false,
    },
  })
  const {
    field: { value: title, onChange: setTitle },
  } = useController({ control, name: "title" })
  const {
    field: { value: end, onChange: setEnd },
  } = useController({ control, name: "end" })
  const {
    field: { value: hasDeadline, onChange: setHasDeadline },
  } = useController({ control, name: "hasDeadline" })
  const {
    field: { value: audience, onChange: setAudience },
  } = useController({ control, name: "audience" })
  const {
    field: { value: allowStudy, onChange: setAllowStudy },
  } = useController({ control, name: "allowStudy" })
  const [description, setDescription] = useState(initial?.description ?? "")
  const [items, setItems] = useState<Question[]>(initial?.items ?? [])
  const [confirm, setConfirm] = useState<"discard" | "clear">()
  const [search, setSearch] = useState("")
  const [kind, setKind] = useState("")
  const [drag, setDrag] = useState<{
    question: Question
    source: "bank" | "selected"
  }>()
  const [dropIndex, setDropIndex] = useState<number>()
  const { run, busy } = useAction()
  const source = useAudienceSources()
  const keyword = useDebouncedValue(search.trim())
  const query = new URLSearchParams({ keyword })
  if (kind) query.set("kind", kind)
  const bank = useDashboardPagedList<Question>(
    `${training}/practice-questions?${query}`,
    50
  )
  const selected = new Set(items.map(({ id }) => id))
  const initialEnd = localDateTime(initial?.deadlineAt)
  const deadlineAt =
    hasDeadline && Number.isFinite(Date.parse(end))
      ? end === initialEnd && initial?.deadlineAt
        ? initial.deadlineAt
        : new Date(end).toISOString()
      : null
  function minimumEnd() {
    if (initial?.publishedAt) {
      const published = new Date(initial.publishedAt)
      published.setMinutes(published.getMinutes() + 1, 0, 0)
      return localDateTime(published.toISOString())
    }
    const now = new Date()
    // An existing deadline may include seconds that the minute picker hides.
    if (
      initial?.deadlineAt &&
      Date.parse(initial.deadlineAt) > now.getTime() &&
      initialEnd === localDateTime(now.toISOString())
    )
      return initialEnd
    now.setMinutes(now.getMinutes() + 1, 0, 0)
    return localDateTime(now.toISOString())
  }

  const dirty =
    title !== (initial?.title ?? "") ||
    description !== (initial?.description ?? "") ||
    hasDeadline !== !!initial?.deadlineAt ||
    allowStudy !== (initial ? initial.allowStudy : true) ||
    (hasDeadline && end !== initialEnd) ||
    items.map(({ id }) => id).join(",") !==
      (initial?.items ?? []).map(({ id }) => id).join(",") ||
    JSON.stringify(audience) !==
      JSON.stringify(initial?.audience ?? emptyAudience())
  useUnsavedChanges(dirty)
  const missing = [
    !title.trim() && "练习名称",
    !hasAudience(audience) && "参与范围",
    !items.length && "练习题目",
  ].filter(Boolean)

  function closeEditor() {
    if (busy) return
    if (dirty) setConfirm("discard")
    else close()
  }

  async function goToStep(next: number) {
    if (step === 0 && next > 0) {
      setValue("publish", true)
      const fields = ["title", "end", "audience"] as const
      if (!(await trigger([...fields]))) {
        const first = fields.find((field) => getFieldState(field).invalid)
        document.getElementById("practice-" + first)?.focus()
        return
      }
    }
    setStep(next)
  }

  function save(publish: boolean) {
    setValue("publish", publish)
    setValue("count", items.length)
    void handleSubmit(
      () =>
        run(
          async () => {
            await write(
              initial ? `${management}/${initial.id}` : management,
              {
                title: title.trim(),
                description,
                allowStudy,
                deadlineAt,
                updatedAt: initial?.updatedAt,
                publish,
                audience,
                questionIds: items.map(({ id }) => id),
              },
              initial ? "put" : "post"
            )
            saved()
          },
          initial?.publishedAt
            ? "练习已保存"
            : publish
              ? "练习已发布"
              : "已保存草稿",
          (message) => setError("root.server", { message })
        ),
      (invalid) => {
        const first = invalid.title
          ? "title"
          : invalid.end
            ? "end"
            : invalid.audience
              ? "audience"
              : "count"
        setStep(first === "count" ? 1 : 0)
        requestAnimationFrame(() =>
          document.getElementById("practice-" + first)?.focus()
        )
      }
    )()
  }

  function insert(question: Question, to: number, source: "bank" | "selected") {
    setItems((current) => {
      const from = current.findIndex(({ id }) => question.id === id)
      if (source === "bank" && from >= 0) return current
      if (source === "selected" && (from < 0 || from === to || from + 1 === to))
        return current
      const next = [...current]
      if (from >= 0) next.splice(from, 1)
      next.splice(from >= 0 && from < to ? to - 1 : to, 0, question)
      return next
    })
  }

  function startDrag(
    event: DragEvent,
    question: Question,
    source: "bank" | "selected"
  ) {
    event.dataTransfer.effectAllowed = source === "bank" ? "copy" : "move"
    event.dataTransfer.setData("text/plain", String(question.id))
    setDrag({ question, source })
  }

  function endDrag() {
    setDrag(undefined)
    setDropIndex(undefined)
  }

  function dropZone(
    index: number | ((event: DragEvent<HTMLElement>) => number)
  ) {
    const position = (event: DragEvent<HTMLElement>) =>
      typeof index === "function" ? index(event) : index
    return {
      onDragOver(event: DragEvent<HTMLElement>) {
        if (!drag || busy) return
        event.preventDefault()
        event.stopPropagation()
        event.dataTransfer.dropEffect = drag.source === "bank" ? "copy" : "move"
        setDropIndex(position(event))
      },
      onDrop(event: DragEvent<HTMLElement>) {
        if (!drag || busy) return
        event.preventDefault()
        event.stopPropagation()
        insert(drag.question, position(event), drag.source)
        endDrag()
      },
    }
  }

  return (
    <ProjectDialog
      open
      defaultFullscreen
      allowFullscreen
      title={initial ? "编辑练习" : "新建练习"}
      headerClassName={cn("border-b", step > 0 && "-mb-px")}
      headerCenter={
        <nav aria-label="练习编辑步骤">
          <ol className="flex items-center @min-[32rem]/dialog:gap-2">
            {["基础信息", `选择题目 (${items.length})`, "预览确认"].map(
              (label, index) => {
                const active = step === index
                const previous = step > index
                return (
                  <li
                    key={index}
                    className="flex items-center @min-[32rem]/dialog:gap-2"
                  >
                    {index > 0 && (
                      <Separator
                        aria-hidden="true"
                        className={cn(
                          "hidden @min-[32rem]/dialog:block data-horizontal:w-4",
                          index <= step && "bg-primary/30"
                        )}
                      />
                    )}
                    <Button
                      type="button"
                      size="lg"
                      variant="ghost"
                      className={cn(
                        "h-auto min-h-11 flex-col gap-1 px-2 text-xs @min-[32rem]/dialog:min-h-9 @min-[32rem]/dialog:flex-row @min-[32rem]/dialog:gap-2 @min-[32rem]/dialog:px-3 @min-[32rem]/dialog:text-sm",
                        active
                          ? "bg-[var(--nav-selected-bg)] font-semibold text-[var(--nav-selected-text)] hover:bg-[var(--nav-selected-bg)] hover:text-[var(--nav-selected-text)] dark:hover:bg-[var(--nav-selected-bg)]"
                          : !previous && "text-muted-foreground"
                      )}
                      aria-current={active ? "step" : undefined}
                      disabled={busy}
                      onClick={() => void goToStep(index)}
                    >
                      <span
                        aria-hidden="true"
                        className={cn(
                          "grid size-[22px] shrink-0 place-items-center rounded-md border text-xs",
                          active &&
                            "border-primary bg-primary text-primary-foreground",
                          previous &&
                            "border-transparent bg-[var(--nav-selected-bg)] text-[var(--nav-selected-text)]"
                        )}
                      >
                        {previous ? <Check /> : index + 1}
                      </span>
                      {label}
                    </Button>
                  </li>
                )
              }
            )}
          </ol>
        </nav>
      }
      headerActions={
        dirty && (
          <span className="text-xs text-muted-foreground">未保存修改</span>
        )
      }
      footerClassName="px-4 sm:px-6"
      size="xxl"
      contentClassName="h-[min(52rem,calc(100dvh-2rem))]"
      closeOnEsc={!busy}
      showCloseButton={!busy}
      bodyScrollable={false}
      bodyClassName="flex flex-col overflow-hidden"
      onOpenChange={(open, details) => {
        if (!open && details.reason !== "outside-press") closeEditor()
      }}
      footer={
        <div
          className={cn(
            "mx-auto flex w-full flex-wrap items-center justify-between gap-2",
            step === 0 && "max-w-2xl"
          )}
        >
          <p className="mr-auto self-center text-sm text-muted-foreground">
            已选 {items.length} 题 ·{" "}
            {audience.all
              ? "所有用户"
              : hasAudience(audience)
                ? `点名 ${audience.users.length} 人 · 已选 ${audience.departments.length} 个部门`
                : "未设置参与范围"}
          </p>
          <div className="ml-auto flex flex-wrap justify-end gap-2">
            <Button variant="outline" disabled={busy} onClick={closeEditor}>
              取消
            </Button>
            {step > 0 && (
              <Button
                variant="outline"
                disabled={busy}
                onClick={() => setStep(step - 1)}
              >
                上一步
              </Button>
            )}
            {(!initial?.publishedAt || step < 2) && (
              <Button
                variant="outline"
                disabled={busy}
                onClick={() => save(!!initial?.publishedAt)}
              >
                {busy
                  ? "正在保存…"
                  : initial?.publishedAt
                    ? "保存修改"
                    : "保存草稿"}
              </Button>
            )}
            {step < 2 ? (
              <Button disabled={busy} onClick={() => void goToStep(step + 1)}>
                下一步
              </Button>
            ) : (
              <Button disabled={busy} onClick={() => save(true)}>
                {busy
                  ? "正在保存…"
                  : initial?.publishedAt
                    ? "保存修改"
                    : "发布练习"}
              </Button>
            )}
          </div>
        </div>
      }
    >
      <FieldError>{errors.root?.server?.message}</FieldError>
      {step === 0 && (
        <div className="min-h-0 flex-1 overflow-y-auto bg-[color-mix(in_srgb,var(--nav-selected-bg)_45%,var(--background))] px-4 py-6 sm:px-6 @min-[48rem]/dialog:py-12 dark:bg-background">
          <div className="mx-auto grid max-w-270 items-start gap-6 @min-[48rem]/dialog:grid-cols-2">
            <Card className="min-w-0 ring-0 [--card-spacing:--spacing(6)]">
              <CardHeader>
                <CardTitle className="font-semibold">练习内容</CardTitle>
              </CardHeader>
              <CardContent>
                <FieldGroup className="gap-6">
                  <Field data-invalid={!!errors.title}>
                    <FieldLabel className="gap-1" htmlFor="practice-title">
                      练习名称{requiredMark}
                    </FieldLabel>
                    <Input
                      id="practice-title"
                      aria-invalid={!!errors.title}
                      aria-describedby={errors.title && "practice-title-error"}
                      placeholder="请输入练习名称"
                      className="h-9"
                      required
                      maxLength={100}
                      disabled={busy}
                      value={title}
                      onChange={(event) => setTitle(event.target.value)}
                    />
                    <FieldError id="practice-title-error">
                      {errors.title?.message}
                    </FieldError>
                  </Field>
                  <Field>
                    <FieldLabel htmlFor="practice-description">
                      练习说明
                    </FieldLabel>
                    <Textarea
                      id="practice-description"
                      rows={3}
                      placeholder="请输入练习说明（选填）"
                      className="min-h-22"
                      value={description}
                      disabled={busy}
                      onChange={(event) => setDescription(event.target.value)}
                    />
                  </Field>
                  <Separator />
                  <Field orientation="horizontal" className="min-h-6">
                    <FieldLabel htmlFor="practice-allow-study">
                      允许背题
                    </FieldLabel>
                    <Switch
                      id="practice-allow-study"
                      checked={allowStudy}
                      disabled={busy}
                      onCheckedChange={setAllowStudy}
                    />
                  </Field>
                </FieldGroup>
              </CardContent>
            </Card>
            <div className="grid min-w-0 gap-4">
              <Card className="min-w-0 p-6 ring-0">
                <FieldSet className="min-w-0">
                  <FieldLegend className="mb-4 font-semibold">
                    开放时间
                  </FieldLegend>
                  <SettingChoice
                    labels={["长期有效", "指定截止时间"]}
                    second={hasDeadline}
                    change={setHasDeadline}
                    disabled={busy}
                  />
                  {hasDeadline && (
                    <Field data-invalid={!!errors.end}>
                      <FieldLabel className="gap-1" htmlFor="practice-end">
                        截止时间{requiredMark}
                      </FieldLabel>
                      <Input
                        required
                        id="practice-end"
                        aria-invalid={!!errors.end}
                        aria-describedby={
                          errors.end ? "practice-end-error" : undefined
                        }
                        type="datetime-local"
                        className="h-9 w-full max-w-68"
                        min={minimumEnd()}
                        onFocus={(event) => {
                          event.currentTarget.min = minimumEnd()
                        }}
                        value={end}
                        disabled={busy}
                        onChange={(event) => setEnd(event.target.value)}
                      />
                      <FieldError id="practice-end-error">
                        {errors.end?.message}
                      </FieldError>
                    </Field>
                  )}
                </FieldSet>
              </Card>
              <Card
                id="practice-audience"
                className="min-w-0 p-6 ring-0"
                tabIndex={-1}
                aria-describedby={errors.audience && "practice-audience-error"}
              >
                <FieldSet>
                  <FieldLegend className="mb-4 font-semibold">
                    参与范围{requiredMark}
                  </FieldLegend>
                  <SettingChoice
                    labels={["指定人员 / 部门", "所有用户"]}
                    second={audience.all}
                    change={(all) => setAudience({ ...audience, all })}
                    disabled={busy}
                  />
                  {!audience.all && <Separator />}
                  <PracticeAudienceScope
                    audience={audience}
                    source={source}
                    change={setAudience}
                    disabled={busy}
                  />
                </FieldSet>
                <FieldError id="practice-audience-error">
                  {errors.audience?.message}
                </FieldError>
              </Card>
            </div>
          </div>
        </div>
      )}
      {step === 1 && (
        <SplitPanel
          resizeLabel="调整题库宽度"
          className="min-h-0 flex-1 border-t bg-card"
          left={
            <QuestionBank
              list={bank}
              search={search}
              setSearch={setSearch}
              kind={kind}
              setKind={setKind}
              added={selected}
              disabled={busy}
              target="练习"
              onAdd={(question) => insert(question, items.length, "bank")}
              onDragStart={(event, question) =>
                startDrag(event, question, "bank")
              }
              onDragEnd={endDrag}
            />
          }
        >
          <section
            id="practice-count"
            tabIndex={-1}
            aria-describedby={
              errors.count && !items.length ? "practice-count-error" : undefined
            }
            aria-label="已选题目"
            className={cn(
              "@container min-h-0 min-w-0 overflow-hidden [--paper-number-width:3ch] motion-safe:transition-colors",
              dropIndex !== undefined && "bg-muted/60"
            )}
            {...dropZone(items.length)}
            onDragLeave={(event) => {
              if (
                !(event.relatedTarget instanceof Node) ||
                !event.currentTarget.contains(event.relatedTarget)
              )
                setDropIndex(undefined)
            }}
          >
            <ScrollArea className="h-full">
              {!items.length && (
                <FieldError id="practice-count-error">
                  {errors.count?.message}
                </FieldError>
              )}
              <div className="flex h-16 items-center justify-between gap-2 px-6 max-[690px]:px-3">
                <h2 className="font-semibold">已选题目（{items.length}）</h2>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!items.length || busy}
                  onClick={() => setConfirm("clear")}
                >
                  清空
                </Button>
              </div>
              <Separator />
              {items.length ? (
                <ol className="px-3 pb-4 pointer-fine:px-0">
                  {items.map((question, index) => (
                    <li
                      key={question.id}
                      className={cn(
                        questionRowClass,
                        "group/question pointer-fine:ps-12 pointer-fine:pe-6",
                        dropIndex === index && dropBeforeClass,
                        dropIndex === items.length &&
                          index === items.length - 1 &&
                          dropAfterClass
                      )}
                      {...dropZone((event) => {
                        const rect = event.currentTarget.getBoundingClientRect()
                        return event.clientY < rect.top + rect.height / 2
                          ? index
                          : index + 1
                      })}
                    >
                      <span
                        data-question-content
                        className="leading-6 font-semibold tabular-nums"
                      >
                        {index + 1}.
                      </span>
                      <QuestionContent
                        kind={question.kind}
                        stem={question.stem}
                        options={question.options}
                      />
                      <div className="flex flex-wrap items-center gap-1 @max-[640px]:col-start-2 pointer-fine:pointer-events-none pointer-fine:absolute pointer-fine:start-1 pointer-fine:top-2 pointer-fine:z-10 pointer-fine:flex-col pointer-fine:rounded-md pointer-fine:bg-card pointer-fine:opacity-0 pointer-fine:group-focus-within/question:pointer-events-auto pointer-fine:group-focus-within/question:opacity-100 pointer-fine:group-hover/question:pointer-events-auto pointer-fine:group-hover/question:opacity-100">
                        <span
                          draggable={!busy}
                          title="拖动排序"
                          className={dragHandleClass}
                          onDragStart={(event) =>
                            startDrag(event, question, "selected")
                          }
                          onDragEnd={endDrag}
                        >
                          <GripVertical className="size-4" />
                        </span>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          title="上移"
                          aria-label={`上移第 ${index + 1} 题`}
                          disabled={busy || !index}
                          onClick={() =>
                            insert(question, index - 1, "selected")
                          }
                        >
                          <ArrowUp />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          title="下移"
                          aria-label={`下移第 ${index + 1} 题`}
                          disabled={busy || index === items.length - 1}
                          onClick={() =>
                            insert(question, index + 2, "selected")
                          }
                        >
                          <ArrowDown />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          title="移除"
                          aria-label={`移除第 ${index + 1} 题`}
                          disabled={busy}
                          onClick={() =>
                            setItems((current) =>
                              current.filter(({ id }) => id !== question.id)
                            )
                          }
                        >
                          <Trash2 />
                        </Button>
                      </div>
                    </li>
                  ))}
                </ol>
              ) : (
                <div
                  className={cn(
                    "mx-6 mt-4 mb-6 grid min-h-60 place-content-center gap-2 rounded-md border border-dashed p-4 text-center max-[690px]:m-3",
                    dropIndex === 0 && "border-muted-foreground/50"
                  )}
                  {...dropZone(0)}
                >
                  <p>暂未选择题目</p>
                  <p className="text-muted-foreground">
                    从题库拖入试题，或点击题目旁的「+」添加
                  </p>
                </div>
              )}
            </ScrollArea>
          </section>
        </SplitPanel>
      )}
      {step === 2 && (
        <ScrollArea className="[container-type:size] min-h-0 flex-1 border-t bg-[color-mix(in_srgb,var(--nav-selected-bg)_45%,var(--background))] dark:bg-background">
          <div className="mx-auto grid max-w-282 items-start gap-6 px-4 py-6 sm:px-6 @min-[48rem]/dialog:grid-cols-[minmax(0,1fr)_minmax(14rem,27.22%)] @min-[48rem]/dialog:pt-9 @min-[48rem]/dialog:pb-7">
            <Card className="min-w-0 gap-0 py-0 ring-0 @min-[48rem]/dialog:min-h-[calc(100cqh-4rem)]">
              <article aria-label="练习预览" className="@container">
                <header className="flex flex-col gap-3 px-4 py-6 sm:px-8">
                  <div className="flex items-start justify-between gap-4">
                    <h2 className="min-w-0 text-2xl font-semibold wrap-anywhere">
                      {title.trim() || "未命名练习"}
                    </h2>
                    <Badge
                      variant="secondary"
                      className="mt-1 rounded-sm bg-[var(--nav-selected-bg)] text-[var(--nav-selected-text)] tabular-nums"
                    >
                      {items.length} 题
                    </Badge>
                  </div>
                  {description && (
                    <p className="wrap-anywhere whitespace-pre-wrap text-muted-foreground">
                      {description}
                    </p>
                  )}
                </header>
                <Separator />
                {!!missing.length && (
                  <div className="mx-6 mt-4 flex flex-wrap items-center justify-between gap-2 rounded-md border p-3 text-muted-foreground max-[690px]:mx-3">
                    <p>发布前还需完善：{missing.join("、")}</p>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() =>
                        setStep(!title.trim() || !hasAudience(audience) ? 0 : 1)
                      }
                    >
                      去完善
                    </Button>
                  </div>
                )}
                {items.length ? (
                  <ol
                    className="pt-2 pb-4"
                    style={
                      {
                        "--paper-number-width": `${Math.max(2, String(items.length).length) + 1}ch`,
                      } as CSSProperties
                    }
                  >
                    {items.map((question, index) => (
                      <li
                        key={question.id}
                        className={cn(
                          questionRowClass,
                          "border-transparent px-6 max-[690px]:px-3"
                        )}
                      >
                        {index > 0 && (
                          <Separator
                            aria-hidden
                            className="absolute inset-x-6 -top-px max-[690px]:inset-x-3 data-horizontal:w-auto"
                          />
                        )}
                        <span className="leading-6 font-semibold tabular-nums">
                          {index + 1}.
                        </span>
                        <QuestionContent
                          kind={question.kind}
                          stem={question.stem}
                          options={question.options}
                        />
                      </li>
                    ))}
                  </ol>
                ) : (
                  <p className="px-6 py-4 text-muted-foreground max-[690px]:px-3">
                    暂未选择题目
                  </p>
                )}
              </article>
            </Card>
            <Card className="min-w-0 gap-0 py-0 ring-0 [--card-spacing:--spacing(5)]">
              <CardHeader className="py-5">
                <h2 className="text-base font-semibold">练习设置</h2>
              </CardHeader>
              <Separator />
              <CardContent className="flex flex-col gap-3 pt-4 pb-5">
                <dl className="flex flex-col divide-y">
                  <div className="flex flex-col gap-1 pb-3">
                    <dt className="text-muted-foreground">截止时间</dt>
                    <dd className="font-medium wrap-anywhere tabular-nums">
                      {deadline(deadlineAt)}
                    </dd>
                  </div>
                  <div className="flex flex-col gap-1 py-3">
                    <dt className="text-muted-foreground">背题模式</dt>
                    <dd className="font-medium">
                      {allowStudy ? "允许" : "关闭"}
                    </dd>
                  </div>
                  <div className="flex min-w-0 flex-col gap-1 pt-3">
                    <dt className="text-muted-foreground">参与范围</dt>
                    <dd className="min-w-0">
                      <PracticeAudienceScope
                        audience={audience}
                        source={source}
                        disabled={busy}
                      />
                    </dd>
                  </div>
                </dl>
                {initial?.publishedAt && (
                  <>
                    <Separator />
                    <p className="flex items-start gap-2 text-sm text-muted-foreground">
                      <Info aria-hidden className="mt-0.5 size-4 shrink-0" />
                      保存后，修改立即生效
                    </p>
                  </>
                )}
              </CardContent>
            </Card>
          </div>
        </ScrollArea>
      )}
      {confirm === "discard" && (
        <MessageDialog
          title="放弃修改？"
          type="warning"
          destructive
          content="练习尚未保存，关闭后将丢失本次修改。"
          cancelText="继续编辑"
          confirmText="放弃修改"
          onCancel={() => setConfirm(undefined)}
          onConfirm={close}
        />
      )}
      {confirm === "clear" && (
        <MessageDialog
          type="danger"
          title="清空已选题目？"
          content={`将移除已选的 ${items.length} 道题，题库中的原题会保留。`}
          confirmText="清空题目"
          onCancel={() => setConfirm(undefined)}
          onConfirm={() => {
            setItems([])
            setConfirm(undefined)
          }}
        />
      )}
    </ProjectDialog>
  )
}
