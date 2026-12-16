import type { Metadata } from "next"
import { notFound } from "next/navigation"
import { PracticeDetailPage } from "@/features/portal/practice/detail"

export const metadata: Metadata = { title: "练习详情" }
export default async function Page({
  params,
  searchParams,
}: {
  params: Promise<{ id: string }>
  searchParams: Promise<{ mode?: string | string[] }>
}) {
  const { id } = await params
  if (!/^[1-9]\d*$/.test(id) || !Number.isSafeInteger(Number(id))) notFound()
  const { mode } = await searchParams
  return <PracticeDetailPage id={id} showResult={mode === "answer"} />
}
