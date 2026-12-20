import type { ReactNode } from "react"
import { PortalLayout } from "@/features/portal/layout"

export default function Layout({ children }: { children: ReactNode }) {
  return <PortalLayout variant="learning">{children}</PortalLayout>
}
