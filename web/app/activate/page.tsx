"use client"
import { useEffect, useState } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { BrandLogo } from "@/components/brand-logo"
import { request, setAccessToken } from "@/api/client"
const schema = z
  .object({
    password: z
      .string()
      .min(8)
      .regex(/[a-zA-Z]/)
      .regex(/[0-9]/)
      .refine((v) => new TextEncoder().encode(v).length <= 72),
    repeat: z.string(),
  })
  .refine((v) => v.password === v.repeat)
async function activate(action: string, token: string, password?: string) {
  const response = await fetch("/api/v1/public/activation/" + action, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ token, password }),
  })
  const result = await response.json()
  if (!response.ok || result.code !== 0)
    throw new Error(result.message || "激活失败")
  return result.data.email as string
}
export default function Activate() {
  const [token, setToken] = useState("")
  const [email, show] = useState("")
  const [error, fail] = useState("")
  const [done, finish] = useState(false)
  const {
    register,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<z.infer<typeof schema>>({ resolver: zodResolver(schema) })
  useEffect(() => {
    const value = location.hash.slice(1)
    if (!value) return
    history.replaceState(null, "", location.pathname)
    activate("verify", value)
      .then((address) => {
        setToken(value)
        show(address)
      })
      .catch((e) => fail(e.message))
  }, [])
  async function save({ password }: z.infer<typeof schema>) {
    fail("")
    try {
      await activate("confirm", token, password)
    } catch (e) {
      fail((e as Error).message)
      return
    }
    finish(true)
    try {
      const session = await request<{ accessToken: string }>("/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ account: email, password }),
      })
      setAccessToken(session.accessToken)
      location.replace("/dashboard")
    } catch {
      fail("账号已激活，请使用邮箱和新密码登录。")
    }
  }
  return (
    <main className="grid min-h-svh place-items-center bg-muted/40 p-4">
      <section className="rounded-xl grid w-full max-w-md gap-5 border bg-card p-6 shadow-sm sm:p-9">
        <BrandLogo className="w-40" />
        <h1 className="text-xl font-semibold">
          {done ? "账号已激活" : "激活账号"}
        </h1>
        {email && !done ? (
          <form
            className="grid gap-4"
            onSubmit={handleSubmit(save, () =>
              fail(
                "密码须包含字母和数字，至少 8 位且不超过 72 字节，两次输入须一致。"
              )
            )}
          >
            <p className="break-all text-muted-foreground">{email}</p>
            {(["password", "repeat"] as const).map((k) => (
              <label key={k} className="grid gap-2">
                {k === "password" ? "设置密码" : "确认密码"}
                <Input
                  className="h-11"
                  type="password"
                  autoComplete="new-password"
                  required
                  {...register(k)}
                />
              </label>
            ))}
            <Button className="h-11" type="submit" disabled={isSubmitting}>
              激活并登录
            </Button>
          </form>
        ) : (
          !done && !error && <p>{"请使用平台提供的完整激活链接。"}</p>
        )}
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        <a className="text-sm text-primary" href="/login">
          前往登录
        </a>
      </section>
    </main>
  )
}
