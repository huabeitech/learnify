import { getAccessToken, request } from "@/api/client"

export const profileUpdatedEvent = "learnify.profile-updated"
export const avatarFileTypes = "image/jpeg,image/png,image/webp"

export type CurrentUser = {
  mustChangePassword?: boolean
  displayName: string
  username: string
  email: string | null
  phone: string
  organizationName?: string
  avatarUrl: string
  isOrgAdmin?: boolean
  permissions?: string[]
  id?: string
  roleIds?: number[]
}

export async function uploadAvatar(file: File) {
  const token = getAccessToken()
  if (
    !avatarFileTypes.split(",").includes(file.type) ||
    file.size > 8 * 1024 * 1024
  ) {
    throw new Error("请选择 8 MB 以内的 JPG、PNG 或 WebP 图片")
  }

  const bitmap = await createImageBitmap(file).catch(() => {
    throw new Error("无法读取这张图片")
  })

  let body: Blob
  try {
    const canvas = document.createElement("canvas")
    canvas.width = canvas.height = 256
    const ctx = canvas.getContext("2d")
    if (!ctx) throw new Error("无法处理这张图片")

    const size = Math.min(bitmap.width, bitmap.height)
    ctx.drawImage(
      bitmap,
      (bitmap.width - size) / 2,
      (bitmap.height - size) / 2,
      size,
      size,
      0,
      0,
      256,
      256
    )
    body = await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob((blob) => {
        if (blob) resolve(blob)
        else reject(new Error("无法处理这张图片"))
      }, "image/png")
    })
  } finally {
    bitmap.close()
  }

  if (!token || token !== getAccessToken())
    throw new Error("登录状态已变更，请重试")
  return request<string>("/auth/avatar", {
    method: "PUT",
    headers: { "Content-Type": "image/png" },
    body,
  })
}
