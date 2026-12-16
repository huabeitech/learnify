import type { Metadata } from "next"
import { notFound } from "next/navigation"
import { PortalLayout } from "@/features/portal/layout"
import { ExamDetailPage } from "@/features/portal/exams/detail"

export const metadata: Metadata = { title: "考试详情" }

export default async function Page({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = await params
  if (!/^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i.test(id)) notFound()
  return (
    <PortalLayout variant="tasks">
      <ExamDetailPage id={id} />
    </PortalLayout>
  )
}
