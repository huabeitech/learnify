"use client"

import { useDashboardAccount } from "@/components/dashboard-account"
import { canOpenDashboardPage, type DashboardPage } from "@/lib/dashboard-menu"

export function DashboardAccessNotice({ page }: { page: DashboardPage }) {
  const { profile } = useDashboardAccount()
  if (!profile || canOpenDashboardPage(profile, page)) return null

  return (
    <p
      role="alert"
      className="workspace-panel grid min-h-40 place-items-center text-muted-foreground"
    >
      无权访问此页面
    </p>
  )
}
