import type { Metadata } from "next"
import { PortalUserCenterPage } from "@/features/portal/user-center/page"

export const metadata: Metadata = { title: "试题收藏" }

export default function Page() {
  return <PortalUserCenterPage section="favorites" />
}
