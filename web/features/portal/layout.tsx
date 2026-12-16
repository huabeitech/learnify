import type { ReactNode } from "react"

import { cn } from "@/lib/utils"
import { PortalHeader } from "./header"
import "./portal.css"

export function PortalLayout({
  children,
  variant,
}: {
  children: ReactNode
  variant?: "tasks"
}) {
  const tasks = variant === "tasks"
  return (
    <div className="portal-layout flex min-h-dvh flex-col">
      <a href="#portal-content" className="portal-skip-link">
        跳到主要内容
      </a>
      <PortalHeader />
      <main
        id="portal-content"
        tabIndex={-1}
        className={cn(
          "container mx-auto flex w-full flex-1 flex-col px-3 md:px-4",
          tasks
            ? "learner-ui pt-2 pb-12 text-foreground md:pt-3"
            : "py-2 md:py-4"
        )}
      >
        {children}
      </main>
      <footer
        className={cn(
          "container mx-auto w-full px-3 text-xs text-muted-foreground md:px-4",
          tasks ? "learner-ui hidden md:block" : "py-6"
        )}
      >
        <div className={cn(tasks && "border-t border-(--learner-border) py-5")}>
          © {new Date().getFullYear()} 青禾学院
        </div>
      </footer>
    </div>
  )
}

/** Side slots are optional; narrow screens keep their contents accessible below the main area. */
export function PortalContent({
  children,
  left,
  right,
}: {
  children?: ReactNode
  left?: ReactNode
  right?: ReactNode
}) {
  return (
    <div className="portal-content flex flex-1 flex-col gap-2.5 xl:flex-row">
      {left && (
        <aside className="portal-left order-2 min-w-0 xl:order-none xl:w-55 xl:shrink-0">
          {left}
        </aside>
      )}
      <div className="portal-main min-w-0 flex-1 rounded-md bg-background">
        {children}
      </div>
      {right && (
        <aside className="portal-right order-3 min-w-0 xl:order-none xl:w-80 xl:shrink-0">
          {right}
        </aside>
      )}
    </div>
  )
}
