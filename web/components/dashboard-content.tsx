import type { ReactNode } from "react"
import { cn } from "@/lib/utils"

export function DashboardContent({
  children,
  surface = false,
  flush = false,
  className,
}: {
  children: ReactNode
  surface?: boolean
  flush?: boolean
  className?: string
}) {
  return (
    <div
      data-slot="dashboard-content"
      className={cn(
        "min-h-full w-full min-w-0 shrink-0",
        surface && "rounded-md bg-card text-card-foreground shadow-xs",
        !flush && "p-3 md:p-4",
        className
      )}
    >
      {children}
    </div>
  )
}
