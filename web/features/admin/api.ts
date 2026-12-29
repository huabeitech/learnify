import type { UserStatus } from "@/lib/user-status"
import { ApiError } from "@/api/client"
export type Person = {
  userType: "admin" | "user"
  id: string
  username: string
  displayName: string
  email?: string
  phone: string
  organizationId: number
  organizationName: string
  roleNames?: string[]
  departmentName?: string
  avatarUrl?: string
  status: UserStatus
  createdAt: string
  lastLoginAt?: string
}
export type Org = {
  planName: string
  memberLimit: number
  serviceEnd: string
  serviceStatus: string
  pendingRequests?: number
  id: number
  name: string
  code: string
  enabled: boolean
  admins?: string[]
  users: number
  courses: number
  exams: number
  createdAt: string
}
export type Log = {
  id: number
  operatorName: string
  target: string
  action: string
  organizationId: number
  success: boolean
  clientIp: string
  createdAt: string
}
export const date = (v?: string) =>
  v ? new Date(v).toLocaleString("zh-CN", { hour12: false }) : "—"
export async function admin<T>(
  path: string,
  init: RequestInit = {}
): Promise<T> {
  const response = await fetch("/admin/api/" + path, {
    ...init,
    cache: "no-store",
    headers: {
      "X-Learnify-Admin": "1",
      "Content-Type":
        init.body instanceof Blob ? "image/png" : "application/json",
    },
  })
  if (response.status === 401 && path !== "auth/login") {
    location.replace(
      "/admin/login?next=" + encodeURIComponent(location.pathname)
    )
  }
  const body = await response.json().catch(() => null)
  if (!response.ok || body?.code !== 0)
    throw new ApiError(body?.message || "请求失败，请重试", response.status)
  return body.data
}
export function write(path: string, method: string, data: unknown) {
  return admin(path, { method, body: JSON.stringify(data) })
}

export function accountPath(user: Person) {
  return user.userType === "admin"
    ? "administrators/" + user.id
    : "organizations/" + user.organizationId + "/users/" + user.id
}

export function updateStatus(target: Org | Person, enabled: boolean) {
  return "enabled" in target
    ? write("organizations/" + target.id + "/status", "PATCH", { enabled })
    : write(accountPath(target) + "/status", "PATCH", {
        status: enabled ? 1 : 2,
      })
}

export function adminAvatarSrc(url?: string) {
  return url ? "/admin/api/auth/avatar/" + url.split("/").pop() : undefined
}
