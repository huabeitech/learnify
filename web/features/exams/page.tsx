"use client"

import { Permission } from "@/src/generated/permissions"

import { useDashboardAccount } from "@/components/dashboard-account"
import { DashboardAccessNotice } from "@/components/dashboard-access-notice"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Practices } from "@/features/practices/page"
import {
  canOpenDashboardPage,
  examItems,
  examManagement,
  questionStudio,
} from "@/lib/dashboard-menu"
import { KnowledgePoints } from "./knowledge-points"
import { PaperImport } from "./paper-import"
import { Papers } from "./papers"
import { QuestionStudio } from "./studio/Studio"
import { Questions } from "./questions"
import { ManagedExamRecords } from "./management/records"
import { ExamManagement } from "./management/page"

export function ExamPage({ path, editId }: { path: string; editId?: number }) {
  const { profile, error, retry } = useDashboardAccount()
  const page = examItems.find(({ href }) => href === path)
  if (!page) return null
  return error ? (
    <ReadError error={error} retry={retry} />
  ) : !profile ? (
    <p role="status" className="text-muted-foreground">
      正在加载…
    </p>
  ) : !canOpenDashboardPage(profile, page) ? (
    <DashboardAccessNotice page={page} />
  ) : path === examManagement.href ? (
    <ExamManagement
      canManage={
        profile.isOrgAdmin ||
        Boolean(profile.permissions?.includes(Permission.ExamManage))
      }
      canReadResults={
        profile.isOrgAdmin ||
        Boolean(profile.permissions?.includes(Permission.ExamResults))
      }
    />
  ) : path.endsWith("/records") ? (
    <ManagedExamRecords
      canResults={
        profile.isOrgAdmin ||
        Boolean(profile.permissions?.includes(Permission.ExamResults))
      }
      canDecide={
        profile.isOrgAdmin ||
        Boolean(profile.permissions?.includes(Permission.ExamIntegrity))
      }
      canGrade={
        profile.isOrgAdmin ||
        Boolean(profile.permissions?.includes(Permission.ExamGrade))
      }
    />
  ) : path.endsWith("/questions") ? (
    <Questions />
  ) : path === questionStudio.href ? (
    <QuestionStudio />
  ) : path.endsWith("/knowledge-points") ? (
    <KnowledgePoints key={profile.id} />
  ) : path.endsWith("/paper-imports") ? (
    <PaperImport />
  ) : path.endsWith("/papers") ? (
    <Papers key={editId ?? "list"} editId={editId} />
  ) : (
    <Practices />
  )
}
