import { request, requestDownload } from "@/api/client"
import { packages, type ScormPackage } from "../api"
export const base = "/training/courseware"
export type Turn = {
  prompt: string
  reply: string
  focus?: string
  files?: string[]
  revision: number
  createdAt: string
}
export type AppFiles = {
  html: string
  css: string
  script: string
  test: string[]
}
export type Content = {
  verification?: {
    goal: string
    steps: number
    branches: number
    visual: string
    repairs: string[] | null
  }
  version: number
  app: AppFiles
  title: string
  subtitle: string
  theme: string
  passing: number
  minutes: number
}
export type RecordItem = {
  prompt?: string
  turns?: Turn[]
  focus?: string
  files?: string[]
  partial?: string
  id: number
  title: string
  activity: string
  status: string
  revision: number
  progress: number
  updatedAt: string
  content?: Content
}
export function post<T>(
  path: string,
  body: unknown,
  method = "POST",
  signal?: AbortSignal
) {
  return request<T>(
    base + path,
    {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
      signal,
    },
    90000
  )
}
export async function preparePackage(
  id: number,
  revision: number,
  download: boolean,
  title: string
) {
  let value = await post<ScormPackage>("/" + id + "/package", { revision })
  for (
    let n = 0;
    n < 90 && ["pending", "processing"].includes(value.status);
    n++
  ) {
    await new Promise((resolve) => setTimeout(resolve, 1000))
    value = await request<ScormPackage>(packages + "/" + value.id, {})
  }
  if (value.status !== "ready")
    throw Error(value.error || "课件仍在打包，请稍后重试")
  if (download) {
    const blob = await requestDownload(
      packages + "/" + value.id + "/source",
      90000
    )
    const a = document.createElement("a")
    a.href = URL.createObjectURL(blob)
    a.download = title + ".zip"
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 30000)
  }
  return value
}
export const busy = (record: RecordItem) =>
  record.status === "queued" || record.status === "running"
