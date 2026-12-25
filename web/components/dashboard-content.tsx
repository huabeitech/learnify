import type { ReactNode } from "react"
import { cn } from "@/lib/utils"

const layouts = {
  plain: "",
  panel: "workspace-surface p-3 md:p-4",
  split: "workspace-surface h-full min-h-0 overflow-hidden",
  flush: "workspace-flush h-full min-h-0 overflow-hidden bg-background",
  table: "h-full min-h-[25rem]",
}

export function DashboardContent({
  children,
  layout = "plain",
  className,
}: {
  children: ReactNode
  layout?: keyof typeof layouts
  className?: string
}) {
  return (
    <div
      data-slot="dashboard-content"
      className={cn(
        "min-h-full w-full min-w-0 shrink-0",
        layouts[layout],
        className
      )}
    >
      {children}
    </div>
  )
}

export function DashboardFields({ rows }: { rows: [string, ReactNode][] }) {
  return (
    <dl className="workspace-fields">
      {rows.map(([key, value]) => (
        <div key={key}>
          <dt>{key}</dt>
          <dd className="wrap-anywhere whitespace-pre-wrap">{value}</dd>
        </div>
      ))}
    </dl>
  )
}
