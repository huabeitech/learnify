"use client"
import { useParams } from "next/navigation"
import Link from "next/link"
import { ShieldCheck, ShieldAlert } from "lucide-react"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { getAccessToken } from "@/api/client"
import { loginHref } from "@/lib/login-redirect"
type Verification = {
  name: string
  number: string
  holder: string
  issuer: string
  date: string
  until: string
  status: string
}
export default function Page() {
  const { token } = useParams<{ token: string }>()
  const safe = encodeURIComponent(token)
  const external = useResource<Verification>("/public-certificates/" + safe)
  const internal = useResource<Verification>(
    external.error && getAccessToken() ? "/certificate-check/" + safe : ""
  )
  const row = external.data ?? internal.data
  const valid = row && ["有效", "即将到期"].includes(row.status)
  return (
    <main className="grid min-h-dvh place-items-center bg-muted px-3 py-10">
      <section className="rounded-xl grid w-full max-w-md min-w-0 gap-5 border bg-card p-6 text-center shadow-sm">
        <h1 className="text-lg font-semibold">Learnify · 电子证书查验</h1>
        {row ? (
          <>
            {valid ? (
              <ShieldCheck className="mx-auto size-16 text-emerald-600" />
            ) : (
              <ShieldAlert className="mx-auto size-16 text-destructive" />
            )}
            <strong className="text-2xl">证书{row.status}</strong>
            <h2>{row.name}</h2>
            <dl className="grid gap-4 border-t pt-5 text-sm">
              {Object.entries({
                持有人: row.holder,
                颁发单位: row.issuer,
                证书编号: row.number,
                颁发日期: row.date,
                有效期至: row.until,
              }).map(([k, v]) => (
                <div key={k} className="flex justify-between gap-4">
                  <dt className="shrink-0 text-muted-foreground">{k}</dt>
                  <dd className="text-right wrap-anywhere">{v}</dd>
                </div>
              ))}
            </dl>
          </>
        ) : external.error && (!getAccessToken() || internal.error) ? (
          <>
            <p>未找到证书或未开放查验</p>
            <Link
              className="py-3 text-primary underline"
              href={loginHref("/verify/" + safe)}
            >
              登录组织账号查验
            </Link>
            <button
              onClick={() => {
                external.reload()
                internal.reload()
              }}
            >
              重试
            </button>
          </>
        ) : (
          <p>正在查验…</p>
        )}
      </section>
    </main>
  )
}
