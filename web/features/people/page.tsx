"use client"

import { useDashboardAccount } from "@/components/dashboard-account"
import { DashboardAccessNotice } from "@/components/dashboard-access-notice"
import { canOpenDashboardPage, personnelItems } from "@/lib/dashboard-menu"
import { Departments } from "./departments"
import { Permissions } from "./permissions"
import { Loading, ReadError } from "./shared"

export function PeoplePage({ kind }: { kind: "departments" | "permissions" }) {
  const { profile, error, retry } = useDashboardAccount()
  const departments = kind === "departments"
  const page = personnelItems[departments ? 0 : 1]
  const allowed = profile && canOpenDashboardPage(profile, page)

  if (error) return <ReadError error={error} retry={retry} />
  if (!profile) return <Loading />
  if (!allowed) return <DashboardAccessNotice page={page} />

  return departments ? (
    <Departments user={profile} />
  ) : (
    <Permissions user={profile} />
  )
}
