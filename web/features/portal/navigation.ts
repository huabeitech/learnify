import {
  BookOpen,
  ClipboardList,
  House,
  PencilLine,
  UserRound,
} from "lucide-react"
import { canAccessDashboard, type DashboardUser } from "@/lib/dashboard-menu"

type NavigationItem = {
  label: string
  href: string
  newTab?: boolean
}

const learningItems = [
  { label: "首页", href: "/learn", icon: House },
  { label: "课程", href: "/learn/courses", icon: BookOpen },
  { label: "练习", href: "/learn/practice", icon: PencilLine },
  { label: "考试", href: "/learn/exams", icon: ClipboardList },
]

export const mobileNavigation = [
  ...learningItems,
  { label: "我的", href: "/learn/user", icon: UserRound },
]

export function isCurrentPage(pathname: string, href: string) {
  return (
    pathname === href || (href !== "/learn" && pathname.startsWith(href + "/"))
  )
}

const dashboardItem: NavigationItem = {
  label: "管理后台",
  href: "/dashboard",
  newTab: true,
}

export function portalNavigation(
  profile: DashboardUser | null | undefined
): NavigationItem[] {
  return profile && canAccessDashboard(profile)
    ? [...learningItems, dashboardItem]
    : learningItems
}
