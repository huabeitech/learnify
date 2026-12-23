"use client"
import { useState } from "react"
import { useDashboardAccount } from "@/components/dashboard-account"
import { DashboardAccessNotice } from "@/components/dashboard-access-notice"
import { courseStudio, canOpenDashboardPage } from "@/lib/dashboard-menu"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import {
  courseCategoriesURL,
  type CourseCategoryOverview,
  type ScormPackage,
} from "../api"
import { CourseEditor } from "../CourseEditor"
import { makeCover } from "./cover"
import { Workbench } from "./Workbench"

function Workspace() {
  const options = useResource<{ enabled: boolean }>("/training/scorm-options")
  const categories = useResource<CourseCategoryOverview>(courseCategoriesURL)
  const [seed, set] = useState<{
    pkg: ScormPackage
    summary: string
    graded: boolean
    cover?: File
  }>()
  if (options.error)
    return <ReadError error={options.error} retry={options.reload} />
  if (!options.data?.enabled)
    return (
      <p className="p-5 text-sm">
        {options.data ? "尚未配置 SCORM 播放域名" : "正在加载…"}
      </p>
    )
  return (
    <>
      <Workbench
        apply={async (pkg, graded, content) =>
          set({
            pkg,
            graded,
            summary: Array.from(content.subtitle).slice(0, 200).join(""),
            cover: await makeCover(content),
          })
        }
      />
      {seed && (
        <CourseEditor
          categories={categories.data?.categories}
          seed={seed}
          onClose={() => set(undefined)}
          onSaved={() => set(undefined)}
        />
      )}
    </>
  )
}
export default function Page() {
  const { profile, error, retry } = useDashboardAccount()
  if (error) return <ReadError error={error} retry={retry} />
  if (!profile) return null
  return canOpenDashboardPage(profile, courseStudio) ? (
    <Workspace key={profile.id} />
  ) : (
    <DashboardAccessNotice page={courseStudio} />
  )
}
