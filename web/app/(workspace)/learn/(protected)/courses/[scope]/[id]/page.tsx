import type { Metadata } from "next"
import { notFound } from "next/navigation"
import { LearningPage } from "@/features/portal/courses/detail"
import { PortalLayout } from "@/features/portal/layout"

export const metadata: Metadata = { title: "课程详情" }

export default async function Page({
  params,
  searchParams,
}: {
  params: Promise<{ scope: string; id: string }>
  searchParams: Promise<{ read?: string }>
}) {
  const { scope, id } = await params
  if (!["library", "learning"].includes(scope) || !/^\d+$/.test(id)) notFound()
  const reading = scope === "learning" && (await searchParams).read === "1"
  const page = (
    <LearningPage
      key={scope + id}
      path={`/courses/${scope}/${id}`}
      preview={scope === "library"}
      reading={reading}
    />
  )
  return reading ? (
    page
  ) : (
    <PortalLayout variant="tasks">
      <div className="[--primary:var(--system-primary)]">{page}</div>
    </PortalLayout>
  )
}
