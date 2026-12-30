import { NextRequest, NextResponse } from "next/server"

const cookie = "__Host-learnify-admin"
const routes = [
  /^mail-records(?:\/\d+(?:\/resend)?)?$/,
  /^organizations\/\d+\/users\/[a-f0-9-]+\/activation\/(?:email|resend|password)$/,

  /^(plans|service-requests|model-rates|token-stats|organizations\/\d+\/(billing(?:\/resolve)?|credits|reconcile))$/,
  /^auth\/(login|logout|me|password|profile|avatar(?:\/[a-f0-9-]+)?)$/,
  /^(logs|users|overview|organization-options)$/,
  /^administrators(?:\/[a-f0-9-]+(?:\/(reset-password|status))?)?$/,
  /^organizations(?:\/\d+(?:\/status|\/users\/[a-f0-9-]+(?:\/(reset-password|status))?)?)?$/,
]
async function proxy(
  req: NextRequest,
  ctx: { params: Promise<{ path: string[] }> }
) {
  const path = (await ctx.params).path.join("/")
  if (!routes.some((r) => r.test(path)))
    return new Response(null, { status: 404 })
  const method = req.method,
    login = path === "auth/login",
    avatar = path.startsWith("auth/avatar/")
  if (method !== "GET") {
    const protocol =
      process.env.NODE_ENV === "production"
        ? "https"
        : req.nextUrl.protocol.slice(0, -1)
    if (
      req.headers.get("origin") !==
        protocol + "://" + req.headers.get("host") ||
      req.headers.get("x-learnify-admin") !== "1"
    )
      return new Response(null, { status: 403 })
  }
  const headers = new Headers()
  const token = req.cookies.get(cookie)?.value
  if (!login && token) headers.set("Authorization", "Bearer " + token)
  headers.set(
    "Content-Type",
    path === "auth/avatar" ? "image/png" : "application/json"
  )
  headers.set("User-Agent", req.headers.get("user-agent") || "")
  const ip = req.headers.get("x-real-ip")
  if (ip) headers.set("X-Real-IP", ip)
  const url = new URL(
    "/api/v1/admin/" + path,
    process.env.LEARNIFY_API_ORIGIN ?? "http://127.0.0.1:8080"
  )
  url.search = req.nextUrl.search
  const init: RequestInit & { duplex: "half" } = {
    method,
    headers,
    cache: "no-store",
    redirect: "error",
    body: method === "GET" ? undefined : req.body,
    duplex: "half",
  }
  const res = await fetch(url, init)
  if (avatar && res.ok)
    return new Response(res.body, {
      headers: {
        "Content-Type": "image/png",
        "Cache-Control": "private,no-store",
      },
    })
  const body = await res.json()
  const session = login && res.ok ? body.data : null
  if (session) body.data = session.user
  const response = NextResponse.json(body, {
    status: res.status,
    headers: { "Cache-Control": "private,no-store" },
  })
  if (
    session ||
    path === "auth/logout" ||
    (path === "auth/password" && res.ok)
  ) {
    response.cookies.set(cookie, session?.accessToken ?? "", {
      secure: true,
      httpOnly: true,
      sameSite: "strict",
      path: "/",
      expires: session ? new Date(session.expiresAt) : new Date(0),
    })
  }
  return response
}
export { proxy as GET, proxy as POST, proxy as PATCH, proxy as PUT }
