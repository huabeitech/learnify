"use client"

import { Suspense, useEffect, useState } from "react"
import { useForm } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import Link from "next/link"
import { BrandLogo } from "@/components/brand-logo"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { LoginView } from "@/features/login/login-view"

const schema = z
  .object({
    password: z
      .string()
      .min(8, "至少 8 位")
      .regex(/\p{L}/u, "请包含字母")
      .regex(/\p{Nd}/u, "请包含数字")
      .refine(
        (v) => new TextEncoder().encode(v).length <= 72,
        "密码不能超过 72 字节"
      ),
    repeat: z.string(),
  })
  .refine((v) => v.password === v.repeat, {
    path: ["repeat"],
    message: "两次输入的密码不一致",
  })
type Info = { organization: string; username: string }
async function activate(token: string, password?: string) {
  const res = await fetch(
    "/api/v1/public/activation/" + (password ? "confirm" : "verify"),
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ token, password }),
    }
  )
  const result = await res.json()
  if (!res.ok || result.code !== 0)
    throw new Error(result.message || "激活失败，请稍后重试")
  return result.data as Info
}
function ActivationForm() {
  const [token] = useState(() =>
    typeof window === "undefined"
      ? ""
      : new URLSearchParams(location.hash.slice(1)).get("token") || ""
  )
  const [info, setInfo] = useState<Info>(),
    [error, setError] = useState(""),
    [done, setDone] = useState(false)
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<z.infer<typeof schema>>({ resolver: zodResolver(schema) })
  useEffect(() => {
    history.replaceState(history.state, "", location.pathname + location.search)
    let live = true
    activate(token)
      .then((v) => {
        if (live) setInfo(v)
      })
      .catch((e) => {
        if (live) setError(e.message)
      })
    return () => {
      live = false
    }
  }, [token])
  return (
    <section className="grid gap-5 text-sm">
      <BrandLogo className="mx-auto w-36" />
      <h1 className="text-center text-xl font-semibold">
        {done ? "账号激活成功" : "激活管理员账号"}
      </h1>
      {done ? (
        <p className="text-center">登录密码已设置，请使用新密码登录。</p>
      ) : info ? (
        <form
          className="grid gap-4"
          onSubmit={handleSubmit(async (v) => {
            try {
              setError("")
              await activate(token, v.password)
              setDone(true)
            } catch (e) {
              setError(e instanceof Error ? e.message : "激活失败")
            }
          })}
        >
          <div className="rounded-lg bg-muted p-3 wrap-anywhere">
            {info.organization}
            <div className="text-muted-foreground">
              登录账号　{info.username}
            </div>
          </div>
          {(["password", "repeat"] as const).map((k) => (
            <label key={k} className="grid gap-2">
              {k === "password" ? "设置登录密码" : "确认登录密码"}
              <Input
                {...register(k)}
                className="h-11"
                autoComplete="new-password"
                type="password"
                placeholder={
                  k === "password"
                    ? "至少 8 位，包含字母和数字"
                    : "再次输入密码"
                }
              />
              {errors[k] && (
                <span className="text-destructive">{errors[k].message}</span>
              )}
            </label>
          ))}
          <Button type="submit" className="h-11" disabled={isSubmitting}>
            {isSubmitting ? "正在激活…" : "激活账号并设置密码"}
          </Button>
        </form>
      ) : (
        !error && <p>正在验证激活链接…</p>
      )}
      {error && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
      <Link
        href="/login"
        className="text-center text-foreground underline underline-offset-4"
      >
        {done ? "前往登录" : "返回登录"}
      </Link>
    </section>
  )
}
export default function ActivatePage() {
  return (
    <Suspense>
      <LoginView form={ActivationForm} />
    </Suspense>
  )
}
