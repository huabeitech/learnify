import type { ReactNode } from "react"

import { DashboardAccountProvider } from "@/components/dashboard-account"
import { DashboardNavigation } from "@/components/nav-main"
import { TooltipProvider } from "@/components/ui/tooltip"

export default function DashboardLayout({ children }: { children: ReactNode }) {
  return (
    <DashboardAccountProvider>
      <TooltipProvider>
        <DashboardNavigation>{children}</DashboardNavigation>
      </TooltipProvider>
    </DashboardAccountProvider>
  )
}
