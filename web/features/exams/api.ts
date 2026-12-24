import { request } from "@/api/client"
import type { PageResult } from "@/hooks/use-dashboard-paged-list"
import type { QuestionKind } from "@/src/generated/enums"
export type Named = { id: number; name: string }
export type Folder = Named & { parentId: number | null }
export type KnowledgePoint = Folder & { description: string; updatedAt: string }
import type { Option } from "@/api/questions"
export type { Option, Question } from "@/api/questions"
export type Material = Named & {
  categoryId?: number
  versionId: number
  items: {
    questionId: string
    title: string
    defaultPoints?: boolean
    points: number
    kind?: QuestionKind
    options?: Option[]
  }[]
}
export const training = "/training"
export const get = <T>(url: string) => request<T>(url, { cache: "no-store" })
// Reference selectors that need a complete option set use the same paginated API.
export async function getAllPages<T>(url: string): Promise<T[]> {
  const items: T[] = []
  for (let page = 1; ; page++) {
    const result = await get<PageResult<T>>(
      url +
        (url.includes("?") ? "&" : "?") +
        new URLSearchParams({ page: String(page), pageSize: "100" })
    )
    items.push(...result.items)
    if (items.length >= result.total || result.items.length < 100) return items
  }
}
export const write = (
  url: string,
  data?: unknown,
  method: "post" | "put" | "delete" = "post"
) =>
  request<void>(url, {
    method,
    headers:
      data === undefined ? undefined : { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  })
export function saveFile(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement("a")
  a.href = url
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
