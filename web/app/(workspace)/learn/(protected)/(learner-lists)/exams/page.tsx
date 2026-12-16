import type { Metadata } from "next"
import { ExamListPage } from "@/features/portal/exams/list"

export const metadata: Metadata = { title: "我的考试" }

export default function Page() {
  return <ExamListPage />
}
