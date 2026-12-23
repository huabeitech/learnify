"use client"

import { Building2Icon } from "lucide-react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import type { CSSProperties, ReactNode } from "react"

import { useResource } from "@/hooks/use-dashboard-paged-list"
import { BrandLogo } from "@/components/brand-logo"
import {
  dashboardTitle,
  TabWorkspace,
} from "@/components/dashboard/tab-workspace"
import { AppSidebar } from "@/components/app-sidebar"
import { useDashboardAccount } from "@/components/dashboard-account"
import { WorkspacePreferences } from "@/components/dashboard/workspace-preferences"
import { NavUser } from "@/components/nav-user"
import { cn } from "@/lib/utils"
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
  useSidebar,
} from "@/components/ui/sidebar"
import {
  canOpenDashboardPage,
  courseItems,
  courseStudio,
  dashboardHome,
  examItems,
  personnelItems,
} from "@/lib/dashboard-menu"

const sections = [
  { title: "课程管理", items: courseItems },
  { title: "考试管理", items: examItems },
  { title: "人员管理", items: personnelItems },
]

function navItemClassName(current = false) {
  return cn(
    "inline-flex h-11 shrink-0 items-center rounded-sm px-1.5 text-[13px] font-medium whitespace-nowrap focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset md:h-9 md:px-3 md:text-sm",
    current
      ? "bg-[color:var(--nav-selected-bg)] text-[color:var(--nav-selected-text)]"
      : "bg-transparent text-foreground hover:bg-muted"
  )
}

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
      sidebar={<AppSidebar sections={allowedSections} pathname={menuPath} />}
      header={
        <DashboardHeader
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

function DashboardHeader({
  title,
  organization,
}: {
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
      <NavUser />
    </header>
  )
}

function WorkspaceShell({
  sidebar,
  header,
  children,
}: {
  sidebar?: ReactNode
  header: ReactNode
  children: ReactNode
}) {
  return (
    <SidebarProvider
      mobileMaxWidth={900}
      style={
        {
          "--sidebar-width": "var(--workspace-width, 214px)",
          "--sidebar-width-icon": "68px",
        } as CSSProperties
      }
      className={cn(
        "dashboard-shell h-dvh min-h-0 overflow-hidden [background:var(--page-background)]",
        sidebar && "tenant-workspace"
      )}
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

export function AdminNavigation({
  sections,
  menuPath,
  account,
  children,
}: {
  sections: { title: string; href: string }[]
  menuPath: string
  account: ReactNode
  children: ReactNode
}) {
  return (
    <WorkspaceShell
      header={
        <header className="sticky top-0 z-20 grid h-24 shrink-0 grid-cols-[auto_minmax(0,1fr)_auto] grid-rows-[3.25rem_minmax(0,1fr)] items-center gap-x-3 border-b bg-background px-3 md:h-[60px] md:grid-rows-1 md:gap-x-7 md:px-4">
          <Link
            href="/admin"
            aria-label="平台管理后台"
            className="col-start-1 row-start-1 flex min-h-11 shrink-0 items-center gap-2 rounded-md font-semibold focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
          >
            <BrandLogo decorative />
          </Link>
          <div className="col-span-3 col-start-1 row-start-2 flex min-w-0 items-center gap-1 md:col-span-1 md:col-start-2 md:row-start-1">
            <nav
              aria-label="一级菜单"
              className="no-scrollbar flex min-w-0 gap-1 overflow-x-auto md:gap-2"
            >
              {sections.map(({ href, title }) => (
                <Link
                  key={href}
                  href={href}
                  aria-current={menuPath === href ? "page" : undefined}
                  className={navItemClassName(menuPath === href)}
                >
                  {title}
                </Link>
              ))}
            </nav>
          </div>
          <div className="col-start-3 row-start-1 justify-self-end">
            {account}
          </div>
        </header>
      }
    >
      {children}
    </WorkspaceShell>
  )
}
