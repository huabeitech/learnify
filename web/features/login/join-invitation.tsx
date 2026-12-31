"use client"

import { useState, useEffect } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { z } from "zod"
import { useForm, useWatch } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { Check, CircleCheck, Eye, EyeOff, Mail, Network } from "lucide-react"
import { request, errorMessage, setAccessToken } from "@/api/client"
import { useAccount } from "@/components/account-provider"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { FieldLabel, FieldError } from "@/components/ui/field"
import { ValidatedField, ValidatedForm } from "@/components/validated-form"
import { PortalLayout } from "@/features/portal/layout"
import {
  emailAddress,
  requiredText,
  passwordSchema,
} from "@/lib/account-validation"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { ReadError } from "@/components/dashboard/list/list-feedback"

type Preview = {
  organization: string
  organizationId: number
  department: string
}
type Proof = {
  existing: boolean
  ticket?: string
  sameOrganization?: boolean
  disabled?: boolean
  pendingActivation?: boolean
}
type Verified = { email: string; name: string; proof: Proof }
const identity = z.object({
  name: requiredText("请填写姓名").max(64, "姓名最多 64 个字符"),
  email: z
    .string()
    .trim()
    .max(128, "邮箱最多 128 个字符")
    .toLowerCase()
    .pipe(emailAddress),
  code: z.string().regex(/^\d{6}$/, "请填写 6 位邮箱验证码"),
})
function post<T>(path: string, body: object) {
  return request<T>(
    "/auth/join" + path,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    },
    35000
  )
}

export function JoinInvitation({ token }: { token: string }) {
  const account = useAccount()
  const preview = useResource<Preview>(
    "/auth/join/" + encodeURIComponent(token)
  )
  const info = preview.data
  const same = account.profile?.organizationId === info?.organizationId
  const [logoutError, setLogoutError] = useState("")
  return (
    <div className="learner-portal contents">
      <PortalLayout variant="learning" guestLoginHref="/login">
        <section className="learner-panel mx-auto my-auto w-full max-w-[448px] overflow-hidden text-sm">
          <div className="relative isolate min-h-32 px-5 pt-6 pb-4 sm:px-8">
            <div
              aria-hidden
              className="absolute inset-0 -z-10 bg-[url('/portal/coast.webp')] mask-[linear-gradient(to_right,transparent,black),linear-gradient(to_top,transparent,black_40%)] bg-cover bg-right mask-intersect dark:bg-[url('/portal/coast-night.webp')]"
            />
            <p>{info ? "邀请你加入" : "学员邀请"}</p>
            <h1 className="mt-1 text-xl font-semibold wrap-anywhere">
              {info?.organization ||
                (preview.error ? "暂时无法加入" : "正在读取邀请…")}
            </h1>
            {info?.department && (
              <p className="mt-2 flex items-center gap-2 font-medium wrap-anywhere text-(--learner-accent)">
                <Network className="size-4 shrink-0" />
                {info.department}
              </p>
            )}
          </div>
          <div className="px-5 pt-2 pb-5 sm:px-8">
            {account.error || preview.error ? (
              <div className="grid gap-4">
                <ReadError
                  error={account.error || preview.error || ""}
                  retry={account.error ? account.retry : preview.reload}
                />
                <Button
                  className="h-11"
                  variant="outline"
                  render={<Link href={account.profile ? "/learn" : "/login"} />}
                >
                  {account.profile ? "进入学习" : "返回登录"}
                </Button>
              </div>
            ) : account.loading || !info ? (
              <p role="status">正在读取邀请…</p>
            ) : account.profile ? (
              <div className="grid gap-4 text-center">
                {same ? (
                  <>
                    <h2 className="text-lg font-medium">你已加入该组织</h2>
                    <Button className="h-11" render={<Link href="/learn" />}>
                      进入学习
                    </Button>
                  </>
                ) : (
                  <>
                    <p>
                      当前账号属于其他组织。退出后可使用其他邮箱创建新账号。
                    </p>
                    <Button
                      className="h-11"
                      disabled={account.loggingOut}
                      onClick={() =>
                        account
                          .logout()
                          .catch((e) =>
                            setLogoutError(errorMessage(e, "退出失败，请重试"))
                          )
                      }
                    >
                      退出并创建新账号
                    </Button>
                    <FieldError>{logoutError}</FieldError>
                  </>
                )}
              </div>
            ) : (
              <JoinForm token={token} />
            )}
          </div>
        </section>
      </PortalLayout>
    </div>
  )
}

