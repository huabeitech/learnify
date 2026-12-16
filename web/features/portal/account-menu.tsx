"use client"

import Link from "next/link"
import { useRouter } from "next/navigation"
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

export function PortalAccountMenu({
  showName = false,
}: {
  showName?: boolean
}) {
  const { profile, avatar, loading, error, retry, logout, loggingOut } =
    useAccount()
  const returnTo = useCurrentPagePath()
  const router = useRouter()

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
    <DropdownMenu>
      <DropdownMenuTrigger
        className="portal-account-trigger flex items-center gap-2 rounded-md px-1 py-1 text-sm font-medium transition-colors hover:bg-accent hover:text-accent-foreground max-md:min-h-11"
        aria-label={`${name}，账号菜单`}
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
        <ChevronDown aria-hidden="true" className="size-4" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="account-menu-popup w-56">
        <DropdownMenuItem
          className="max-md:min-h-11"
          onClick={() => router.push("/learn/user")}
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
  )
}
