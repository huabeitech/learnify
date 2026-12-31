"use client"

import { Building2Icon } from "lucide-react"
import { usePathname } from "next/navigation"
import type { CSSProperties, ReactNode } from "react"

import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  dashboardTitle,
  TabWorkspace,
} from "@/components/dashboard/tab-workspace"
import { AppSidebar } from "@/components/app-sidebar"
import { useDashboardAccount } from "@/components/dashboard-account"
import { WorkspacePreferences } from "@/components/dashboard/workspace-preferences"
import { NavUser } from "@/components/nav-user"
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
  useSidebar,
} from "@/components/ui/sidebar"
import {
  canOpenDashboardPage,
  certificateItems,
  courseItems,
  courseStudio,
  dashboardHome,
  examItems,
  personnelItems,
} from "@/lib/dashboard-menu"

const sections = [
  { title: "课程管理", items: courseItems },
  { title: "考试管理", items: examItems },
  { title: "证书管理", items: certificateItems },
  { title: "人员管理", items: personnelItems },
]

export function DashboardNavigation({ children }: { children: ReactNode }) {
  const pathname = usePathname()
  const menuPath = /^\/dashboard\/exams\/papers\/\d+\/edit$/.test(pathname)
    ? "/dashboard/exams/papers"
    : pathname
  const { profile } = useDashboardAccount()
  const options = useResource<{ enabled: boolean }>(
    profile && canOpenDashboardPage(profile, courseStudio)
      ? "/training/scorm-options"
      : ""
  )
  if (!profile) return null
  const allowedSections = sections
    .map((section) => ({
      ...section,
      items: section.items.filter(
        (item) =>
          canOpenDashboardPage(profile, item) &&
          (item !== courseStudio || options.data?.enabled)
      ),
    }))
    .filter((section) => section.items.length > 0)
  return (
    <WorkspaceShell
      platform="dashboard"
      sidebar={
        <AppSidebar
          home={dashboardHome}
          showLearnerLink
          sections={allowedSections}
          pathname={menuPath}
        />
      }
      header={
        <WorkspaceHeader
          account={<NavUser />}
          title={dashboardTitle(pathname, profile) ?? dashboardHome.title}
          organization={profile.organizationName}
        />
      }
    >
      <TabWorkspace
        key={JSON.stringify([
          profile.organizationName,
          profile.id ?? profile.username,
        ])}
        profile={profile}
      >
        {children}
      </TabWorkspace>
    </WorkspaceShell>
  )
}

export function WorkspaceHeader({
  account,
  title,
  organization,
}: {
  account: ReactNode
  title: string
  organization?: string
}) {
  const { open, isMobile, openMobile } = useSidebar()
  const expanded = isMobile ? openMobile : open
  return (
    <header className="flex h-[60px] shrink-0 items-center gap-2 border-b bg-background px-2 md:gap-4 md:px-3">
      <SidebarTrigger
        aria-label={expanded ? "收起侧栏" : "展开侧栏"}
        aria-expanded={expanded}
        className="size-11 shrink-0 text-muted-foreground min-[901px]:size-9 [&_svg]:size-[18px]"
      />
      <div className="h-5 border-l" />
      <h1
        className="min-w-0 flex-1 truncate text-[15px] font-semibold"
        title={title}
      >
        {title}
      </h1>
      {organization && (
        <div className="hidden max-w-[40%] items-center gap-2 border-r pr-5 text-sm text-muted-foreground sm:flex">
          <Building2Icon className="size-4 shrink-0 text-(--nav-selected-text)" />
          <span className="truncate" title={organization}>
            {organization}
          </span>
        </div>
      )}
      {account}
    </header>
  )
}

export function WorkspaceShell({
  platform,
  sidebar,
  header,
  children,
}: {
  platform: "dashboard" | "admin"
  sidebar: ReactNode
  header: ReactNode
  children: ReactNode
}) {
  return (
    <SidebarProvider
      storageKey={`learnify.${platform}.sidebar-open`}
      mobileMaxWidth={900}
      style={
        {
          "--sidebar-width": "var(--workspace-width, 214px)",
          "--sidebar-width-icon": "68px",
        } as CSSProperties
      }
      className="dashboard-shell h-dvh min-h-0 overflow-hidden [background:var(--page-background)]"
    >
      {sidebar}
      <SidebarInset className="min-h-0 min-w-0 overflow-hidden bg-transparent">
        <WorkspacePreferences>
          {header}
          {children}
        </WorkspacePreferences>
      </SidebarInset>
    </SidebarProvider>
  )
}
