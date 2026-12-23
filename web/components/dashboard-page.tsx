import type { ReactNode } from "react"

import { cn } from "@/lib/utils"
import { TableCell, TableRow } from "@/components/ui/table"

export function DashboardPage({
  className,
  children,
}: {
  className?: string
  children: ReactNode
}) {
  return (
    <div
      data-slot="dashboard-page"
      className={cn(
        "dashboard-list flex min-w-0 flex-col rounded-[5px] border bg-card text-card-foreground",
        className
      )}
    >
      {children}
    </div>
  )
}

export function DashboardToolbar({
  className,
  actions,
  children,
}: {
  className?: string
  actions?: ReactNode
  children: ReactNode
}) {
  return (
    <div
      data-slot="dashboard-toolbar"
      className={cn(
        "flex min-w-0 flex-wrap items-center justify-between gap-2 border-b p-3 md:gap-3 md:p-4",
        className
      )}
    >
      <div className="flex max-w-full min-w-0 flex-auto flex-wrap items-center gap-2 empty:hidden has-[>form]:basis-96 [&>form]:max-w-full">
        {children}
      </div>
      {actions ? (
        <div className="ml-auto flex max-w-full flex-wrap items-center gap-2 empty:hidden">
          {actions}
        </div>
      ) : null}
    </div>
  )
}

export function DashboardTableShell({
  className,
  pagination,
  children,
}: {
  className?: string
  pagination?: ReactNode
  children: ReactNode
}) {
  return (
    <div className={cn("min-w-0", className)}>
      <div className="min-w-0 overflow-hidden first:rounded-t-[5px] last:rounded-b-[5px]">
        {children}
      </div>
      {pagination && (
        <DashboardTableSummary>{pagination}</DashboardTableSummary>
      )}
    </div>
  )
}

export function DashboardTableStateRow({
  colSpan,
  loading,
  loadingText = "正在加载…",
  emptyText = "暂无数据",
}: {
  colSpan: number
  loading?: boolean
  loadingText?: string
  emptyText?: string
}) {
  return (
    <TableRow>
      <TableCell
        colSpan={colSpan}
        className="py-12 text-center text-muted-foreground"
      >
        {loading ? loadingText : emptyText}
      </TableCell>
    </TableRow>
  )
}

export function DashboardTableSummary({ children }: { children: ReactNode }) {
  return (
    <div
      data-slot="dashboard-pagination"
      className="shrink-0 border-t px-3 py-2.5 tabular-nums md:px-4"
    >
      {children}
    </div>
  )
}
