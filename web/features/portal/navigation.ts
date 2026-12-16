export const portalNavigation = [
  { label: "首页", href: "/learn" },
  { label: "课程", href: "/learn/courses" },
  { label: "练习", href: "/learn/practice" },
  { label: "考试", href: "/learn/exams" },
] as const

export function isPortalNavigationActive(pathname: string, href: string) {
  return href === "/learn"
    ? pathname === "/learn"
    : pathname === href || pathname.startsWith(`${href}/`)
}
