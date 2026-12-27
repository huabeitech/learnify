import { Award, BookOpenCheck, Clock3, ListChecks } from "lucide-react"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { useLearningRefresh } from "./use-learning-refresh"
import type { StudyDay } from "./user-center/study-trend"

type Overview = {
  completedCourses: number
  studySeconds: number
  answered: number
  validCertificates: number
  days: StudyDay[]
}

export function useLearningOverview() {
  const { data, error, reload } = useResource<Overview>("/learning-overview")
  useLearningRefresh(reload, "/practice-records", "/courses")
  return { data, error, reload }
}

export function learningStats(data: Overview) {
  const seconds = data.studySeconds
  return [
    {
      label: "已完成课程",
      icon: BookOpenCheck,
      value: data.completedCourses,
      unit: "门",
      href: "/learn/courses?tab=mine&state=done",
    },
    {
      label: "累计学习时长",
      icon: Clock3,
      value:
        seconds >= 3600
          ? Number((seconds / 3600).toFixed(1))
          : seconds >= 60
            ? Math.floor(seconds / 60)
            : seconds,
      unit:
        seconds >= 3600 ? "小时" : seconds >= 60 || !seconds ? "分钟" : "秒",
      href: "#study-trend",
    },
    {
      label: "累计练习答题",
      title:
        "每轮中同一道题只计一次。启用累计统计前，重练时已清除的答案不计入总数。",
      icon: ListChecks,
      value: data.answered,
      unit: "题",
      href: "/learn/user/practice-records",
    },
    {
      label: "有效证书",
      icon: Award,
      value: data.validCertificates,
      unit: "张",
      href: "/learn/user/certificates",
    },
  ]
}
