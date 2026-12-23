import { request } from "@/api/client"

export const base = "/training/courseware"
export const kinds = {
  goals: "学习目标",
  article: "图文讲解",
  cards: "知识卡片",
  steps: "操作步骤",
  compare: "对比讲解",
  notice: "重点提示",
  summary: "知识总结",
  scenario: "情景选择",
  hotspot: "热点探索",
  flip: "翻转卡片",
  judgment: "判断练习",
  practice: "单选练习",
  single: "单选题",
  multiple: "多选题",
  boolean: "判断题",
}
export type Kind = keyof typeof kinds
export const themes = {
  tech: "科技蓝",
  business: "商务简约",
  green: "清新自然",
  safety: "安全警示",
}
export type Item = { text: string; feedback: string; correct: boolean }
export type Page = {
  id: string
  kind: Kind
  title: string
  text: string
  image?: string
  items: Item[] | null
  source?: string
}
export type AppFiles = {
  html: string
  css: string
  script: string
  test: string[]
}
export type Content = {
  version: number
  app?: AppFiles
  title: string
  subtitle: string
  theme: string
  passing: number
  minutes: number
  pages: Page[]
  cover?: string
  warnings?: string[]
}
export type RecordItem = {
  prompt?: string
  turns?: { prompt: string; reply: string; revision: number }[]
  id: number
  title: string
  activity: string
  status: string
  revision: number
  progress: number
  updatedAt: string
  content?: Content
}
export const quiz = (p: Page) =>
  ["single", "multiple", "boolean"].includes(p.kind)
export const busy = (r: RecordItem) =>
  r.status === "running" || r.status === "queued"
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
export const selectStyle =
  "h-10 w-full min-w-0 rounded-md border bg-background px-2 text-sm md:h-8"
export const labelStyle = "grid min-w-0 gap-1.5 text-sm font-medium"
export function newItems(kind: Kind) {
  if (kind === "notice" || kind === "article") return []
  return Array.from({ length: kind === "multiple" ? 3 : 2 }, (_, i) => ({
    text: kind === "boolean" || kind === "judgment" ? ["正确", "错误"][i] : "",
    feedback: "",
    correct: i === 0 || (kind === "multiple" && i === 1),
  }))
}
