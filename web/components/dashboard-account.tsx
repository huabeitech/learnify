"use client"

import { useEffect, useRef, type ReactNode } from "react"
import { usePathname, useRouter } from "next/navigation"
import { useAccount } from "@/components/account-provider"
import { currentPagePath, loginHref } from "@/lib/login-redirect"
import {
  canAccessDashboard,
  canAccessDashboardPath,
} from "@/lib/dashboard-menu"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"

/** Gate both the workspace and direct page URLs before mounting business pages. */
export function DashboardAccountProvider({
  children,
}: {
  children: ReactNode
}) {
  const router = useRouter()
  const pathname = usePathname()
  const { authenticated, loading, profile, error, retry } = useAccount()
  const notifiedPath = useRef<string | null>(null)
  const allowed = Boolean(profile && canAccessDashboardPath(profile, pathname))
  useEffect(() => {
    if (loading) return
    if (!authenticated) {
      router.replace(loginHref(currentPagePath()))
      return
    }
    if (!profile) return
    if (allowed) {
      notifiedPath.current = null
      return
    }
    const hasAccess = canAccessDashboard(profile)
    if (notifiedPath.current !== pathname) {
      notifiedPath.current = pathname
      toast.add({
        type: "error",
        title: hasAccess ? "暂无该页面的访问权限" : "暂无管理后台访问权限",
      })
    }
    router.replace(hasAccess ? "/dashboard" : "/learn")
  }, [authenticated, loading, profile, allowed, pathname, router])
  if (authenticated && error) {
    return (
      <div className="flex min-h-dvh flex-col items-center justify-center gap-3">
        <p role="alert">{error}</p>
        <Button variant="outline" onClick={retry}>
          重试
        </Button>
      </div>
    )
  }
  if (loading || !allowed) return null
  return children
}

export const useDashboardAccount = useAccount
