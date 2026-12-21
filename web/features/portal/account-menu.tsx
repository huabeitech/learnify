"use client"

import Link from "next/link"
import { useId, useState } from "react"
import { useTimeout } from "@base-ui/utils/useTimeout"
import { ChevronDown, LayoutDashboard, LogOut, UserRound } from "lucide-react"
import { canAccessDashboard } from "@/lib/dashboard-menu"
import { AccountThemeMenu } from "@/components/account-theme-menu"
import { errorMessage } from "@/api/client"
import { useAccount } from "@/components/account-provider"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu"
import { useCurrentPagePath } from "@/hooks/use-current-page-path"
import { loginHref } from "@/lib/login-redirect"
import { cn } from "@/lib/utils"

const userCenterHref = "/learn/user"

export function PortalAccountMenu({
  showName = false,
}: {
  showName?: boolean
}) {
  const { profile, avatar, loading, error, retry, logout, loggingOut } =
    useAccount()
  const returnTo = useCurrentPagePath()
  const triggerId = useId()
  const [menuMode, setMenuMode] = useState<"hover" | "press" | null>(null)
  const closeDelay = useTimeout()

  if (loading)
    return <Skeleton className="h-9 w-20" aria-label="正在加载用户信息" />
  if (error)
    return (
      <Button
        variant="ghost"
        className="h-11"
        onClick={retry}
        aria-label={`${error}，重试`}
      >
        加载失败，重试
      </Button>
    )
  if (!profile)
    return (
      <Button
        variant="outline"
        nativeButton={false}
        className="portal-login h-8 rounded-md px-2.5 shadow-xs max-md:h-11"
        render={<Link href={loginHref(returnTo)} />}
      >
        登录
      </Button>
    )

  const name = profile.displayName.trim() || profile.username || "用户"
  return (
    <div
      className="flex items-center"
      onPointerEnter={(event) => {
        if (event.pointerType !== "mouse") return
        closeDelay.clear()
        if (event.currentTarget.contains(event.target as Node)) {
          setMenuMode((mode) => mode ?? "hover")
        }
      }}
      onPointerLeave={(event) => {
        if (event.pointerType !== "mouse" || menuMode !== "hover") return
        // Allow the pointer to cross the gap to the portaled menu.
        closeDelay.start(150, () =>
          setMenuMode((mode) => (mode === "hover" ? null : mode))
        )
      }}
    >
      <Link
        href={userCenterHref}
        onNavigate={() => setMenuMode(null)}
        aria-label={`${name}，个人中心`}
        className="flex min-h-9 items-center gap-2 rounded-md px-1 text-sm font-medium transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-2 focus-visible:outline-ring max-md:min-h-11 max-md:min-w-11 max-sm:justify-center"
      >
        <Avatar className="size-[30px]">
          <AvatarImage src={avatar} alt="" />
          <AvatarFallback>
            {Array.from(name).slice(0, 2).join("")}
          </AvatarFallback>
        </Avatar>
        <span
          className={cn("max-w-20 truncate", !showName && "hidden sm:block")}
        >
          {name}
        </span>
      </Link>
      <DropdownMenu
        modal={false}
        open={menuMode !== null}
        triggerId={triggerId}
        onOpenChange={(open) => {
          closeDelay.clear()
          setMenuMode(open ? "press" : null)
        }}
      >
        <DropdownMenuTrigger
          id={triggerId}
          className="portal-account-trigger grid size-8 place-items-center rounded-md transition-colors hover:bg-accent hover:text-accent-foreground max-md:size-11"
          aria-label={`${name}，账号菜单`}
        >
          <ChevronDown aria-hidden="true" className="size-4" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="account-menu-popup w-56">
          <DropdownMenuItem
            className="max-md:min-h-11"
            render={<Link href={userCenterHref} />}
          >
            <UserRound aria-hidden="true" />
            个人中心
          </DropdownMenuItem>
          <AccountThemeMenu />
          {canAccessDashboard(profile) && (
            <DropdownMenuItem
              className="max-md:min-h-11"
              render={
                <Link
                  href="/dashboard"
                  target="_blank"
                  rel="noopener noreferrer"
                />
              }
            >
              <LayoutDashboard aria-hidden="true" />
              管理后台
            </DropdownMenuItem>
          )}
          <DropdownMenuSeparator />
          <DropdownMenuItem
            className="max-md:min-h-11"
            closeOnClick={false}
            disabled={loggingOut}
            onClick={async () => {
              try {
                await logout()
              } catch (error) {
                toast.add({
                  type: "error",
                  title: errorMessage(error, "退出登录失败，请重试"),
                })
              }
            }}
          >
            <LogOut aria-hidden="true" />
            {loggingOut ? "正在退出…" : "退出登录"}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}
