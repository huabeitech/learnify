import { currentPagePath, loginHref } from "@/lib/login-redirect"

const accessTokenKey = "learnify.access-token"
const accessTokenChangedEvent = "learnify.access-token-changed"

export function subscribeAccessToken(onChange: () => void) {
  const onStorage = (event: StorageEvent) => {
    if (
      event.storageArea === localStorage &&
      (event.key === accessTokenKey || event.key === null)
    )
      onChange()
  }
  window.addEventListener(accessTokenChangedEvent, onChange)
  window.addEventListener("storage", onStorage)
  return () => {
    window.removeEventListener(accessTokenChangedEvent, onChange)
    window.removeEventListener("storage", onStorage)
  }
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status?: number
  ) {
    super(message)
  }
}

export function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback
}

export function setAccessToken(token: string) {
  localStorage.setItem(accessTokenKey, token)
  window.dispatchEvent(new Event(accessTokenChangedEvent))
}

export function getAccessToken() {
  return localStorage.getItem(accessTokenKey)
}

export function clearAccessToken() {
  localStorage.removeItem(accessTokenKey)
  window.dispatchEvent(new Event(accessTokenChangedEvent))
}

export async function requestAvatar(url: string, signal: AbortSignal) {
  const token = getAccessToken()
  if (!token || !/^\/api\/v1\/org\/auth\/avatar\/[a-f\d-]+$/i.test(url)) {
    return null
  }

  const response = await fetch(url, {
    headers: { Authorization: `Bearer ${token}` },
    redirect: "error",
    signal: AbortSignal.any([signal, AbortSignal.timeout(10_000)]),
  })
  return response.ok ? response.blob() : null
}

async function requestResponse(
  path: string,
  init: RequestInit,
  timeout: number
) {
  // A rejected password says nothing about an existing session in another tab.
  const token = path === "/auth/login" ? null : getAccessToken()
  const headers = new Headers(init.headers)
  if (token) {
    headers.set("Authorization", `Bearer ${token}`)
  }

  const response = await fetch(`/api/v1/org${path}`, {
    ...init,
    headers,
    signal: init.signal
      ? AbortSignal.any([init.signal, AbortSignal.timeout(timeout)])
      : AbortSignal.timeout(timeout),
  }).catch(() => {
    throw new ApiError("无法连接服务，请稍后重试")
  })
  return { response, token }
}

function handleUnauthorized(token: string | null) {
  if (token && token === getAccessToken()) {
    clearAccessToken()
    if (!["/login", "/learn/login"].includes(window.location.pathname))
      window.location.replace(loginHref(currentPagePath()))
  }
}

export async function requestFile(
  path: string,
  init: RequestInit,
  timeout: number
) {
  const { response, token } = await requestResponse(
    path,
    { ...init, redirect: "error" },
    timeout
  )
  if (response.status === 401) handleUnauthorized(token)
  if (!response.ok && response.status !== 304) {
    const body = await response.json().catch(() => null)
    throw new ApiError(body?.message || "下载失败，请重试", response.status)
  }
  return response
}

export async function requestDownload(path: string, timeout = 10_000) {
  const response = await requestFile(path, { cache: "no-store" }, timeout)
  return response.blob()
}

export async function request<T>(
  path: string,
  init: RequestInit,
  timeout = 10_000
): Promise<T> {
  const { response, token } = await requestResponse(path, init, timeout)
  const body = await response.json().catch(() => null)

  if (response.status === 401 || body?.code === 40100) {
    handleUnauthorized(token)
  }

  if (!response.ok || body?.code !== 0 || !("data" in body)) {
    throw new ApiError(
      typeof body?.message === "string" && body.message
        ? body.message
        : "服务暂时不可用，请稍后重试",
      response.status
    )
  }
  return body.data
}
