"use client"

import { useRef, useState, type Ref } from "react"
import { useSearchParams } from "next/navigation"
import Link from "next/link"
import { CheckCircle2, Circle, Info } from "lucide-react"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm } from "react-hook-form"
import { errorMessage, request } from "@/api/client"
import { useDashboardAccount } from "@/components/dashboard-account"
import { MessageDialog } from "@/components/dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog"
import {
  Popover,
  PopoverContent,
  PopoverDescription,
  PopoverTitle,
  PopoverTrigger,
} from "@/components/ui/popover"
import { toast } from "@/components/ui/toast"
import { emailAddress, requiredText } from "@/lib/account-validation"
import { PlanEdition } from "@/src/generated/enums"
import { write } from "./api"

export const activeTrialColors =
  "border-orange-200 bg-orange-100 text-orange-900 dark:border-orange-800 dark:bg-orange-950 dark:text-orange-200"

const sizes = [100, 300, 500, 1000]
const schema = z.object({
  contact: requiredText("请输入联系人").max(64, "联系人最多 64 个字"),
  phone: z
    .string()
    .trim()
    .regex(/^\+?[0-9][0-9 -]{5,28}[0-9]$/, "请输入有效的联系电话"),
  email: emailAddress.max(128, "邮箱过长"),
  members: z.number().optional(),
  note: z.string().trim().max(500, "说明最多 500 字"),
  consent: z.boolean().refine((v) => v, "请同意使用联系资料"),
})

export type Inquiry = Omit<z.infer<typeof schema>, "consent" | "members"> & {
  id: number
  members: number
  trial: boolean
  accepted: boolean
  feedback: string
  createdAt: string
  resolvedAt?: string
}
export type ServiceInfo = {
  cloud: boolean
  service: { edition: string; members: number }
  members: number
  trialAvailable: boolean
  requests?: Inquiry[]
  firstTraining?: { published: boolean; assigned: boolean }
}

export function FirstTraining({ data }: { data: ServiceInfo }) {
  const user = useDashboardAccount().profile?.id ?? ""
  const key = "learnify.skip-training." + user
  const [hidden, hide] = useState(() => localStorage.getItem(key) === "1")
  const training = data.firstTraining
  if (!training || hidden) return null
  const steps = [
    ["添加学员", "settings/departments", data.members > 1],
    [
      "发布课程",
      "courses" + (training.published ? "" : "?workbench=first-course"),
      training.published,
    ],
    ["指派学习", "courses/assignments", training.assigned],
    ["查看学习记录", "courses/records", false],
  ] as const
  return (
    <section className="workspace-panel workspace-form space-y-3">
      <div className="flex items-center justify-between gap-2">
        <h2 className="font-medium">完成第一次培训</h2>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => {
            localStorage.setItem(key, "1")
            hide(true)
          }}
        >
          跳过引导
        </Button>
      </div>
      <p className="text-muted-foreground">
        {data.members < 2
          ? "在组织架构中邀请学员，通过链接或二维码加入。也可以手动新增用户，将登录信息安全交给学员。"
          : !training.published
            ? "新建一门图文课程，可以使用示例内容，预览后发布并上架。"
            : !training.assigned
              ? "选择已上架的课程，指派给刚添加的学员。"
              : "学员登录后完成课程，你可以在学习记录中查看进度。"}
      </p>
      <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
        {steps.map(([label, url, done]) => (
          <Link
            key={label}
            href={"/dashboard/" + url}
            className="flex items-center gap-2 rounded-md border px-3 py-2.5 hover:bg-muted"
          >
            {done ? (
              <CheckCircle2
                className="size-4 text-primary"
                aria-label="已完成"
              />
            ) : (
              <Circle
                className="size-4 text-muted-foreground"
                aria-label="未完成"
              />
            )}
            {label}
          </Link>
        ))}
      </div>
    </section>
  )
}

