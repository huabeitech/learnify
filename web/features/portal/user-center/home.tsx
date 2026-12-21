import Link from "next/link"
import { BookOpen, ChevronRight, UserRound } from "lucide-react"
import { recordNavigation } from "./navigation"

const links = [
  { label: "我的课程", href: "/learn/courses?tab=mine", icon: BookOpen },
  ...recordNavigation,
  { label: "个人资料", href: "/learn/user/profile", icon: UserRound },
]

export function PortalUserHome() {
  return (
    <nav aria-label="学习记录与个人资料" className="p-1 sm:p-3">
      <ul className="grid gap-2 sm:grid-cols-2">
        {links.map(({ label, href, icon: Icon }) => (
          <li key={href}>
            <Link
              href={href}
              className="flex min-h-12 items-center gap-3 rounded-md border px-3 text-sm font-medium hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
            >
              <Icon
                className="size-4 shrink-0 text-primary"
                aria-hidden="true"
              />
              {label}
              <ChevronRight
                className="ml-auto size-4 shrink-0 text-muted-foreground"
                aria-hidden="true"
              />
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  )
}
