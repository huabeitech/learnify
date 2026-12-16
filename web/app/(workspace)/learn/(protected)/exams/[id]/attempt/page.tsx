import type { Metadata } from "next"
import { notFound } from "next/navigation"
import { ExamAttemptPage } from "@/features/portal/exams/attempt"

export const metadata: Metadata = { title: "考试作答" }

export default async function Page({
  params,
  searchParams,
}: {
  searchParams: Promise<{ attemptId?: string }>
  params: Promise<{ id: string }>
}) {
  const { id } = await params
  if (!/^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i.test(id)) notFound()
  return <ExamAttemptPage id={id} attemptId={(await searchParams).attemptId} />
}
