import { canAccessDashboard, type DashboardUser } from "@/lib/dashboard-menu"

type NavigationItem = {
  label: string
  href: string
  newTab?: boolean
}

const learningItems: NavigationItem[] = [
  { label: "首页", href: "/learn" },
  { label: "课程", href: "/learn/courses" },
  { label: "练习", href: "/learn/practice" },
  { label: "考试", href: "/learn/exams" },
]

const dashboardItem: NavigationItem = {
  label: "管理后台",
  href: "/dashboard",
  newTab: true,
}

export function portalNavigation(profile: DashboardUser | null | undefined) {
  return profile && canAccessDashboard(profile)
    ? [...learningItems, dashboardItem]
    : learningItems
}
