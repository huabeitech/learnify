import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { PortalHeader, PortalMobileNavigation } from "./header"

export function PortalLayout({
  children,
  variant,
  guestLoginHref,
}: {
  children: ReactNode
  guestLoginHref?: string
  variant?: "learning" | "tasks"
}) {
  return (
    <div className="portal-layout flex min-h-dvh flex-col">
      <a href="#portal-content" className="portal-skip-link">
        跳到主要内容
      </a>
      <PortalHeader guestLoginHref={guestLoginHref} />
      <div
        className={cn(
          "portal-container flex flex-1",
          variant === "tasks" ? "pt-3 pb-12 md:pt-5" : "py-3 md:py-5"
        )}
      >
        <main
          id="portal-content"
          tabIndex={-1}
          className={cn(
            "@container/portal flex min-w-0 flex-1 flex-col",
            variant && "learner-ui text-foreground"
          )}
        >
          {children}
        </main>
      </div>
      <footer
        className={cn(
          "portal-container text-xs text-muted-foreground",
          variant ? "learner-ui hidden md:block" : "py-6"
        )}
      >
        <div
          className={cn(variant && "border-t border-(--learner-border) py-5")}
        >
          © {new Date().getFullYear()} 青禾学院
        </div>
      </footer>
      {!guestLoginHref && <PortalMobileNavigation />}
    </div>
  )
}
