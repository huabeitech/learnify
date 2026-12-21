import {
  BookOpen,
  ClipboardCheck,
  House,
  LayoutDashboard,
  ListChecks,
} from "lucide-react"

import { canAccessDashboard, type DashboardUser } from "@/lib/dashboard-menu"

type NavigationItem = {
  label: string
  href: string
  icon: typeof House
  newTab?: boolean
}

const learningItems: NavigationItem[] = [
  { label: "首页", href: "/learn", icon: House },
  { label: "课程", href: "/learn/courses", icon: BookOpen },
  { label: "练习", href: "/learn/practice", icon: ListChecks },
  { label: "考试", href: "/learn/exams", icon: ClipboardCheck },
]

const dashboardItem: NavigationItem = {
  label: "管理后台",
  href: "/dashboard",
  icon: LayoutDashboard,
  newTab: true,
}

export function portalNavigation(profile: DashboardUser | null | undefined) {
  return profile && canAccessDashboard(profile)
    ? [...learningItems, dashboardItem]
    : learningItems
}
