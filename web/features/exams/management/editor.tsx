"use client"

import { MessageDialog } from "@/components/dialog"
import { zodResolver } from "@hookform/resolvers/zod"
import { Check } from "lucide-react"
import { useEffect, useState, type ReactNode } from "react"
import { Controller, useForm, useWatch } from "react-hook-form"
import { z } from "zod"
import { ProjectDialog } from "@/components/project-dialog"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Separator } from "@/components/ui/separator"
import { Textarea } from "@/components/ui/textarea"
import {
  useAction,
  useDebouncedValue,
  useUnsavedChanges,
} from "@/features/exams/shared"
import {
  useAudienceSources,
  type AudienceSources,
} from "@/features/practices/api"
import { cn } from "@/lib/utils"
import {
  ExamRuleType,
  QuestionKind,
  QuestionKindLabels,
} from "@/src/generated/enums"
import {
  examDate,
  examWrite,
  type ExamDetail,
  type ExamRule,
  type ExamRuleCheck,
} from "./api"
import { ExamAudienceStep, ExamRuleStep } from "./steps"

import { IntegritySettings } from "./integrity-settings"
import { integritySummary } from "../integrity"
const numeric = (max: number) =>
  z
    .string()
    .refine(
      (value) =>
        !value ||
        (/^\d+$/.test(value) && Number(value) >= 1 && Number(value) <= max),
      "请输入范围内的正整数"
    )
const examSchema = z.object({
  integrity: z.object({
    shuffleQuestions: z.boolean(),
    shuffleOptions: z.boolean(),
    watermark: z.boolean(),
    switching: z
      .object({
        seconds: z
          .number()
          .refine(
            (v) => Number.isInteger(v) && v >= 1 && v <= 300,
            "请输入 1 至 300 的整数"
          ),
        limit: z
          .number()
          .refine(
            (v) => Number.isInteger(v) && v >= 1 && v <= 20,
            "请输入 1 至 20 的整数"
          ),
        action: z.enum(["warn", "force"]),
      })
      .nullable(),
  }),
  title: z.string().max(200, "考试名称最多 200 字"),
  description: z.string().max(5000, "考试说明最多 5000 字"),
  startAt: z.string(),
  endAt: z.string(),
  duration: numeric(35791394),
  maxAttempts: numeric(2147483647),
  passScore: numeric(100000000),
  audience: z.object({
    users: z.array(z.string()),
    departments: z.array(z.number()),
    all: z.boolean(),
    includeDescendants: z.boolean(),
  }),
  rule: z.object({
    aiGrading: z.boolean().optional(),
    ruleType: z.enum(ExamRuleType).nullable(),
    config: z.object({
      paperId: z.number().optional(),
      paperVersionId: z.number().optional(),
      paperVersionNo: z.number().optional(),
      paperTitle: z.string().optional(),
      groups: z
        .array(
          z.object({
            id: z.number().int().positive(),
            questionKind: z.enum(QuestionKind).optional(),
            knowledgePointId: z.number().optional(),
            knowledgePointName: z.string().optional(),
            includeDescendants: z.boolean(),
            questionCount: z.number().int().min(0).max(1000),
            pointsPerQuestion: z.number().int().min(0).max(100000),
          })
        )
        .max(1000)
        .optional(),
    }),
  }),
})
export type ExamForm = z.infer<typeof examSchema>
type BasicName =
  | "title"
  | "description"
  | "startAt"
  | "endAt"
  | "duration"
  | "maxAttempts"
  | "passScore"
const steps = ["基础信息", "参与范围", "出题设置", "预览发布"]
function inputDate(value?: string | null) {
  return value ? examDate(value).replace(" ", "T") : ""
}
function initialForm(initial?: ExamDetail): ExamForm {
  return {
    integrity: initial?.integrity ?? {
      shuffleQuestions: false,
      shuffleOptions: false,
      watermark: false,
      switching: null,
    },
    title: initial?.title ?? "",
    description: initial?.description ?? "",
    startAt: inputDate(initial?.startAt),
    endAt: inputDate(initial?.endAt),
    duration: initial?.durationSeconds
      ? String(initial.durationSeconds / 60)
      : "",
    maxAttempts: String(initial?.maxAttempts ?? 1),
    passScore: initial?.passScore == null ? "" : String(initial.passScore),
    audience: initial?.audience ?? {
      users: [],
      departments: [],
      all: false,
      includeDescendants: true,
    },
    rule: initial?.rule ?? { aiGrading: false, ruleType: null, config: {} },
  }
}