function InquiryForm({
  trial,
  size,
  previous,
  done,
}: {
  trial: boolean
  size?: number
  previous?: Inquiry
  done: () => void
}) {
  const { profile } = useDashboardAccount()
  const [submitted, setSubmitted] = useState(false)
  const {
    register,
    handleSubmit,
    setError,
    formState: { isSubmitting, errors },
  } = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      members: size,
      contact:
        previous?.contact ??
        (profile?.displayName === "组织管理员" ? "" : profile?.displayName),
      phone: previous?.phone ?? profile?.phone,
      email: previous?.email ?? profile?.email ?? "",
      note: previous?.trial === trial ? previous.note : "",
      consent: false,
    },
  })
  const submit = handleSubmit(async (values) => {
    try {
      await request("/billing/requests", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ ...values, trial }),
      })
      setSubmitted(true)
      done()
    } catch (e) {
      setError("root", { message: errorMessage(e, "提交失败，请重试") })
    }
  })
  if (submitted) {
    return (
      <div className="grid gap-4 py-3">
        <DialogTitle>{trial ? "试用申请已提交" : "购买咨询已提交"}</DialogTitle>
        <DialogDescription className="leading-6">
          {trial
            ? "我们会尽快通过你填写的联系方式与你联系，协助开通试用。"
            : "工作人员会通过你填写的联系方式与你联系，确认规格、报价和服务期。"}
        </DialogDescription>
        <DialogClose
          render={<Button className="min-h-11" />}
          ref={(button) => {
            button?.focus()
          }}
        >
          关闭
        </DialogClose>
      </div>
    )
  }
  return (
    <>
      <DialogTitle>{trial ? "申请专业版试用" : "咨询购买专业版"}</DialogTitle>
      <form className="grid gap-4" onSubmit={submit} noValidate>
        {!trial && (
          <label className="grid gap-2">
            <span>
              意向购买人数{" "}
              <span aria-hidden="true" className="text-destructive">
                *
              </span>
            </span>
            <select
              required
              className="h-10 rounded-md border bg-background px-2"
              {...register("members", { valueAsNumber: true })}
            >
              {sizes.map((n) => (
                <option value={n} key={n}>
                  {n} 人
                </option>
              ))}
            </select>
          </label>
        )}
        {(["contact", "phone", "email"] as const).map((key, i) => (
          <label key={key} className="grid gap-2">
            <span>
              {["联系人", "联系电话", "联系邮箱"][i]}{" "}
              <span aria-hidden="true" className="text-destructive">
                *
              </span>
            </span>
            <Input
              type={["text", "tel", "email"][i]}
              required
              {...register(key)}
              aria-invalid={!!errors[key]}
            />
            {errors[key] && (
              <span role="alert" className="text-destructive">
                {errors[key].message}
              </span>
            )}
          </label>
        ))}
        <label className="grid gap-2">
          需求说明（选填）
          <Textarea
            {...register("note")}
            maxLength={500}
            className="min-h-16"
          />
        </label>
        <label className="flex items-start gap-2 leading-5">
          <input
            type="checkbox"
            required
            className="mt-0.5 size-4 shrink-0 accent-primary"
            {...register("consent")}
          />
          <span>
            同意使用以上资料处理本次申请并联系我{" "}
            <span aria-hidden="true" className="text-destructive">
              *
            </span>
          </span>
        </label>
        {(errors.root || errors.consent) && (
          <p role="alert" className="text-destructive">
            {errors.root?.message || errors.consent?.message}
          </p>
        )}
        <Button
          type="submit"
          disabled={isSubmitting}
          className={trial ? "min-h-11" : undefined}
        >
          {isSubmitting ? "提交中…" : trial ? "提交试用申请" : "提交购买咨询"}
        </Button>
      </form>
    </>
  )
}

function PendingRequest({
  request,
  triggerRef,
}: {
  request: Inquiry
  triggerRef: Ref<HTMLButtonElement>
}) {
  return (
    <Popover>
      <PopoverTrigger
        ref={triggerRef}
        openOnHover
        render={<Button size="sm" variant="secondary" />}
      >
        {request.trial ? "试用待审核" : "咨询待跟进"}
        <Info aria-hidden="true" data-icon="inline-end" />
      </PopoverTrigger>
      <PopoverContent align="start" className="max-w-[calc(100vw-2rem)] p-3">
        <PopoverTitle>
          {request.trial ? "试用申请已提交" : "购买咨询已提交"}
        </PopoverTitle>
        <PopoverDescription className="leading-5">
          {request.trial
            ? "正在等待工作人员审核，请留意电话或邮件联系。"
            : `意向 ${request.members} 人档 · 等待电话或邮件联系。`}
        </PopoverDescription>
      </PopoverContent>
    </Popover>
  )
}

