import {
  BookOpen,
  ClipboardCheck,
  FileCheck2,
  History,
  House,
  ListChecks,
} from "lucide-react"

export const portalNavigation = [
  { label: "首页", href: "/learn", icon: House },
  { label: "课程", href: "/learn/courses", icon: BookOpen },
  { label: "练习", href: "/learn/practice", icon: ListChecks },
  { label: "考试", href: "/learn/exams", icon: ClipboardCheck },
] as const

export const recordNavigation = [
  { label: "练习记录", href: "/learn/user/practice-records", icon: History },
  { label: "考试记录", href: "/learn/user/exam-records", icon: FileCheck2 },
] as const
