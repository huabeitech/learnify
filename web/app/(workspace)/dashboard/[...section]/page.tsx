import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { notFound } from "next/navigation"

import { DashboardAccessNotice } from "@/components/dashboard-access-notice"
import { ExamPage } from "@/features/exams/page"
import { dashboardPages, examItems } from "@/lib/dashboard-menu"

export default async function Page({
  params,
}: {
  params: Promise<{ section: string[] }>
}) {
  const { section } = await params
  const href = `/dashboard/${section.join("/")}`
  const edit = /^\/dashboard\/exams\/papers\/([1-9]\d*)\/edit$/.exec(href)
  if (edit && Number.isSafeInteger(Number(edit[1]))) {
    return (
      <WorkspacePage path={href}>
        <ExamPage path="/dashboard/exams/papers" editId={Number(edit[1])} />
      </WorkspacePage>
    )
  }
  const page = dashboardPages.find((page) => page.href === href)
  if (!page) notFound()

  if (examItems.some((item) => item === page))
    return (
      <WorkspacePage path={href}>
        <ExamPage path={href} />
      </WorkspacePage>
    )
  return (
    <WorkspacePage path={href}>
      <DashboardAccessNotice page={page} />
    </WorkspacePage>
  )
}
