import { Permission } from "../src/generated/permissions.ts"

const dashboardPath = "/dashboard"

export const courses = {
  title: "课程列表",
  href: `${dashboardPath}/courses`,
  permissions: [Permission.CourseManage],
}

export const courseRecords = {
  title: "学习记录",
  href: `${dashboardPath}/courses/records`,
  permissions: courses.permissions,
}

export const courseAssignments = {
  title: "课程指派",
  href: `${dashboardPath}/courses/assignments`,
  permissions: courses.permissions,
}
export const courseStudio = {
  title: "AI 课件制作",
  sidebarTitle: "AI 课件",
  href: dashboardPath + "/courses/studio",
  permissions: courses.permissions,
}
export const courseItems = [
  courses,
  courseStudio,
  courseAssignments,
  courseRecords,
]

export const examManagement = {
  title: "考试管理",
  sidebarTitle: "考试管理",
  href: `${dashboardPath}/exams/list`,
  permissions: [Permission.ExamManage, Permission.ExamResults],
}

export const questionStudio = {
  title: "AI 出题",
  href: `${dashboardPath}/exams/studio`,
  permissions: [Permission.TrainingContent],
}

export const examItems = [
  examManagement,
  {
    title: "考试记录",
    href: `${dashboardPath}/exams/records`,
    permissions: [Permission.ExamResults, Permission.ExamGrade],
  },
  {
    title: "题库管理",
    href: `${dashboardPath}/exams/questions`,
    permissions: [Permission.TrainingContent],
  },
  questionStudio,
  {
    title: "知识点",
    href: `${dashboardPath}/exams/knowledge-points`,
    permissions: [Permission.TrainingContent],
  },
  {
    title: "试卷管理",
    href: `${dashboardPath}/exams/papers`,
    permissions: [Permission.TrainingContent],
  },
  {
    title: "试卷导入",
    href: `${dashboardPath}/exams/paper-imports`,
    permissions: [Permission.TrainingContent],
  },
  {
    title: "练习管理",
    href: `${dashboardPath}/practices`,
    permissions: [Permission.PracticeManage],
  },
]

export const personnelItems = [
  {
    title: "组织架构",
    href: `${dashboardPath}/settings/departments`,
    permissions: [Permission.DepartmentManage, Permission.UserView],
  },
  {
    title: "权限管理",
    href: `${dashboardPath}/settings/permissions`,
    permissions: [Permission.RoleView],
  },
]

export const dashboardHome = { title: "首页", href: dashboardPath }
export const certificateItems = [
  {
    title: "证书列表",
    href: "/dashboard/certificates",
    permissions: [Permission.CertificateManage],
  },
  {
    title: "发放规则",
    href: "/dashboard/certificate-rules",
    permissions: [Permission.CertificateManage],
  },
  {
    title: "发放记录",
    href: "/dashboard/certificate-issues",
    permissions: [Permission.CertificateManage],
  },
]
export const dashboardPages = [
  ...certificateItems,
  ...courseItems,
  ...examItems,
  ...personnelItems,
]

export type DashboardPage = (typeof dashboardPages)[number]
export type DashboardUser = { isOrgAdmin?: boolean; permissions?: string[] }

export function canOpenDashboardPage(user: DashboardUser, page: DashboardPage) {
  return Boolean(
    user.isOrgAdmin ||
    page.permissions.some((permission) =>
      user.permissions?.includes(permission)
    )
  )
}

export function canAccessDashboard(user: DashboardUser) {
  return Boolean(
    user.isOrgAdmin ||
    dashboardPages.some((page) => canOpenDashboardPage(user, page))
  )
}

export function canAccessDashboardPath(user: DashboardUser, pathname: string) {
  if (!canAccessDashboard(user)) return false
  if (pathname === dashboardPath || pathname === "/dashboard/profile")
    return true
  const page = dashboardPages.find(
    ({ href }) => pathname === href || pathname.startsWith(href + "/")
  )
  return Boolean(page && canOpenDashboardPage(user, page))
}
