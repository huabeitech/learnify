"use client"

import Link from "next/link"
import { useId, useState } from "react"
import { useTimeout } from "@base-ui/utils/useTimeout"
import { ChevronDown, LayoutDashboard, LogOut, UserRound } from "lucide-react"
import { canAccessDashboard } from "@/lib/dashboard-menu"
import { AccountThemeMenu } from "@/components/account-theme-menu"
import { errorMessage } from "@/api/client"
import { useAccount } from "@/components/account-provider"
import {
  Avatar,
  AvatarFallback,
  AvatarImage,
  avatarInitial,
} from "@/components/ui/avatar"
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
import { useIsMobile } from "@/hooks/use-mobile"
import { loginHref } from "@/lib/login-redirect"

const userCenterHref = "/learn/user"

export function PortalLogin({ href }: { href: string }) {
  return (
    <Button
      nativeButton={false}
      className="px-4 max-md:h-11"
      render={<Link href={href} />}
    >
      登录
    </Button>
  )
}

export function PortalAccountMenu() {
  const { profile, avatar, loading, error, retry, logout, loggingOut } =
    useAccount()
  const returnTo = useCurrentPagePath()
  const isMobile = useIsMobile()
  const triggerId = useId()
  const [menuMode, setMenuMode] = useState<"hover" | "press" | null>(null)
  const closeDelay = useTimeout()

  if (isMobile && menuMode !== null) setMenuMode(null)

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
  if (!profile) return <PortalLogin href={loginHref(returnTo)} />

  const name = profile.displayName.trim() || profile.username || "用户"
  return (
    <div
      data-open={menuMode !== null ? "" : undefined}
      className="flex items-center rounded-[10px] transition-colors hover:bg-accent hover:text-accent-foreground data-open:bg-accent data-open:text-accent-foreground"
      onPointerEnter={(event) => {
        if (isMobile || event.pointerType !== "mouse") return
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
        className="flex min-h-9 items-center gap-2 rounded-md pl-2 text-sm font-medium focus-visible:outline-2 focus-visible:outline-ring max-md:min-h-11 max-md:min-w-11 max-md:justify-center max-md:pl-0"
      >
        <Avatar className="size-[30px]">
          <AvatarImage src={avatar} alt="" />
          <AvatarFallback>{avatarInitial(name)}</AvatarFallback>
        </Avatar>
        <span className="hidden max-w-20 truncate md:block">{name}</span>
      </Link>
      <DropdownMenu
        modal={false}
        open={!isMobile && menuMode !== null}
        triggerId={triggerId}
        onOpenChange={(open) => {
          closeDelay.clear()
          setMenuMode(open ? "press" : null)
        }}
      >
        <DropdownMenuTrigger
          id={triggerId}
          className="portal-account-trigger hidden h-9 w-8 place-items-center rounded-md md:grid"
          aria-label={`${name}，账号菜单`}
        >
          <ChevronDown aria-hidden="true" className="size-4" />
        </DropdownMenuTrigger>
        <DropdownMenuContent
          align="end"
          className="account-menu-popup w-56 max-md:hidden"
        >
          <DropdownMenuItem render={<Link href={userCenterHref} />}>
            <UserRound aria-hidden="true" />
            个人中心
          </DropdownMenuItem>
          <AccountThemeMenu />
          {canAccessDashboard(profile) && (
            <DropdownMenuItem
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
