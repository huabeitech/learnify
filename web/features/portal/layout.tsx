import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { PortalHeader, PortalNavigation } from "./header"
import "./portal.css"

export function PortalLayout({
  children,
  variant,
}: {
  children: ReactNode
  variant?: "learning" | "tasks"
}) {
  const sidebar = variant === "learning"
  return (
    <div className="portal-layout flex min-h-dvh flex-col">
      <a href="#portal-content" className="portal-skip-link">
        跳到主要内容
      </a>
      <PortalHeader showDesktopMenu={variant === "tasks"} />
      <div
        className={cn(
          "container mx-auto flex w-full flex-1 gap-2.5 px-3 md:px-4",
          sidebar
            ? "py-3 xl:py-6"
            : variant === "tasks"
              ? "pt-2 pb-12 md:pt-3"
              : "py-2 md:py-4"
        )}
      >
        {sidebar && (
          <aside className="sticky top-20 hidden max-h-[calc(100dvh-6rem)] w-55 shrink-0 self-start overflow-y-auto xl:block">
            <PortalNavigation />
          </aside>
        )}
        <main
          id="portal-content"
          tabIndex={-1}
          className={cn(
            "flex min-w-0 flex-1 flex-col",
            variant && "learner-ui text-foreground"
          )}
        >
          {children}
        </main>
      </div>
      <footer
        className={cn(
          "container mx-auto w-full px-3 text-xs text-muted-foreground md:px-4",
          variant ? "learner-ui hidden md:block" : "py-6"
        )}
      >
        <div
          className={cn(variant && "border-t border-(--learner-border) py-5")}
        >
          © {new Date().getFullYear()} 青禾学院
        </div>
      </footer>
    </div>
  )
}
