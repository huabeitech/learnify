import { FileCheck2, History, BookOpenCheck, Star } from "lucide-react"

export const recordNavigation = [
  { label: "我的证书", href: "/learn/user/certificates", icon: FileCheck2 },
  { label: "练习记录", href: "/learn/user/practice-records", icon: History },
  { label: "考试记录", href: "/learn/user/exam-records", icon: FileCheck2 },
  { label: "错题本", href: "/learn/user/mistakes", icon: BookOpenCheck },
  { label: "试题收藏", href: "/learn/user/favorites", icon: Star },
] as const
