import type { Metadata } from "next"
import { PracticeListPage } from "@/features/portal/practice/list"

export const metadata: Metadata = { title: "我的练习" }
export default function Page() {
  return <PracticeListPage />
}
