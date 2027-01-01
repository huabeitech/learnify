"use client"

import { Eye, EyeOff, LoaderCircle, LockKeyhole, UserRound } from "lucide-react"
import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { useEffect, useState } from "react"

import { errorMessage, request, setAccessToken } from "@/api/client"
import { useAccount } from "@/components/account-provider"
import { BrandLogo } from "@/components/brand-logo"
import { Button } from "@/components/ui/button"
import { FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { ValidatedField, ValidatedForm } from "@/components/validated-form"
import { loginSchema } from "@/features/login/schema"
import { resolveLoginRedirect } from "@/lib/login-redirect"
import { cn } from "@/lib/utils"

export function LoginForm({
  layout,
}: {
  layout: "path" | "library" | "campus"
}) {
  const router = useRouter()
  const { loading, profile, error, retry } = useAccount()
  const [pending, setPending] = useState(false)

  useEffect(() => {
    if (!profile) return
    const target = new URLSearchParams(window.location.search).get("redirect")
    router.replace(resolveLoginRedirect(target, "/learn"))
  }, [profile, router])

  async function submit(form: FormData) {
    if (pending) return

    const account = String(form.get("account")).trim()
    const password = String(form.get("password"))

    setPending(true)
    try {
      const session = await request<{ accessToken: string }>("/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ account, password }),
      })
      if (typeof session?.accessToken !== "string" || !session.accessToken) {
        throw new Error("Invalid login response")
      }
      setAccessToken(session.accessToken)
    } catch (error) {
      throw new Error(errorMessage(error, "登录失败，请稍后重试"))
    } finally {
      setPending(false)
    }
  }

  if (loading || profile) {
    return (
      <p role="status" className="text-center text-sm text-muted-foreground">
        {profile ? "正在进入…" : "正在验证登录状态…"}
      </p>
    )
  }

  if (error) {
    return (
      <div className="space-y-4 text-center">
        <p role="alert">{error}</p>
        <Button onClick={retry}>重试</Button>
      </div>
    )
  }

  return <CredentialsForm layout={layout} pending={pending} submit={submit} />
}
function RegisterLink() {
  const options = useResource<{ enabled: boolean }>("/auth/registration")
  const redirect = useSearchParams().get("redirect")
  const trial = redirect?.match(/^\/dashboard\?trial=(100|300|500|1000)$/)?.[1]
  if (!options.data?.enabled) return null
  return (
    <div className="mt-4 text-center text-sm">
      <Link
        href={trial ? "/register?trial=" + trial : "/register"}
        className="font-medium text-primary hover:underline"
      >
        创建免费组织
      </Link>
      <p className="mt-2 text-muted-foreground">
        参加培训？请联系组织管理员获取账号
      </p>
    </div>
  )
}

export function CredentialsForm({
  layout,
  pending,
  submit,
  admin = false,
}: {
  layout: "path" | "library" | "campus"
  pending: boolean
  submit: (form: FormData) => Promise<void>
  admin?: boolean
}) {
  const [showPassword, setShowPassword] = useState(false)
  const library = layout === "library"
  const path = layout === "path"
  return (
    <>
      <h1
        className={cn(
          "flex justify-center",
          library
            ? "mb-8 min-[480px]:justify-start"
            : path
              ? "mb-7 min-[960px]:mb-10 min-[960px]:justify-start"
              : "mb-9"
        )}
      >
        <BrandLogo className="w-40" />
        <span className="sr-only">登录</span>
      </h1>
      <ValidatedForm
        schema={loginSchema}
        method="post"
        save={submit}
        className={cn("flex flex-col gap-3", admin && "admin-login")}
      >
        <FieldGroup>
          <ValidatedField name="account">
            {(input) => (
              <>
                <FieldLabel htmlFor="account" className="leading-5">
                  账号
                </FieldLabel>
                <div className="relative">
                  {library && (
                    <UserRound
                      aria-hidden="true"
                      className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground"
                    />
                  )}
                  <Input
                    id="account"
                    {...input}
                    type="text"
                    autoComplete="username"
                    autoCapitalize="none"
                    spellCheck={false}
                    placeholder="用户名或邮箱"
                    className={cn(
                      "h-11 px-3 placeholder:text-sm",
                      library && "pl-10"
                    )}
                    required
                  />
                </div>
              </>
            )}
          </ValidatedField>
          <ValidatedField name="password">
            {(input) => (
              <>
                <FieldLabel htmlFor="password" className="leading-5">
                  密码
                </FieldLabel>
                <div className="relative">
                  {library && (
                    <LockKeyhole
                      aria-hidden="true"
                      className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground"
                    />
                  )}
                  <Input
                    id="password"
                    {...input}
                    type={showPassword ? "text" : "password"}
                    autoComplete="current-password"
                    className={cn("h-11 pr-12 pl-3", library && "pl-10")}
                    required
                    placeholder="请输入密码"
                  />
                  <Button
                    type="button"
                    size="icon"
                    variant="ghost"
                    className="absolute top-0 right-0 size-11 text-muted-foreground"
                    aria-label={showPassword ? "隐藏密码" : "显示密码"}
                    aria-pressed={showPassword}
                    onClick={() => setShowPassword(!showPassword)}
                  >
                    {showPassword ? (
                      <EyeOff aria-hidden="true" className="size-4.5" />
                    ) : (
                      <Eye aria-hidden="true" className="size-4.5" />
                    )}
                  </Button>
                </div>
              </>
            )}
          </ValidatedField>
        </FieldGroup>
        <Button
          type="submit"
          className="mt-3 h-11 w-full gap-2 font-[650] max-md:text-base"
          disabled={pending}
        >
          {pending && (
            <LoaderCircle
              aria-hidden="true"
              className="motion-safe:animate-spin"
            />
          )}
          {pending ? "正在登录…" : "登录"}
        </Button>
      </ValidatedForm>
      {!admin && <RegisterLink />}
      {!admin && (
        <p
          className={cn(
            "mt-5 text-center text-sm text-muted-foreground",
            library && "mt-6 border-t pt-5",
            path && "min-[960px]:text-left"
          )}
        >
          <Link
            href="/forgot-password"
            className="inline-flex min-h-11 items-center text-primary hover:underline"
          >
            忘记密码？
          </Link>
        </p>
      )}
    </>
  )
}
