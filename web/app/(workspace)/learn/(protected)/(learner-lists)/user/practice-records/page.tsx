import type { Metadata } from "next"
import { LearnerRecords } from "@/features/portal/user-center/records"

export const metadata: Metadata = { title: "练习记录" }

export default function Page() {
  return <LearnerRecords exam={false} />
}