export function ExamEditor({
  initial,
  close,
  saved,
}: {
  initial?: ExamDetail
  close: () => void
  saved: (published: boolean) => void
}) {
  const form = useForm({
    resolver: zodResolver(examSchema),
    defaultValues: initialForm(initial),
  })
  const {
    register,
    control,
    getValues,
    setError,
    clearErrors,
    formState: { errors, isDirty },
    handleSubmit,
    trigger,
  } = form
  const [step, setStep] = useState(0)
  const [confirmation, setConfirmation] = useState<"discard" | "publish">()
  const [check, setCheck] = useState<ExamRuleCheck>()
  const [ruleError, setRuleError] = useState("")
  const [submitError, setSubmitError] = useState("")
  const [countState, setCountState] = useState<{
    key: string
    value?: number
    error?: string
  }>()
  const [countRetry, setCountRetry] = useState(0)
  const rule = useWatch({ control, name: "rule" })
  const fixedRuleKey =
    step === 2 && rule.aiGrading && rule.config.paperId
      ? JSON.stringify(rule)
      : ""
  const noScore =
    rule.aiGrading &&
    (check?.totalScore === 0 ||
      (rule.config.groups?.length &&
        rule.config.groups.every((g) => !g.pointsPerQuestion)))
  useEffect(() => {
    if (!fixedRuleKey) return
    let active = true
    void examWrite<ExamRuleCheck>("/check-rules", JSON.parse(fixedRuleKey))
      .then((result) => {
        if (active) setCheck(result)
      })
      .catch(() => {
        /* 下一步会重新校验并提示错误。 */
      })
    return () => {
      active = false
    }
  }, [fixedRuleKey])
  const audience = useWatch({ control, name: "audience" })
  const source = useAudienceSources(step > 0 && !audience.all, "exam")
  const countKey = JSON.stringify(audience)
  const audienceKey = useDebouncedValue(countKey)
  const audienceCount =
    countState?.key === countKey ? countState.value : undefined
  const countError = countState?.key === countKey ? countState.error : undefined
  const { busy, run } = useAction()
  useUnsavedChanges(isDirty && !busy)

  useEffect(() => {
    let active = true
    examWrite<number>("/audience-count", JSON.parse(audienceKey))
      .then((value) => {
        if (active) setCountState({ key: audienceKey, value })
      })
      .catch((reason: unknown) => {
        if (active)
          setCountState({
            key: audienceKey,
            error: reason instanceof Error ? reason.message : "预览名单失败",
          })
      })
    return () => {
      active = false
    }
  }, [audienceKey, countRetry])

  function requestClose() {
    if (busy) return
    if (isDirty) setConfirmation("discard")
    else close()
  }

  async function validateBasic(now: number) {
    const valid = await trigger(
      ["title", "description", "startAt", "endAt", "duration", "maxAttempts"],
      { shouldFocus: true }
    )
    if (!valid) return false
    const { title, startAt, endAt, duration, maxAttempts } = getValues()
    let error: [BasicName, string] | undefined
    if (!title.trim()) error = ["title", "请输入考试名称"]
    else if (!startAt || !Number.isFinite(Date.parse(startAt)))
      error = ["startAt", "请选择开放时间"]
    else if (!endAt || !Number.isFinite(Date.parse(endAt)))
      error = ["endAt", "请选择截止时间"]
    else if (
      Date.parse(endAt) <= Date.parse(startAt) ||
      Date.parse(endAt) <= now
    )
      error = ["endAt", "截止时间须晚于开放时间和当前时间"]
    else if (!duration) error = ["duration", "请输入单次时限"]
    else if (!maxAttempts) error = ["maxAttempts", "请输入每人可考次数"]
    if (!error) return true
    setError(error[0], { message: error[1] }, { shouldFocus: true })
    return false
  }

  async function validateAudience() {
    const value = getValues("audience")
    if (!value.all && value.users.length + value.departments.length === 0) {
      setError("audience", { message: "请选择本单位全员、部门或指定用户" })
      return false
    }
    const key = JSON.stringify(value)
    const count = await examWrite<number>("/audience-count", value)
    setCountState({ key, value: count })
    if (count > 0) return true
    setError("audience", { message: "当前范围没有可参与的学员" })
    return false
  }

  async function validateRule(advance: boolean) {
    setRuleError("")
    const value = getValues("rule")
    const key = JSON.stringify(value)
    try {
      const result = await examWrite<ExamRuleCheck>("/check-rules", value)
      if (JSON.stringify(getValues("rule")) !== key) return false
      setCheck(result)
      if (value.aiGrading && !result.totalScore) {
        form.setValue("passScore", "")
        clearErrors("passScore")
      }
      if (result.matched < result.questionCount) return false
      if (!advance) return true
      const valid = await trigger(["passScore", "integrity"], {
        shouldFocus: true,
      })
      if (!valid) return false
      const score = Number(getValues("passScore"))
      if (result.totalScore > 0 && (score < 1 || score > result.totalScore)) {
        setError(
          "passScore",
          { message: `及格分须在 1 至 ${result.totalScore} 之间` },
          { shouldFocus: true }
        )
        return false
      }
      return true
    } catch (reason) {
      setCheck(undefined)
      setRuleError(
        reason instanceof Error ? reason.message : "校验出题规则失败"
      )
      return false
    }
  }

  function advance(target: number, now: number) {
    if (target <= step) {
      setStep(target)
      return
    }
    if (target !== step + 1) return
    setSubmitError("")
    void run(async () => {
      if (step === 0 && !(await validateBasic(now))) return
      if (step === 1 && !(await validateAudience())) return
      if (step === 2 && !(await validateRule(true))) return
      setStep(target)
    })
  }

  async function submit(values: ExamForm, publish: boolean) {
    setSubmitError("")
    await run(async () => {
      try {
        const currentRule =
          publish && check
            ? { ...values.rule, config: check.config }
            : values.rule
        const dateValue = (value: string) =>
          value && Number.isFinite(Date.parse(value))
            ? new Date(value).toISOString()
            : null
        await examWrite<string>(
          initial ? `/${initial.id}` : "",
          {
            ...values,
            startAt: dateValue(values.startAt),
            endAt: dateValue(values.endAt),
            durationSeconds: values.duration
              ? Number(values.duration) * 60
              : null,
            maxAttempts: Number(values.maxAttempts) || 1,
            passScore: values.passScore ? Number(values.passScore) : null,
            rule: currentRule,
            publish,
            updatedAt: initial?.updatedAt,
          },
          initial ? "PUT" : "POST"
        )
        saved(publish)
      } catch (reason) {
        setSubmitError(
          reason instanceof Error ? reason.message : "保存考试失败"
        )
      }
    })
  }

  function input(
    name: BasicName,
    title: string,
    options: { type?: string; required?: boolean; hint?: ReactNode } = {}
  ) {
    const message = errors[name]?.message
    const id = `exam-${name}`
    return (
      <Field data-invalid={Boolean(message)}>
        <FieldLabel htmlFor={id}>
          {title}
          {options.required && (
            <span aria-hidden="true" className="text-destructive">
              *
            </span>
          )}
        </FieldLabel>
        {name === "description" ? (
          <Textarea
            id={id}
            rows={3}
            disabled={busy}
            aria-invalid={Boolean(message)}
            aria-describedby={message ? `${id}-error` : undefined}
            {...register(name)}
          />
        ) : (
          <Input
            id={id}
            type={options.type}
            min={options.type === "number" ? 1 : undefined}
            aria-required={options.required}
            aria-invalid={Boolean(message)}
            aria-describedby={
              message ? `${id}-error` : options.hint ? `${id}-hint` : undefined
            }
            disabled={busy}
            {...register(name)}
          />
        )}
        {options.hint && (
          <FieldDescription id={`${id}-hint`}>{options.hint}</FieldDescription>
        )}
        <FieldError id={`${id}-error`}>{message}</FieldError>
      </Field>
    )
  }

  const invalidDraft = () => {
    setConfirmation(undefined)
    if (
      [
        "title",
        "description",
        "startAt",
        "endAt",
        "duration",
        "maxAttempts",
      ].some((name) => form.getFieldState(name as BasicName).invalid)
    ) {
      setStep(0)
    } else if (
      form.getFieldState("integrity").invalid ||
      form.getFieldState("rule").invalid ||
      form.getFieldState("passScore").invalid
    ) {
      setStep(2)
    }
    setSubmitError("请修正超出范围或格式无效的字段")
  }

  return (
    <>
      <ProjectDialog
        open
        defaultFullscreen
        title={initial ? "编辑考试" : "新建考试"}
        closeOnEsc={!busy}
        showCloseButton={!busy}
        headerClassName="border-b"
        bodyClassName="bg-muted/40"
        onOpenChange={(open, details) => {
          if (!open && details.reason !== "outside-press") requestClose()
        }}
        headerActions={
          isDirty && (
            <span className="text-xs text-muted-foreground">未保存修改</span>
          )
        }
        headerCenter={
          <nav aria-label="考试编辑步骤">
            <ol className="flex flex-wrap items-center justify-center gap-1 sm:gap-2">
              {steps.map((title, index) => (
                <li key={title} className="flex items-center gap-2">
                  {index > 0 && (
                    <Separator
                      aria-hidden="true"
                      className="hidden sm:block data-horizontal:w-3"
                    />
                  )}
                  <Button
                    type="button"
                    variant="ghost"
                    size="lg"
                    aria-current={step === index ? "step" : undefined}
                    disabled={busy || index > step + 1}
                    onClick={() => advance(index, Date.now())}
                    className={cn(
                      "min-h-9 gap-1 text-xs sm:gap-2 sm:text-sm",
                      index === step && "bg-primary/10 text-primary"
                    )}
                  >
                    <span
                      aria-hidden="true"
                      className={cn(
                        "grid size-5 place-items-center rounded-md border text-xs",
                        index === step &&
                          "border-primary bg-primary text-primary-foreground",
                        index < step && "bg-primary/10 text-primary"
                      )}
                    >
                      {index < step ? <Check /> : index + 1}
                    </span>
                    {title}
                  </Button>
                </li>
              ))}
            </ol>
          </nav>
        }
        footer={
          <div className="flex w-full flex-wrap items-center justify-between gap-2">
            <p className="text-sm text-muted-foreground" aria-live="polite">
              {step > 0 &&
                audienceCount != null &&
                `预计应考 ${audienceCount} 人`}
              {step > 1 &&
                check &&
                ` · ${check.questionCount} 题 · ${check.totalScore ? `满分 ${check.totalScore} 分` : "只判对错"}`}
            </p>
            <div className="ml-auto flex flex-wrap justify-end gap-2">
              <Button variant="outline" disabled={busy} onClick={requestClose}>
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
              <Button
                variant="outline"
                disabled={busy}
                onClick={() =>
                  void handleSubmit(
                    (values) => submit(values, false),
                    invalidDraft
                  )()
                }
              >
                保存草稿
              </Button>
              {step < 3 ? (
                <Button
                  disabled={busy}
                  onClick={() => advance(step + 1, Date.now())}
                >
                  {busy ? "正在校验…" : "下一步"}
                </Button>
              ) : (
                <Button
                  disabled={busy}
                  onClick={() =>
                    void handleSubmit(() => {
                      setSubmitError("")
                      setConfirmation("publish")
                    }, invalidDraft)()
                  }
                >
                  发布考试
                </Button>
              )}
            </div>
          </div>
        }
      >
        <form
          className={cn(
            "mx-auto grid w-full gap-4 p-4 sm:p-6",
            step === 2 ? "max-w-5xl" : "max-w-4xl"
          )}
          noValidate
          onSubmit={(event) => event.preventDefault()}
        >
          {submitError && (
            <Alert variant="destructive">
              <AlertDescription>{submitError}</AlertDescription>
            </Alert>
          )}
          {step === 0 && (
            <Card>
              <CardHeader className="sr-only">
                <CardTitle>基础信息</CardTitle>
              </CardHeader>
              <CardContent>
                <FieldGroup>
                  {input("title", "考试名称", { required: true })}
                  {input("description", "考试说明")}
                  <FieldGroup className="grid md:grid-cols-2">
                    {input("startAt", "开放时间", {
                      type: "datetime-local",
                      required: true,
                    })}
                    {input("endAt", "截止时间", {
                      type: "datetime-local",
                      required: true,
                    })}
                    {input("duration", "单次时限（分钟）", {
                      type: "number",
                      required: true,
                      hint: "个人作答时间受整场截止时间限制。",
                    })}
                    {input("maxAttempts", "每人可考次数", {
                      type: "number",
                      required: true,
                    })}
                  </FieldGroup>
                </FieldGroup>
              </CardContent>
            </Card>
          )}
          {step === 1 && (
            <>
              <Controller
                control={control}
                name="audience"
                render={({ field }) => (
                  <ExamAudienceStep
                    audience={field.value}
                    disabled={busy}
                    count={audienceCount}
                    source={source}
                    change={(value) => {
                      clearErrors("audience")
                      field.onChange(value)
                    }}
                  />
                )}
              />
              <FieldError>{errors.audience?.message}</FieldError>
              {countError && (
                <Alert variant="destructive">
                  <AlertDescription>
                    {countError}
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="ml-2"
                      onClick={() => setCountRetry((value) => value + 1)}
                    >
                      重试
                    </Button>
                  </AlertDescription>
                </Alert>
              )}
            </>
          )}
          {step === 2 && (
            <>
              <Controller
                control={control}
                name="rule"
                render={({ field }) => (
                  <ExamRuleStep
                    rule={field.value}
                    check={check}
                    disabled={busy}
                    checkRule={() =>
                      void run(async () => {
                        await validateRule(false)
                      })
                    }
                    change={(value) => {
                      if (value.ruleType !== ExamRuleType.FixedPaper)
                        form.setValue("integrity.shuffleQuestions", false)
                      field.onChange(value)
                      setCheck(undefined)
                      setRuleError("")
                      clearErrors("rule")
                    }}
                  />
                )}
              />
              {ruleError && (
                <Alert variant="destructive">
                  <AlertDescription>{ruleError}</AlertDescription>
                </Alert>
              )}
              <Card>
                <CardContent>
                  {noScore ? (
                    <p className="text-sm">本卷只判对错，不设置及格分。</p>
                  ) : (
                    <FieldGroup className="max-w-52">
                      {input("passScore", "及格分", {
                        type: "number",
                        required: true,
                        hint: check && `满分 ${check.totalScore} 分`,
                      })}
                    </FieldGroup>
                  )}
                </CardContent>
              </Card>
              <IntegritySettings control={control} disabled={busy} />
            </>
          )}
          {step === 3 && (
            <ExamPreview
              values={getValues()}
              check={check}
              count={audienceCount}
              directory={source.sources}
              edit={setStep}
            />
          )}
        </form>
        {confirmation === "discard" && (
          <MessageDialog
            title="放弃修改？"
            type="warning"
            destructive
            content="考试设置尚未保存，关闭后将丢失本次修改。"
            cancelText="继续编辑"
            confirmText="放弃修改"
            onCancel={() => setConfirmation(undefined)}
            onConfirm={close}
          />
        )}
        {confirmation === "publish" && (
          <MessageDialog
            title="发布考试？"
            content={`「${getValues("title")}」发布后，应考名单、考试时间、出题和防作弊设置将固定。${integritySummary(getValues("integrity"))}`}
            cancelText="返回检查"
            confirmText="确认发布"
            busy={busy}
            loadingText="正在发布…"
            error={submitError}
            onCancel={() => setConfirmation(undefined)}
            onConfirm={() =>
              handleSubmit((values) => submit(values, true), invalidDraft)()
            }
          />
        )}
      </ProjectDialog>
    </>
  )
}

