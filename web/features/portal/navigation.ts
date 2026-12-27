import {
  BookOpen,
  ClipboardList,
  House,
  PencilLine,
  UserRound,
} from "lucide-react"
export const portalNavigation = [
  { label: "首页", href: "/learn", icon: House },
  { label: "课程", href: "/learn/courses", icon: BookOpen },
  { label: "练习", href: "/learn/practice", icon: PencilLine },
  { label: "考试", href: "/learn/exams", icon: ClipboardList },
]

export const mobileNavigation = [
  ...portalNavigation,
  { label: "我的", href: "/learn/user", icon: UserRound },
]

export function isCurrentPage(pathname: string, href: string) {
  return (
    pathname === href || (href !== "/learn" && pathname.startsWith(href + "/"))
  )
}
