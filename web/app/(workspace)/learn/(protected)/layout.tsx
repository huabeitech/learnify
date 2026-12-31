"use client"

import "@/features/portal/portal.css"
import "@/features/portal/controls.css"
import { useEffect, type ReactNode } from "react"
import { usePathname, useRouter } from "next/navigation"

import { useAccount } from "@/components/account-provider"
import {
  PortalTaskError,
  PortalTaskLoading,
} from "@/features/portal/task-access"
import { currentPagePath, loginHref } from "@/lib/login-redirect"

export default function LearnerLayout({ children }: { children: ReactNode }) {
  const { authenticated, loading, profile, error, retry } = useAccount()
  const pathname = usePathname()
  const router = useRouter()

  useEffect(() => {
    if (!loading && !authenticated) {
      router.replace(loginHref(currentPagePath()))
    }
  }, [authenticated, loading, pathname, router])

  if (error) {
    return (
      <div className="portal-container py-4">
        <PortalTaskError error={error} retry={retry} />
      </div>
    )
  }
  if (loading || !profile) return <PortalTaskLoading label="学员端" />

  return <div className="learner-portal contents">{children}</div>
}