function ExamPreview({
  values,
  check,
  count,
  directory,
  edit,
}: {
  values: ExamForm
  check?: ExamRuleCheck
  count?: number
  directory?: AudienceSources
  edit: (step: number) => void
}) {
  const rule: ExamRule = values.rule
  const config = check?.config ?? rule.config
  const fixedPaper = rule.ruleType === ExamRuleType.FixedPaper
  let scoringNote = ""
  if (rule.aiGrading && check) {
    const scope = fixedPaper ? "本卷" : "候选题中"
    scoringNote =
      check.unkeyedObjectiveCount || check.essayCount
        ? `${scope}有 ${check.unkeyedObjectiveCount} 道客观题需要补答案，${check.essayCount} 道问答题可能需要 AI 评阅。`
        : "本卷可由系统直接判卷，预计不调用 AI。"
    if (check.unscoredCount)
      scoringNote += `其中 ${check.unscoredCount} 道未设分题只判对错。`
  } else if (check && check.unkeyedObjectiveCount > 0) {
    const scope = fixedPaper
      ? `${check.unkeyedObjectiveCount} 道客观题共 ${check.unkeyedObjectivePoints} 分未设完整标准答案。`
      : `候选题中有 ${check.unkeyedObjectiveCount} 道客观题未设完整标准答案。若抽中，`
    scoringNote = `${scope}每题有效作答即得该题满分，未答得 0 分。`
  }
  const blocks = [
    {
      title: "基础信息",
      rows: [
        ["考试名称", values.title],
        [
          "开放时段",
          `${examDate(values.startAt)} 至 ${examDate(values.endAt)}`,
        ],
        [
          "时限和次数",
          `每次 ${values.duration} 分钟 · 每人 ${values.maxAttempts} 次`,
        ],
      ],
    },
    {
      title: "参与范围",
      rows: [
        [
          "参与方式",
          values.audience.all
            ? "本单位全员"
            : `指定 ${values.audience.departments.length} 个部门、${values.audience.users.length} 位用户`,
        ],
        ...(!values.audience.all && directory
          ? [
              ...(values.audience.departments.length
                ? [
                    [
                      values.audience.includeDescendants
                        ? "部门（含下级）"
                        : "部门",
                      values.audience.departments
                        .map(
                          (id) =>
                            directory.departments.find(
                              (department) => department.id === id
                            )?.name ?? `部门 #${id}`
                        )
                        .join("、"),
                    ],
                  ]
                : []),
              ...(values.audience.users.length
                ? [
                    [
                      "指定用户",
                      values.audience.users
                        .map(
                          (id) =>
                            directory.people.find((person) => person.id === id)
                              ?.name ?? `用户 ${id.slice(0, 8)}`
                        )
                        .join("、"),
                    ],
                  ]
                : []),
            ]
          : []),
        [
          "考试回避",
          "应考人员在整场考试结束前不能查看管理端答卷或参与阅卷、异常复核。",
        ],
        ["预计应考", count == null ? "—" : `${count} 人`],
      ],
    },
    {
      title: "出题设置",
      rows: [
        ["出题方式", fixedPaper ? "指定试卷" : "按规则抽题"],
        ...(fixedPaper
          ? [["试卷", `${config.paperTitle} · 第 ${config.paperVersionNo} 版`]]
          : (config.groups ?? []).map((group, index) => [
              `第 ${index + 1} 组`,
              [
                group.questionKind
                  ? QuestionKindLabels[group.questionKind]
                  : "不限题型",
                group.knowledgePointName &&
                  group.knowledgePointName +
                    (group.includeDescendants ? "（含下级）" : ""),
                `${group.questionCount} 题 ${group.pointsPerQuestion ? `× ${group.pointsPerQuestion} 分` : "· 只判对错"}`,
              ]
                .filter(Boolean)
                .join(" · "),
            ])),
        ["防作弊设置", integritySummary(values.integrity)],
        ...(values.integrity.shuffleOptions
          ? [
              [
                "可乱序选项",
                check?.shuffleEligible
                  ? `题源中有 ${check.shuffleEligible} 道题允许乱序`
                  : "当前没有允许乱序的题目，选项将保持原序",
              ],
            ]
          : []),
        [
          "满分和及格线",
          check?.totalScore === 0
            ? "只判对错，不计算总分和通过结果"
            : `${check?.questionCount ?? 0} 题 · 满分 ${check?.totalScore ?? 0} 分 · 及格 ${values.passScore} 分`,
        ],
        ["AI 阅卷", rule.aiGrading ? "已开启" : "未开启"],
        ...(scoringNote ? [["计分提醒", scoringNote]] : []),
      ],
    },
  ]
  return (
    <>
      {blocks.map((block, index) => (
        <Card key={block.title}>
          <CardHeader className="flex flex-wrap items-center justify-between gap-2">
            <CardTitle>{block.title}</CardTitle>
            <Button
              type="button"
              variant="link"
              size="sm"
              onClick={() => edit(index)}
            >
              修改{block.title}
            </Button>
          </CardHeader>
          <CardContent>
            <dl className="grid gap-2 text-sm sm:grid-cols-[8rem_minmax(0,1fr)]">
              {block.rows.map(([name, value]) => (
                <div key={name} className="contents">
                  <dt className="text-muted-foreground">{name}</dt>
                  <dd>{value}</dd>
                </div>
              ))}
            </dl>
          </CardContent>
        </Card>
      ))}
      <Alert>
        <AlertDescription>
          {fixedPaper
            ? "发布考试时固定应考名单、题面和标准答案。"
            : "发布考试时固定应考名单和候选题，每次开考时按规则抽题。"}
        </AlertDescription>
      </Alert>
    </>
  )
}
