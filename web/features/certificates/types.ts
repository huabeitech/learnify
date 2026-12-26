import { request } from "@/api/client"
import type { Sheet } from "./layout"
export type Design = {
  pages?: Sheet[]
  title: string
  issuer: string
  body: string
  style: string
  prefix: string
  duration: number
  unit: string
  logo: string
  seal: string
}
export type Certificate = {
  id: number
  name: string
  design: Design
  enabled: boolean
  public: boolean
  ruleCount: number
  count: number
}
export type Option = {
  id: string
  name: string
  department?: string
  departmentId?: number
  condition?: string
  ruleId?: number
}
export type Options = {
  organization: string
  sources: Option[] | null
  people: Option[] | null
}
export type Issue = {
  id: number
  number: string
  token: string
  holder: string
  name: string
  department: string
  source: string
  date: string
  achieved: string
  until: string
  status: string
  reason: string
  note: string
  actor: string
  revokedBy: string
  revokedAt: string | null
  proof: Design & {
    course: string
    exam: string
    score: number | null
    pass: number | null
    organization: string
    confirmed: string
  }
}
export const variables = [
  "证书名称",
  "颁发单位",
  "证书编号",
  "学员姓名",
  "所属部门",
  "组织名称",
  "课程名称",
  "考试名称",
  "考试成绩",
  "达标日期",
  "颁发日期",
  "有效期至",
]
export const states = ["有效", "即将到期", "已过期", "已撤销", "待核查"]
export const sourceName = (key: string) =>
  key === "manual"
    ? "手动颁发"
    : key.startsWith("course:")
      ? "课程结业"
      : "考试通过"
export const post = <T>(path: string, data: unknown) =>
  request<T>(
    path,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(data),
    },
    60000
  )
