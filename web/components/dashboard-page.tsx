import { Children, cloneElement, isValidElement, type ReactNode } from "react"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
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
        "dashboard-list workspace-surface flex flex-col",
        className
      )}
    >
      {children}
    </div>
  )
}

// 表单末尾的查询和重置、刷新等操作应一起换行。
function groupFilterActions(child: ReactNode) {
  if (!isValidElement<{ children?: ReactNode }>(child) || child.type !== "form")
    return child

  const fields = Children.toArray(child.props.children)
  const start = fields.findIndex(
    (field) =>
      isValidElement<{ type?: string }>(field) && field.props.type === "submit"
  )
  if (start < 0 || start === fields.length - 1) return child

  const actions = fields.slice(start)
  if (
    !actions.every((action) => isValidElement(action) && action.type === Button)
  )
    return child

  return cloneElement(
    child,
    {},
    fields.slice(0, start),
    <div className="flex max-w-full flex-wrap items-center gap-2">
      {actions}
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
        "flex min-w-0 flex-wrap items-start justify-between gap-2 border-b p-3 md:gap-3 md:p-4",
        className
      )}
    >
      <div className="flex max-w-full min-w-0 flex-auto flex-wrap items-center gap-2 empty:hidden has-[>form]:basis-96 [&>form]:max-w-full">
        {Children.map(children, groupFilterActions)}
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
      <div className="min-w-0 overflow-hidden first:rounded-t-md last:rounded-b-md">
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
