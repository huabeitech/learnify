import type { Metadata } from "next"
import { PortalUserCenterPage } from "@/features/portal/user-center/page"

export const metadata: Metadata = { title: "我的证书" }

export default function Page() {
  return <PortalUserCenterPage section="certificates" />
}
