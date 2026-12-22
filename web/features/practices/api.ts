import { useEffect, useState } from "react"
import { getAllPages } from "@/features/exams/api"

import type { Department } from "@/features/people/api"
import type { Audience, Practice } from "./types"

export const emptyAudience = (): Audience => ({
  users: [],
  departments: [],
  all: false,
})
export const management = "/training/practices"

export type PracticeStatus = "draft" | "published" | "expired"

export function practiceStatus(
  practice: Pick<Practice, "publishedAt" | "deadlineAt">
): PracticeStatus {
  if (!practice.publishedAt) return "draft"
  if (practice.deadlineAt && Date.parse(practice.deadlineAt) <= Date.now())
    return "expired"
  return "published"
}

export const practiceStatusMeta: Record<
  PracticeStatus,
  { label: string; color: string }
> = {
  draft: { label: "草稿", color: "default" },
  published: { label: "已发布", color: "success" },
  expired: { label: "已截止", color: "warning" },
}

export type AudienceSources = {
  people: {
    id: string
    name: string
    username?: string
    departmentId: number | null
  }[]
  departments: Department[]
}

export function useAudienceSources(
  enabled = true,
  scope: "practice" | "exam" | "assignment" = "practice"
) {
  const [sources, setSources] = useState<AudienceSources>()
  const [error, setError] = useState("")
  const [retry, setRetry] = useState(0)

  useEffect(() => {
    if (!enabled) return
    let active = true
    const prefix =
      scope === "assignment"
        ? "/training/course-assignments"
        : "/training/exams"
    Promise.all([
      getAllPages<AudienceSources["people"][number]>(
        scope !== "practice" ? prefix + "/people" : "/training/practice-people"
      ),
      getAllPages<Department>(
        scope !== "practice"
          ? prefix + "/departments"
          : "/training/practice-departments"
      ),
    ])
      .then(([people, departments]) => {
        if (active) {
          setSources({ people, departments })
          setError("")
        }
      })
      .catch((e: unknown) => {
        if (active)
          setError(e instanceof Error ? e.message : "加载参与范围数据失败")
      })
    return () => {
      active = false
    }
  }, [enabled, retry, scope])

  function reload() {
    setError("")
    setRetry((v) => v + 1)
  }

  return { sources, error, reload }
}
