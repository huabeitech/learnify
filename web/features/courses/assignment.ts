import { format } from "date-fns"

export const assignmentsURL = "/training/course-assignments"
export type Assignment = {
  id: number
  title: string
  courseId: number
  courseTitle: string
  description: string
  deadlineAt: string | null
  createdAt: string
  revokedAt?: string
  total: number
  started: number
  examReady: number
  completed: number
}

export function dueLabel(deadline?: string | null, completedAt?: string) {
  if (!deadline) return "长期有效"
  const date = format(new Date(deadline), "yyyy-MM-dd HH:mm")
  if (completedAt)
    return Date.parse(completedAt) > Date.parse(deadline)
      ? "逾期完成"
      : "按时完成"
  return date + " 截止"
}
export function overdue(deadline?: string | null) {
  return !!deadline && Date.parse(deadline) < Date.now()
}