export function CloudService({
  data,
  reload,
}: {
  data: ServiceInfo
  reload: () => void
}) {
  const param = Number(useSearchParams().get("trial"))
  const trial = data.requests?.find((r) => r.trial)
  const purchase = data.requests?.find((r) => !r.trial)
  const trialPending = !!trial && !trial.resolvedAt
  const canApply = data.trialAvailable && !trialPending
  const trialActive = data.service.edition === PlanEdition.Trial
  const trialLabel = canApply
    ? "申请专业版试用"
    : trialActive
      ? "试用中"
      : data.service.edition === PlanEdition.Pro
        ? "已开通专业版"
        : "试用已结束"
  const [intent, change] = useState<"trial" | "buy" | null>(
    sizes.includes(param) && canApply ? "trial" : null
  )
  const applying = intent === "trial"
  const previous = applying ? trial : purchase
  const trialStatus = useRef<HTMLButtonElement>(null)
  const purchaseStatus = useRef<HTMLButtonElement>(null)
  const closingIntent = useRef<typeof intent>(null)
  function close() {
    closingIntent.current = intent
    change(null)
    const url = new URL(location.href)
    if (param) {
      url.searchParams.delete("trial")
      history.replaceState(null, "", url)
    }
  }
  return (
    <>
      {trialPending ? (
        <PendingRequest request={trial} triggerRef={trialStatus} />
      ) : (
        <Button
          size="sm"
          variant="outline"
          disabled={!canApply}
          className={
            trialActive && !canApply
              ? `${activeTrialColors} disabled:opacity-100`
              : undefined
          }
          onClick={() => change("trial")}
        >
          {trialLabel}
        </Button>
      )}
      {purchase && !purchase.resolvedAt ? (
        <PendingRequest request={purchase} triggerRef={purchaseStatus} />
      ) : (
        <Button size="sm" onClick={() => change("buy")}>
          {data.service.edition === PlanEdition.Pro
            ? "咨询续费或扩容"
            : "咨询购买"}
        </Button>
      )}
      <Dialog
        open={!!intent}
        onOpenChange={(open) => {
          if (!open) close()
        }}
      >
        <DialogContent
          className="max-h-[90dvh] overflow-y-auto sm:max-w-md"
          finalFocus={() =>
            (closingIntent.current === "trial"
              ? trialStatus.current
              : purchaseStatus.current) ?? true
          }
        >
          {intent && (
            <InquiryForm
              trial={applying}
              previous={previous ?? data.requests?.[0]}
              size={
                applying
                  ? undefined
                  : purchase?.members ||
                    trial?.members ||
                    (sizes.includes(data.service.members)
                      ? data.service.members
                      : 100)
              }
              done={reload}
            />
          )}
        </DialogContent>
      </Dialog>
    </>
  )
}

export function RequestDecision({
  row,
  org,
  reload,
}: {
  row: Inquiry
  org: string
  reload: () => void
}) {
  const [feedback, setFeedback] = useState("")
  const [busy, change] = useState(false)
  const [decision, setDecision] = useState<"approve" | "reject" | null>(null)
  const approveButton = useRef<HTMLButtonElement>(null)
  const rejectButton = useRef<HTMLButtonElement>(null)
  const rejecting = decision === "reject"

  async function resolve(accepted: boolean) {
    change(true)
    try {
      await write("organizations/" + org + "/billing/resolve", "POST", {
        id: row.id,
        feedback,
        accepted,
      })
      toast.add({
        type: "success",
        title: row.trial && accepted ? "已开通专业版试用" : "已处理申请",
      })
      reload()
    } catch (e) {
      const message = errorMessage(e, "处理失败")
      if (row.trial) throw new Error(message)
      toast.add({ type: "error", title: message })
    } finally {
      change(false)
    }
  }
  return (
    <div className="grid gap-3">
      <p className="text-muted-foreground">
        {row.trial
          ? "通过后立即在本组织开通 14 天试用，按试用套餐分配权益。"
          : "请线下联系。确认到账后另行调整权益，标记跟进不会变更套餐。"}
      </p>
      <label className="grid gap-2">
        处理说明
        <Textarea
          value={feedback}
          onChange={(e) => setFeedback(e.target.value)}
          maxLength={500}
          aria-label="处理说明"
          placeholder={
            row.trial ? "回复申请人，退回时必填" : "填写跟进结果，申请人可见"
          }
          disabled={busy}
        />{" "}
      </label>
      <div className="flex flex-wrap gap-2">
        <Button
          ref={approveButton}
          disabled={busy}
          onClick={() =>
            row.trial ? setDecision("approve") : void resolve(true)
          }
        >
          {busy ? "处理中…" : row.trial ? "通过并开通试用" : "标记已跟进"}
        </Button>
        {row.trial && (
          <Button
            ref={rejectButton}
            variant="outline"
            disabled={busy || !feedback.trim()}
            onClick={() => setDecision("reject")}
          >
            退回申请
          </Button>
        )}
      </div>
      {decision && (
        <MessageDialog
          title={rejecting ? "确认退回试用申请？" : "确认开通专业版试用？"}
          content={
            rejecting
              ? `退回后，系统将向 ${row.email} 发送未通过原因，申请人可再次提交申请。`
              : "通过后将立即为该组织开通 14 天专业版试用，并按试用套餐分配权益。"
          }
          type={rejecting ? "warning" : "info"}
          confirmText={rejecting ? "确认退回" : "确认开通"}
          finalFocus={rejecting ? rejectButton : approveButton}
          onCancel={() => setDecision(null)}
          onConfirm={() => resolve(!rejecting)}
        />
      )}
    </div>
  )
}