function JoinForm({ token }: { token: string }) {
  const router = useRouter()
  const [verified, setVerified] = useState<Verified>()
  const [sent, setSent] = useState({ email: "", wait: 0 })
  const [sending, setSending] = useState(false)
  const [saving, setSaving] = useState(false)
  const form = useForm<z.infer<typeof identity>>({
    resolver: zodResolver(identity),
    defaultValues: { name: "", email: "", code: "" },
  })
  const {
    register,
    formState: { errors, isSubmitting },
    setError,
  } = form
  const currentEmail = useWatch({ control: form.control, name: "email" })
  const sentHere =
    sent.email !== "" && currentEmail.trim().toLowerCase() === sent.email
  useEffect(() => {
    if (!sent.wait) return
    const id = setTimeout(
      () => setSent((s) => ({ ...s, wait: Math.max(0, s.wait - 1) })),
      1000
    )
    return () => clearTimeout(id)
  }, [sent.wait])
  async function send() {
    if (
      sending ||
      isSubmitting ||
      !(await form.trigger("email", { shouldFocus: true }))
    )
      return
    const email = form.getValues("email").trim().toLowerCase()
    setSending(true)
    try {
      await post("/code", { token, email })
      setSent({ email, wait: 60 })
      form.resetField("code")
      form.setFocus("code")
    } catch (e) {
      setError(
        "email",
        { message: errorMessage(e, "发送失败，请重试") },
        { shouldFocus: true }
      )
    } finally {
      setSending(false)
    }
  }
  const next = form.handleSubmit(async ({ name, email, code }) => {
    if (sending) return
    if (!sentHere) {
      setError("code", { message: "请先向当前邮箱发送验证码" })
      return
    }
    try {
      const proof = await post<Proof>("/verify", { token, email, code })
      setVerified({ name, email, proof })
    } catch (e) {
      setError(
        "code",
        { message: errorMessage(e, "验证失败，请重试") },
        { shouldFocus: true }
      )
    }
  })
  function change() {
    form.resetField("code")
    setSent({ email: "", wait: 0 })
    setVerified(undefined)
  }
  async function join(data: FormData) {
    if (!verified?.proof.ticket) return
    setSaving(true)
    try {
      const result = await post<{ accessToken: string }>("", {
        token,
        name: verified.name,
        email: verified.email,
        ticket: verified.proof.ticket,
        password: data.get("password"),
      })
      setAccessToken(result.accessToken)
      router.replace("/learn")
    } catch (e) {
      setSaving(false)
      throw new Error(errorMessage(e, "加入失败，请稍后重试"))
    }
  }
  if (verified?.proof.existing) {
    const { disabled, pendingActivation, sameOrganization } = verified.proof
    return (
      <div className="grid gap-3 text-center">
        <h2 className="text-lg font-semibold">
          {disabled
            ? "账号已停用"
            : pendingActivation
              ? "账号待激活"
              : sameOrganization
                ? "你已加入该组织"
                : "此邮箱已有账号"}
        </h2>
        <p className="wrap-anywhere text-muted-foreground">{verified.email}</p>
        <p>
          {disabled || pendingActivation
            ? "请联系管理员处理原账号。"
            : sameOrganization
              ? "请使用原账号登录，无需重复注册。"
              : "此邮箱已被使用，请更换邮箱或登录原账号。"}
        </p>
        {!disabled && (
          <Button className="h-11" render={<Link href="/login" />}>
            直接登录
          </Button>
        )}
        <Button variant="link" className="h-11" onClick={change}>
          更换邮箱
        </Button>
      </div>
    )
  }
  return (
    <>
      <div className="mb-5 flex items-center gap-2 text-[13px] font-medium text-(--learner-accent)">
        <span className="grid size-6 place-items-center rounded-full bg-primary text-primary-foreground">
          {verified ? <Check className="size-4" /> : 1}
        </span>
        验证邮箱
        <div className="mx-1 flex-1 border-t" />
        <span
          className={
            verified
              ? "grid size-6 place-items-center rounded-full bg-primary text-primary-foreground"
              : "grid size-6 place-items-center rounded-full bg-muted text-muted-foreground"
          }
        >
          2
        </span>
        <span className={verified ? "" : "text-muted-foreground"}>
          设置密码
        </span>
      </div>
      {verified ? (
        <ValidatedForm
          schema={passwordSchema}
          save={join}
          className="grid gap-4"
        >
          <div className="flex items-center gap-2 rounded-md bg-(--learner-tint) px-3 py-2">
            <CircleCheck className="size-5 shrink-0 text-(--learner-accent)" />
            <div className="min-w-0 flex-1 wrap-anywhere">
              <strong>{verified.name}</strong>
              <div className="text-muted-foreground">{verified.email}</div>
            </div>
            <Button
              className="h-11"
              type="button"
              variant="link"
              disabled={saving}
              onClick={change}
            >
              修改
            </Button>
          </div>
          <SecretField name="password" label="登录密码" />
          <SecretField name="confirmPassword" label="确认密码" />
          <Button type="submit" className="h-11" disabled={saving}>
            {saving ? "正在加入…" : "加入组织"}
          </Button>
          <p className="text-center text-xs text-muted-foreground">
            加入后可用已验证的邮箱和密码登录
          </p>
        </ValidatedForm>
      ) : (
        <form className="grid gap-4" noValidate onSubmit={next}>
          <div className="grid gap-2">
            <FieldLabel htmlFor="name">姓名</FieldLabel>
            <Input
              id="name"
              {...register("name")}
              aria-invalid={!!errors.name}
              placeholder="请输入真实姓名"
              autoComplete="name"
              className="h-11"
              maxLength={64}
              readOnly={isSubmitting}
            />
            <FieldError>{errors.name?.message}</FieldError>
          </div>
          <div className="grid gap-2">
            <FieldLabel htmlFor="email">
              邮箱{" "}
              <span className="text-xs font-normal text-muted-foreground">
                用于登录
              </span>
            </FieldLabel>
            <Input
              id="email"
              type="email"
              {...register("email", {
                onChange: () => form.resetField("code"),
              })}
              readOnly={sending || isSubmitting}
              aria-invalid={!!errors.email}
              className="h-11"
              autoComplete="email"
              placeholder="请输入常用邮箱"
              maxLength={128}
            />
            <FieldError>{errors.email?.message}</FieldError>
          </div>
          <div className="grid gap-2">
            <FieldLabel htmlFor="code">邮箱验证码</FieldLabel>
            <div className="flex gap-2">
              <Input
                {...register("code")}
                id="code"
                className="h-11"
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                aria-invalid={!!errors.code}
                placeholder="6 位验证码"
                readOnly={isSubmitting}
              />
              <Button
                type="button"
                className="h-11 border-primary text-(--learner-accent)"
                variant="outline"
                disabled={
                  sending || isSubmitting || (sentHere && sent.wait > 0)
                }
                onClick={send}
              >
                {sending
                  ? "发送中…"
                  : sentHere
                    ? sent.wait
                      ? sent.wait + " 秒后重发"
                      : "重新发送"
                    : "发送验证码"}
              </Button>
            </div>
            <FieldError>{errors.code?.message}</FieldError>
            {sentHere && !errors.code && (
              <p
                role="status"
                className="flex items-center gap-2 text-xs text-(--learner-accent)"
              >
                <Mail className="size-4" />
                验证码已发送，10 分钟内有效
              </p>
            )}
          </div>
          <Button
            type="submit"
            className="h-11"
            disabled={isSubmitting || sending}
          >
            {isSubmitting ? "验证中…" : "验证并继续"}
          </Button>
          <div className="text-center text-muted-foreground">
            已有本组织账号？
            <Link
              className="inline-flex h-11 items-center text-(--learner-accent)"
              href="/login"
            >
              直接登录
            </Link>
          </div>
        </form>
      )}
    </>
  )
}

function SecretField({
  name,
  label,
}: {
  name: "password" | "confirmPassword"
  label: string
}) {
  const [show, toggle] = useState(false)
  return (
    <ValidatedField
      name={name}
      revalidate={name === "password" ? ["confirmPassword"] : undefined}
    >
      {(input) => (
        <>
          <FieldLabel htmlFor={name}>{label}</FieldLabel>
          <div className="relative">
            <Input
              {...input}
              id={name}
              className="h-11 pr-11"
              type={show ? "text" : "password"}
              autoComplete="new-password"
              placeholder={
                name === "password"
                  ? "至少 8 位，包含字母和数字"
                  : "请再次输入密码"
              }
            />
            <Button
              type="button"
              variant="ghost"
              className="absolute top-0 right-0 size-11"
              aria-label={(show ? "隐藏" : "显示") + label}
              onClick={() => toggle(!show)}
            >
              {show ? <EyeOff /> : <Eye />}
            </Button>
          </div>
        </>
      )}
    </ValidatedField>
  )
}
