"use client"

import type { ReactNode } from "react"
import type { Practice } from "@/api/practices"
import { PortalTaskAccess, PortalTaskLoading } from "../task-access"

export { PortalTaskError as PracticeError } from "../task-access"

export function PracticeLoading() {
  return <PortalTaskLoading label="练习" />
}

export function PracticeAccess({
  path,
  children,
}: {
  path: string
  children: ReactNode
}) {
  return (
    <PortalTaskAccess path={path} label="练习">
      {children}
    </PortalTaskAccess>
  )
}

export function progressLabel(practice: Practice) {
  return practice.completed ? "已完成" : practice.started ? "进行中" : "未开始"
}
