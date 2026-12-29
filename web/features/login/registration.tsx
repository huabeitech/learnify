"use client"

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useEffect, useState } from "react"
import { z } from "zod"
import { request, setAccessToken, errorMessage } from "@/api/client"
import { useAccount } from "@/components/account-provider"
import { BrandLogo } from "@/components/brand-logo"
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
import { loginHref } from "@/lib/login-redirect"
import { canAccessDashboard } from "@/lib/dashboard-menu"

const path = "/auth/registration"
const schemas = {
  email: z.object({ email: z.string().trim().pipe(emailAddress) }),
  verify: z.object({ code: z.string().regex(/^\d{6}$/, "请输入 6 位验证码") }),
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
  const account = useAccount()
  const router = useRouter()
  const options = useResource<{ enabled: boolean }>(path)
  const trial = useSearchParams().get("trial")
  const applying = trial && ["100", "300", "500", "1000"].includes(trial)
  const home = applying ? "/dashboard?trial=" + trial : "/dashboard"
  const login = applying ? loginHref(home) : "/login"
  const [step, change] = useState<keyof typeof titles>("email")
  const [email, setEmail] = useState("")
  const [proof, setProof] = useState<Proof>()
  const [wait, setWait] = useState(0)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const [consent, agree] = useState(false)
  const profile = account.profile
  useEffect(() => {
    if (profile) router.replace(canAccessDashboard(profile) ? home : "/learn")
  }, [profile, home, router])
  useEffect(() => {
    if (!wait) return
    const id = setTimeout(() => setWait(wait - 1), 1000)
    return () => clearTimeout(id)
  }, [wait])

  async function send(address: string) {
    await post("/code", { email: address })
    setEmail(address)
    setWait(60)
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
  return (
    <>
      <BrandLogo className="mb-8 w-36" />
      {!options.data?.enabled ? (
        <h1>当前站点未开放自助注册</h1>
      ) : (
        <>
          <h1 className="text-2xl font-semibold">{titles[step]}</h1>
          <p className="mt-2 mb-6 text-sm leading-6 break-words text-muted-foreground">
            {step === "email"
              ? applying
                ? "先创建免费组织，再申请专业版试用。审核通过后开始计时。"
                : "注册后即为免费版，最多可启用 10 个账号，含管理员。"
              : step === "verify"
                ? "验证码已发送至 " + email + "，10 分钟内有效。"
                : step === "create"
                  ? email + " 将作为管理员的登录邮箱。"
                  : proof?.pendingActivation
                    ? "请查收原账号的激活邮件，设置密码后登录。"
                    : "请直接登录，使用已有组织。"}
          </p>
          {step !== "existing" && (
            <ValidatedForm
              className="grid gap-5"
              key={step}
              schema={schemas[step]}
              method="post"
              save={save}
            >
              {step === "email" ? (
                <>
                  <ValidatedField name="email">
                    {(input) => (
                      <>
                        <FieldLabel htmlFor="email">邮箱</FieldLabel>
                        <Input
                          className="h-11"
                          id="email"
                          {...input}
                          type="email"
                          defaultValue={email}
                          autoComplete="email"
                          placeholder="请输入常用邮箱"
                          maxLength={128}
                        />
                      </>
                    )}
                  </ValidatedField>
                  <div className="flex items-center gap-2 text-sm">
                    <input
                      className="size-4 accent-primary"
                      type="checkbox"
                      id="terms"
                      checked={consent}
                      onChange={(e) => agree(e.target.checked)}
                    />
                    <label htmlFor="terms">我已阅读并同意</label>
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
                        <Input
                          className="h-11"
                          {...input}
                          id="password"
                          type="password"
                          autoComplete="new-password"
                          placeholder="至少 8 位，包含字母和数字"
                        />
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
              <Button className="h-11" type="submit" disabled={busy}>
                {busy
                  ? "请稍候…"
                  : step === "email"
                    ? "发送验证码"
                    : step === "verify"
                      ? "验证并继续"
                      : "创建免费组织并登录"}
              </Button>
            </ValidatedForm>
          )}
          {step !== "email" && (
            <button
              type="button"
              disabled={busy}
              onClick={restart}
              className="mt-4 cursor-pointer text-sm text-primary hover:underline"
            >
              {step === "create" ? "重新验证邮箱" : "更换邮箱"}
            </button>
          )}
        </>
      )}
      <div className="mt-7 text-center text-sm text-muted-foreground">
        已有账号？
        <Link href={login} className="font-medium text-primary hover:underline">
          直接登录
        </Link>
      </div>
    </>
  )
}
