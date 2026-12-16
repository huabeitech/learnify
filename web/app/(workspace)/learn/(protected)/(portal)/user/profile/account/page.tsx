import type { Metadata } from "next"
import { PortalProfilePage } from "@/features/portal/profile/page"

export const metadata: Metadata = { title: "账号设置" }

export default function Page() {
  return <PortalProfilePage section="account" />
}
