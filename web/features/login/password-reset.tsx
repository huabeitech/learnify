"use client"

import Link from "next/link"
import { Suspense, useEffect, useState } from "react"
import { z } from "zod"
import { ApiError, clearAccessToken, errorMessage, request } from "@/api/client"
import { BrandLogo } from "@/components/brand-logo"
import { Button } from "@/components/ui/button"
import { FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { ValidatedField, ValidatedForm } from "@/components/validated-form"
import { useEmailVerification } from "@/hooks/use-email-verification"
import { emailAddress, passwordSchema } from "@/lib/account-validation"
import { EmailVerificationPurpose } from "@/src/generated/enums"
import { LoginLoading, LoginView } from "./login-view"

const emailSchema = z.object({
  email: z
    .string()
    .trim()
    .max(128, "邮箱不能超过 128 个字符")
    .pipe(emailAddress),
})

export function PasswordRecovery({ reset = false }: { reset?: boolean }) {
  return (
    <div className="org-shell contents">
      <Suspense fallback={<LoginLoading />}>
        <LoginView form={reset ? ResetForm : RequestForm} />
      </Suspense>
    </div>
  )
}

function Heading({ title }: { title: string }) {
  return (
    <>
      <BrandLogo className="mb-8 w-40" />
      <h1 className="mb-3 text-xl font-semibold">{title}</h1>
    </>
  )
}

function BackToLogin() {
  return (
    <Link
      className="mt-3 flex min-h-11 items-center justify-center text-sm text-primary hover:underline"
      href="/login"
    >
      返回登录
    </Link>
  )
}

function RequestForm() {
  const { send, sending, wait, email } = useEmailVerification({
    purpose: EmailVerificationPurpose.ResetPassword,
  })
  return (
    <>
      <Heading title="忘记密码" />
      <p className="mb-5 text-sm leading-6 text-muted-foreground" role="status">
        {email
          ? "如果该邮箱已关联可找回的账号，你将收到一封密码重置邮件。未收到邮件？请检查垃圾邮件箱或联系组织管理员。"
          : "请输入账号绑定的邮箱。未绑定邮箱？请联系组织管理员。"}
      </p>
      <ValidatedForm
        method="post"
        className="grid gap-5"
        schema={emailSchema}
        save={async (data) => {
          try {
            await send(String(data.get("email")))
          } catch (e) {
            throw new Error(errorMessage(e, "发送失败，请稍后重试"))
          }
        }}
      >
        <ValidatedField name="email">
          {(input) => (
            <>
              <FieldLabel htmlFor="email">邮箱</FieldLabel>
              <Input
                {...input}
                id="email"
                type="email"
                autoComplete="email"
                placeholder="请输入邮箱"
                readOnly={sending}
                className="h-11"
              />
            </>
          )}
        </ValidatedField>
        <Button className="h-11" disabled={sending || wait > 0} type="submit">
          {sending
            ? "正在提交…"
            : wait
              ? wait + " 秒后重新发送"
              : email
                ? "重新发送"
                : "发送重置邮件"}
        </Button>
      </ValidatedForm>
      <BackToLogin />
    </>
  )
}

function resetRequest(
  action: "verify" | "confirm",
  ticket: string,
  password?: string
) {
  return request("/auth/password-reset/" + action, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ticket, password }),
  })
}

function ResetForm() {
  const [ticket, setTicket] = useState(() => window.location.hash.slice(1))
  useEffect(() => {
    function change() {
      setTicket(window.location.hash.slice(1))
    }
    window.addEventListener("hashchange", change)
    return () => window.removeEventListener("hashchange", change)
  }, [])
  return <PasswordForm key={ticket} ticket={ticket} />
}

function PasswordForm({ ticket }: { ticket: string }) {
  const [state, setState] = useState<
    "checking" | "failed" | "expired" | "ready" | "done"
  >("checking")
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (state !== "checking") return
    let active = true
    resetRequest("verify", ticket).then(
      () => {
        if (active) setState("ready")
      },
      (e) => {
        if (active)
          setState(
            e instanceof ApiError && e.status === 400 ? "expired" : "failed"
          )
      }
    )
    return () => {
      active = false
    }
  }, [state, ticket])
  async function save(data: FormData) {
    setSaving(true)
    try {
      await resetRequest("confirm", ticket, String(data.get("password")))
      window.history.replaceState(
        window.history.state,
        "",
        window.location.pathname
      )
      clearAccessToken()
      setState("done")
    } catch (e) {
      if (e instanceof ApiError && e.status === 400) {
        setState("expired")
        return
      }
      throw new Error(errorMessage(e, "重置失败，请稍后重试"))
    } finally {
      setSaving(false)
    }
  }
  return (
    <>
      <Heading title={state === "done" ? "密码已重置" : "重置密码"} />
      <div
        role="status"
        className="mb-5 text-sm leading-6 text-muted-foreground"
      >
        {
          {
            checking: "正在验证重置链接…",
            failed: "暂时无法验证链接，请稍后重试。",
            expired: "重置链接已失效，请重新申请。",
            ready: "新密码至少 8 位，需包含字母和数字。",
            done: "请使用新密码重新登录。",
          }[state]
        }
      </div>
      {state === "failed" && (
        <Button className="h-11 w-full" onClick={() => setState("checking")}>
          重试
        </Button>
      )}
      {state === "expired" && (
        <Link
          className="flex min-h-11 items-center justify-center rounded-md bg-primary text-sm text-primary-foreground"
          href="/forgot-password"
        >
          重新申请
        </Link>
      )}
      {state === "ready" && (
        <ValidatedForm
          schema={passwordSchema}
          method="post"
          className="grid gap-5"
          save={save}
        >
          {["password", "confirmPassword"].map((name) => (
            <ValidatedField
              key={name}
              name={name}
              revalidate={name === "password" ? ["confirmPassword"] : undefined}
            >
              {(input) => (
                <>
                  <FieldLabel htmlFor={name}>
                    {name === "password" ? "新密码" : "确认新密码"}
                  </FieldLabel>
                  <Input
                    {...input}
                    id={name}
                    type="password"
                    autoComplete="new-password"
                    className="h-11"
                  />
                </>
              )}
            </ValidatedField>
          ))}
          <Button className="h-11" type="submit" disabled={saving}>
            {saving ? "正在重置…" : "重置密码"}
          </Button>
        </ValidatedForm>
      )}
      <BackToLogin />
    </>
  )
}
