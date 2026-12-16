import type { Metadata } from "next"
import { PortalProfilePage } from "@/features/portal/profile/page"

export const metadata: Metadata = { title: "个人资料" }

export default function Page() {
  return <PortalProfilePage section="profile" />
}
