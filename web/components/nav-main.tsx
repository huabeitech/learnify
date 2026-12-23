"use client"

import { ExternalLinkIcon } from "lucide-react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import type { CSSProperties, ReactNode } from "react"

import { useResource } from "@/hooks/use-dashboard-paged-list"
import { BrandLogo } from "@/components/brand-logo"
import { TabWorkspace } from "@/components/dashboard/tab-workspace"
import { AppSidebar } from "@/components/app-sidebar"
import { useDashboardAccount } from "@/components/dashboard-account"
import { NavUser } from "@/components/nav-user"
import { cn } from "@/lib/utils"
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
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
  { title: "课程管理", items: courseItems, showSidebar: true },
  { title: "考试管理", items: examItems, showSidebar: true },
  { title: "人员管理", items: personnelItems, showSidebar: true },
]

function navItemClassName(current = false) {
  return cn(
    "inline-flex h-11 shrink-0 items-center rounded-md px-3 text-sm font-medium whitespace-nowrap focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset md:h-9",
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
  const allowedSections = profile
    ? sections
        .map((section) => ({
          ...section,
          items: section.items.filter(
            (item) =>
              canOpenDashboardPage(profile, item) &&
              (item !== courseStudio || options.data?.enabled)
          ),
        }))
        .filter((section) => section.items.length > 0)
    : []
  const visibleSections = allowedSections.length
    ? [
        {
          title: dashboardHome.title,
          items: [dashboardHome],
          showSidebar: false,
        },
        ...allowedSections,
      ]
    : []
  return (
    <WorkspaceShell
      home={dashboardHome.href}
      homeLabel="青禾学院首页"
      menuPath={menuPath}
      sections={visibleSections}
      account={<NavUser />}
      extra={
        <Link
          href="/learn"
          target="_blank"
          rel="noopener noreferrer"
          className={navItemClassName()}
        >
          学员端
          <ExternalLinkIcon aria-hidden="true" className="ml-1 size-3.5" />
        </Link>
      }
    >
      {profile ? (
        <TabWorkspace
          key={JSON.stringify([
            profile.organizationName,
            profile.id ?? profile.username,
          ])}
          profile={profile}
        >
          {children}
        </TabWorkspace>
      ) : (
        <div className="min-h-0 flex-1 overflow-auto p-3 md:p-4">
          {children}
        </div>
      )}
    </WorkspaceShell>
  )
}

export function WorkspaceShell({
  home,
  homeLabel,
  menuPath,
  sections: visibleSections,
  account,
  extra,
  children,
}: {
  home: string
  homeLabel: string
  menuPath: string
  sections: {
    title: string
    items: { href: string; title: string; sidebarTitle?: string }[]
    showSidebar: boolean
  }[]
  account: ReactNode
  extra?: ReactNode
  children: ReactNode
}) {
  const activeSection = visibleSections.find((section) =>
    section.items.some(({ href }) => menuPath === href)
  )
  const sideItems = activeSection?.showSidebar ? activeSection.items : []

  return (
    <SidebarProvider
      defaultOpen={false}
      style={
        {
          "--sidebar-width": "13rem",
          "--sidebar-width-icon": "5rem",
        } as CSSProperties
      }
      className="dashboard-shell h-dvh min-h-0 flex-col overflow-hidden [--dashboard-header-height:6rem] [background:var(--page-background)] md:[--dashboard-header-height:3.5rem]"
    >
      <header className="sticky top-0 z-20 grid h-(--dashboard-header-height) shrink-0 grid-cols-[auto_minmax(0,1fr)_auto] grid-rows-[3.25rem_minmax(0,1fr)] items-center gap-x-3 border-b border-border/40 bg-background px-3 md:grid-rows-1 md:gap-x-7 md:px-4">
        <Link
          href={home}
          aria-label={homeLabel}
          className="col-start-1 row-start-1 flex min-h-11 shrink-0 items-center gap-2 rounded-md font-semibold focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          <BrandLogo decorative />
        </Link>
        <div className="col-span-3 col-start-1 row-start-2 flex min-w-0 items-center gap-1 md:col-span-1 md:col-start-2 md:row-start-1">
          {sideItems.length > 0 && (
            <SidebarTrigger
              className="size-11 shrink-0 md:hidden"
              aria-label="切换侧栏"
            />
          )}
          <nav
            aria-label="一级菜单"
            className="flex min-w-0 gap-2 overflow-x-auto py-1"
          >
            {visibleSections.map((section) => {
              const current = section === activeSection
              return (
                <Link
                  key={section.title}
                  href={section.items[0].href}
                  aria-current={
                    current
                      ? section.showSidebar
                        ? "location"
                        : "page"
                      : undefined
                  }
                  className={navItemClassName(current)}
                >
                  {section.title}
                </Link>
              )
            })}
            {extra}
          </nav>
        </div>
        <div className="col-start-3 row-start-1 justify-self-end">
          {account}
        </div>
      </header>
      <div className="flex min-h-0 min-w-0 flex-1">
        {sideItems.length > 0 && (
          <AppSidebar items={sideItems} pathname={menuPath} />
        )}
        <SidebarInset className="min-h-0 min-w-0 overflow-hidden bg-transparent">
          {children}
        </SidebarInset>
      </div>
    </SidebarProvider>
  )
}
