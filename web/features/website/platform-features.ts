import {
  BookOpen,
  ClipboardCheck,
  LayoutDashboard,
  ListChecks,
} from "lucide-react"

export const platformFeatures = [
  {
    title: "课程学习",
    description: "按章节学习图文和 PDF 课件。",
    href: "/learn/courses",
    icon: BookOpen,
  },
  {
    title: "专项练习",
    description: "逐题作答，查看答案与解析。",
    href: "/learn/practice",
    icon: ListChecks,
  },
  {
    title: "在线考试",
    description: "参加指定考试，查看考试记录。",
    href: "/learn/exams",
    icon: ClipboardCheck,
  },
  {
    title: "培训管理",
    description: "发布课程、组卷并管理学员。",
    href: "/dashboard",
    icon: LayoutDashboard,
  },
]
