"use client"

import { ArrowRight, Check, Eye, EyeOff, Mail } from "lucide-react"
import { useRouter, useSearchParams } from "next/navigation"
import { useEffect, useRef, useState } from "react"
import { z } from "zod"
import {
  useEmailVerification,
  emailVerificationCode,
} from "@/hooks/use-email-verification"
import { EmailVerificationPurpose } from "@/src/generated/enums"
import { request, setAccessToken, errorMessage } from "@/api/client"
import { useAccount } from "@/components/account-provider"
import { PortalLayout } from "@/features/portal/layout"
import { ValidatedField, ValidatedForm } from "@/components/validated-form"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { FieldLabel } from "@/components/ui/field"
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  emailAddress,
  newPassword,
  requiredText,
} from "@/lib/account-validation"
import { canAccessDashboard } from "@/lib/dashboard-menu"
import { loginHref } from "@/lib/login-redirect"
import { cn } from "@/lib/utils"

const path = "/auth/registration"
const schemas = {
  email: z.object({ email: z.string().trim().pipe(emailAddress) }),
  verify: z.object({ code: emailVerificationCode }),
  create: z.object({
    name: requiredText("请输入组织名称").max(128, "组织名称最多 128 个字符"),
    password: newPassword,
  }),
}
const titles = {
  email: "创建免费组织",
  verify: "验证邮箱",
  create: "设置组织和密码",
  existing: "此邮箱已有账号",
}
type Proof = { ticket?: string; existing: boolean; pendingActivation: boolean }

const steps = [
  { id: "email", label: "填写邮箱" },
  { id: "verify", label: "验证邮箱" },
  { id: "create", label: "创建组织" },
] as const

function RegistrationProgress({ step }: { step: keyof typeof schemas }) {
  const current = steps.findIndex(({ id }) => id === step)
  return (
    <ol
      aria-label="注册进度"
      className="mb-7 flex items-center text-xs sm:text-sm"
    >
      {steps.map(({ id, label }, index) => (
        <li
          key={id}
          aria-current={id === step ? "step" : undefined}
          className={cn(
            "flex items-center gap-1.5 whitespace-nowrap text-muted-foreground",
            index > 0 &&
              "flex-1 before:ml-1.5 before:h-px before:flex-1 before:bg-border",
            index <= current && "font-medium text-primary"
          )}
        >
          <span
            className={cn(
              "grid size-6 place-items-center rounded-full bg-muted text-xs",
              index === current && "bg-primary text-primary-foreground",
              index < current && "bg-primary/10"
            )}
          >
            {index < current ? (
              <Check aria-label="已完成" className="size-4" />
            ) : (
              index + 1
            )}
          </span>
          {label}
        </li>
      ))}
    </ol>
  )
}

function post<T>(url: string, params: object) {
  return request<T>(
    path + url,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(params),
    },
    35000
  )
}

export function Registration() {
  const plan = useSearchParams().get("trial")
  const applying = !!plan && ["100", "300", "500", "1000"].includes(plan)
  const home = applying ? "/dashboard?trial=" + plan : "/dashboard"

  return (
    <div className="learner-portal contents">
      <PortalLayout
        variant="learning"
        guestLoginHref={applying ? loginHref(home) : "/login"}
      >
        <div className="learner-panel relative isolate mx-auto w-full max-w-[480px] overflow-hidden px-3.5 py-7 sm:px-12 sm:py-10 md:my-auto">
          <div
            aria-hidden="true"
            className="pointer-events-none absolute top-0 right-0 -z-10 h-20 w-2/5 bg-[url('/portal/coast.webp')] mask-[linear-gradient(to_left,black,transparent),linear-gradient(to_bottom,black_25%,transparent)] bg-cover bg-[position:84%_center] mask-intersect opacity-45 sm:h-24 dark:bg-[url('/portal/coast-night.webp')] dark:opacity-65"
          />
          <RegistrationForm home={home} applying={applying} />
        </div>
      </PortalLayout>
    </div>
  )
}

