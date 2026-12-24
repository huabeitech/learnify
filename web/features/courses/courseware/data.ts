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
export const themes = {
  ocean: ["海蓝", "#2054d6"],
  jade: ["森绿", "#007561"],
  sunset: ["赤橙", "#b63d21"],
  iris: ["紫藤", "#6241be"],
  ink: ["墨灰", "#374151"],
  sand: ["麦金", "#89561a"],
  rose: ["玫瑰", "#ab3359"],
  night: ["夜幕", "#142039"],
} as const
export type Theme = keyof typeof themes
export type Choice = {
  speaker?: string
  question: string
  options: {
    text: string
    correct: boolean
    response?: string
    feedback: string
    followUp?: Choice
  }[]
}
type Point = { title: string; body: string }
export type Block = {
  id: string
  text?: string
  note?: string
  steps?: Point[]
  order?: Point[]
  cards?: Point[]
  table?: { headers: string[]; rows: string[][] }
  range?: {
    question: string
    min: number
    max: number
    target: number
    unit: string
    feedback: string
  }
  choice?: Choice
  match?: { term: string; meaning: string; feedback: string }[]
}
export type Scene = {
  id: string
  title: string
  goal: string
  visual?: {
    source?: string
    description: string
    image?: string
    markers?: { x: number; y: number; label: string; detail: string }[]
  }
  blocks: Block[]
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
  scenes: Scene[]
  title: string
  subtitle: string
  theme: Theme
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
