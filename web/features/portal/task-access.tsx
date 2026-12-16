"use client"

import type { ReactNode } from "react"
import Link from "next/link"
import { useAccount } from "@/components/account-provider"
import { EmptyState } from "@/components/empty-state"
import { Button } from "@/components/ui/button"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Skeleton } from "@/components/ui/skeleton"
import { loginHref } from "@/lib/login-redirect"

export function PortalTaskError({
  error,
  retry,
}: {
  error: string
  retry: () => void
}) {
  return (
    <Alert variant="destructive">
      <AlertDescription className="flex flex-wrap items-center justify-between gap-3">
        {error}
        <Button variant="outline" onClick={retry}>
          重试
        </Button>
      </AlertDescription>
    </Alert>
  )
}

export function PortalTaskLoading({ label }: { label: string }) {
  return (
    <div
      className="flex flex-col gap-4 p-6"
      role="status"
      aria-label={`正在加载${label}`}
    >
      <Skeleton className="h-7 w-40" />
      <Skeleton className="h-28 w-full" />
      <Skeleton className="h-28 w-full" />
    </div>
  )
}

export function PortalTaskAccess({
  path,
  children,
  label,
}: {
  path: string
  label: string
  children: ReactNode
}) {
  const account = useAccount()
  if (account.loading) return <PortalTaskLoading label={label} />
  if (account.error)
    return <PortalTaskError error={account.error} retry={account.retry} />
  if (!account.authenticated || !account.profile)
    return (
      <EmptyState
        text={`登录后查看我的${label}`}
        action={
          <Button nativeButton={false} render={<Link href={loginHref(path)} />}>
            登录
          </Button>
        }
      />
    )
  return (
    <div key={account.profile.id ?? account.profile.username}>{children}</div>
  )
}