function RegistrationForm({
  home,
  applying,
}: {
  home: string
  applying: boolean
}) {
  const account = useAccount()
  const router = useRouter()
  const options = useResource<{ enabled: boolean }>(path)
  const [step, change] = useState<keyof typeof titles>("email")
  const {
    email,
    wait,
    send: sendCode,
    sentAt,
  } = useEmailVerification({ purpose: EmailVerificationPurpose.Register })
  const [proof, setProof] = useState<Proof>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const [consent, agree] = useState(false)
  const terms = useRef<HTMLInputElement>(null)
  const [showPassword, setShowPassword] = useState(false)
  const profile = account.profile
  useEffect(() => {
    if (profile) router.replace(canAccessDashboard(profile) ? home : "/learn")
  }, [profile, home, router])
  async function send(address: string) {
    await sendCode(address)
    change("verify")
  }
  async function run(action: () => Promise<void>) {
    if (busy) return
    setBusy(true)
    setError("")
    try {
      await action()
    } catch (e) {
      setError(errorMessage(e, "操作失败，请稍后重试"))
    } finally {
      setBusy(false)
    }
  }
  async function save(form: FormData) {
    await run(async () => {
      if (step === "email") {
        if (!consent) {
          terms.current?.focus()
          setError("请阅读并同意服务条款与隐私说明")
          return
        }
        await send(String(form.get("email")).trim())
      } else if (step === "verify") {
        const result = await post<Proof>("/verify", {
          email,
          code: form.get("code"),
        })
        setProof(result)
        change(result.existing ? "existing" : "create")
      } else {
        const result = await post<{ accessToken: string }>("", {
          email,
          ticket: proof?.ticket,
          name: form.get("name"),
          password: form.get("password"),
        })
        setAccessToken(result.accessToken)
      }
    })
  }
  function restart() {
    setError("")
    setShowPassword(false)
    setProof(undefined)
    change("email")
  }
  if (account.error || options.error)
    return (
      <div role="alert" className="space-y-4">
        <p>{account.error || options.error}</p>
        <Button onClick={account.error ? account.retry : options.reload}>
          重试
        </Button>
      </div>
    )
  if (account.loading || profile || options.loading)
    return (
      <p role="status" className="text-center text-sm text-muted-foreground">
        正在加载…
      </p>
    )
  if (!options.data?.enabled)
    return <h1 className="text-xl font-semibold">当前站点未开放自助注册</h1>
  return (
    <>
      <h1 aria-live="polite" className="mb-6 text-xl font-semibold md:text-2xl">
        {titles[step]}
      </h1>
      {step !== "existing" && <RegistrationProgress step={step} />}
      {(step !== "email" || applying) && (
        <p className="mb-5 text-sm leading-6 wrap-anywhere text-muted-foreground">
          {step === "email"
            ? "先创建免费组织，再申请专业版试用。审核通过后开始计时。"
            : step === "verify"
              ? "验证码已发送至 " + email + "，10 分钟内有效。"
              : step === "create"
                ? email + " 将作为管理员的登录邮箱。"
                : proof?.pendingActivation
                  ? "请查收原账号的激活邮件，设置密码后登录。"
                  : "请直接登录，使用已有组织。"}
        </p>
      )}
      {step !== "existing" && (
        <ValidatedForm
          className="grid gap-5"
          key={step === "verify" ? sentAt : step}
          schema={schemas[step]}
          method="post"
          save={save}
        >
          {step === "email" ? (
            <>
              <ValidatedField name="email">
                {(input) => (
                  <>
                    <FieldLabel
                      htmlFor="email"
                      className="-mb-0.5 text-[13px] font-normal text-(--menu-text) group-data-[invalid=true]/field:text-destructive"
                    >
                      邮箱地址
                    </FieldLabel>
                    <div className="relative">
                      <Mail
                        aria-hidden="true"
                        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
                      />
                      <Input
                        className="h-11 pl-10"
                        id="email"
                        {...input}
                        type="email"
                        defaultValue={email}
                        autoComplete="email"
                        placeholder="请输入常用邮箱"
                        maxLength={128}
                      />
                    </div>
                  </>
                )}
              </ValidatedField>
              <div className="flex items-center gap-1 text-sm text-muted-foreground">
                <input
                  ref={terms}
                  className="mr-1 size-4 shrink-0 cursor-pointer accent-primary"
                  type="checkbox"
                  id="terms"
                  checked={consent}
                  onChange={(e) => {
                    agree(e.target.checked)
                    setError("")
                  }}
                />
                <label className="cursor-pointer" htmlFor="terms">
                  我已阅读并同意
                </label>
                <Dialog>
                  <DialogTrigger
                    type="button"
                    className="cursor-pointer text-primary hover:underline"
                  >
                    服务条款与隐私说明
                  </DialogTrigger>
                  <DialogContent className="max-h-[85dvh] overflow-auto leading-6">
                    <DialogTitle>服务条款与隐私说明</DialogTitle>
                    <p>
                      请确认你有权为所在组织创建账号、管理成员和培训资料。请妥善保管密码，并在获得授权后添加学员、上传内容。
                    </p>
                    <p>
                      邮箱用于身份验证和登录，组织名称用于标识培训空间。为防止滥用，系统会记录验证时间和来源地址摘要。只有主动提交服务申请时才需要提供联系资料，用于审核和回访。
                    </p>
                    <p>
                      注册后开通免费版。专业版试用需另行申请，到期恢复免费版，不自动扣费。购买服务另行线下确认。
                    </p>
                  </DialogContent>
                </Dialog>
              </div>
            </>
          ) : step === "verify" ? (
            <ValidatedField name="code">
              {(input) => (
                <>
                  <FieldLabel htmlFor="code">邮箱验证码</FieldLabel>
                  <div className="flex gap-2">
                    <Input
                      className="h-11"
                      {...input}
                      id="code"
                      autoFocus
                      autoComplete="one-time-code"
                      inputMode="numeric"
                      maxLength={6}
                      placeholder="6 位数字"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      className="h-11"
                      disabled={busy || !!wait}
                      onClick={() => run(() => send(email))}
                    >
                      {wait ? wait + " 秒后重发" : "重新发送"}
                    </Button>
                  </div>
                </>
              )}
            </ValidatedField>
          ) : (
            <>
              <ValidatedField name="name">
                {(input) => (
                  <>
                    <FieldLabel htmlFor="name">组织名称</FieldLabel>
                    <Input
                      className="h-11"
                      {...input}
                      id="name"
                      autoFocus
                      autoComplete="organization"
                      placeholder="公司、学校或团队名称"
                    />
                  </>
                )}
              </ValidatedField>
              <ValidatedField name="password">
                {(input) => (
                  <>
                    <FieldLabel htmlFor="password">设置密码</FieldLabel>
                    <div className="relative">
                      <Input
                        className="h-11 pr-11"
                        {...input}
                        id="password"
                        type={showPassword ? "text" : "password"}
                        autoComplete="new-password"
                        placeholder="至少 8 位，包含字母和数字"
                      />
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        className="absolute top-0 right-0 size-11 text-muted-foreground"
                        aria-label={showPassword ? "隐藏密码" : "显示密码"}
                        onClick={() => setShowPassword(!showPassword)}
                      >
                        {showPassword ? <EyeOff /> : <Eye />}
                      </Button>
                    </div>
                  </>
                )}
              </ValidatedField>
            </>
          )}
          {error && (
            <p role="alert" className="text-sm text-destructive">
              {error}
            </p>
          )}
          <Button className="h-11 text-sm" type="submit" disabled={busy}>
            {busy
              ? "请稍候…"
              : step === "email"
                ? "发送验证码"
                : step === "verify"
                  ? "验证并继续"
                  : "创建免费组织并登录"}
            {!busy && step !== "create" && <ArrowRight aria-hidden="true" />}
          </Button>
        </ValidatedForm>
      )}
      {step !== "email" && (
        <button
          type="button"
          disabled={busy}
          onClick={restart}
          className="mt-2 min-h-11 cursor-pointer text-sm text-primary hover:underline"
        >
          {step === "create" ? "重新验证邮箱" : "更换邮箱"}
        </button>
      )}
    </>
  )
}
