import type { Metadata } from "next"
import { LearnerRecords } from "@/features/portal/user-center/records"

export const metadata: Metadata = { title: "考试记录" }

export default function Page() {
  return <LearnerRecords exam={true} />
}
