import { request } from "@/api/client"

export const profileUpdatedEvent = "learnify.profile-updated"

export type CurrentUser = {
  mustChangePassword?: boolean
  displayName: string
  username: string
  email: string | null
  phone: string
  organizationName?: string
  organizationId?: number
  avatarUrl: string
  isOrgAdmin?: boolean
  permissions?: string[]
  id?: string
  roleIds?: number[]
}

export function uploadAvatar(body: Blob) {
  return request<string>("/auth/avatar", {
    method: "PUT",
    headers: { "Content-Type": "image/png" },
    body,
  })
}
