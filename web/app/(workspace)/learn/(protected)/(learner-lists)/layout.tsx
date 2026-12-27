import type { ReactNode } from "react"
import { LearnerAccountPanel } from "@/features/portal/learner-account-panel"
import { PortalLayout } from "@/features/portal/layout"

export default function Layout({ children }: { children: ReactNode }) {
  return (
    <PortalLayout variant="learning">
      <div className="grid min-w-0 grid-cols-1 items-start gap-3 md:gap-4 @min-[48rem]/portal:grid-cols-[minmax(0,1fr)_clamp(15rem,27%,20rem)]">
        <LearnerAccountPanel />
        <div className="@container/list min-w-0 @min-[48rem]/portal:col-start-1 @min-[48rem]/portal:row-start-1">
          {children}
        </div>
      </div>
    </PortalLayout>
  )
}
