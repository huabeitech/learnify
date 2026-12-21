import type { Metadata } from "next"
import { PortalUserCenterPage } from "@/features/portal/user-center/page"

export const metadata: Metadata = { title: "练习记录" }

export default function Page() {
  return <PortalUserCenterPage section="practice-records" />
}
