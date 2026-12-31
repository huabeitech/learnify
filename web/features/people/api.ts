import type { UserStatus } from "@/lib/user-status"
import { request } from "@/api/client"
import { permissionDefinitions } from "@/src/generated/permissions"

export type Department = {
  id: number
  name: string
  parentId: number
  members: number
}
export type DepartmentOverview = {
  departments: Department[]
  totalMembers: number
}
export type Member = {
  id: string
  username: string
  displayName: string
  avatarUrl?: string
  email: string | null
  phone: string
  departmentId: number | null
  status: UserStatus
  lastLoginAt: string | null
  createdAt: string
  manageable: boolean
  roleIds: number[]
}
export type Role = {
  id: number
  name: string
  description: string
  roleType: string
}
export type Permission = {
  code: string
  name: string
  module: string
  moduleName: string
  dependencies: string[]
  delegable: boolean
}

export function write<T = null>(path: string, method: string, data?: unknown) {
  return request<T>(path, {
    method,
    ...(data === undefined
      ? {}
      : {
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        }),
  })
}

export function allows(
  user: { isOrgAdmin?: boolean; permissions?: string[] },
  code: string
): boolean {
  const definition = permissionDefinitions.find((item) => item.Code === code)
  return Boolean(
    definition &&
    (user.isOrgAdmin ||
      (user.permissions?.includes(code) &&
        definition.Dependencies.every((dependency) =>
          allows(user, dependency)
        )))
  )
}

export const memberName = (member: Member) =>
  member.displayName || member.username

export function dateTime(value?: string | null) {
  return value ? new Date(value).toLocaleString("sv-SE") : "—"
}
