import { FileCheck2, History } from "lucide-react"

export const recordNavigation = [
  { label: "练习记录", href: "/learn/user/practice-records", icon: History },
  { label: "考试记录", href: "/learn/user/exam-records", icon: FileCheck2 },
] as const
