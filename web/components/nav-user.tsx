"use client"

import { AccountThemeMenu } from "@/components/account-theme-menu"
import { toast } from "@/components/ui/toast"
import { useRouter } from "next/navigation"
import Link from "next/link"

import { errorMessage } from "@/api/client"
import { useDashboardAccount } from "@/components/dashboard-account"
import { Button } from "@/components/ui/button"
import { useWorkspacePreferences } from "@/components/dashboard/workspace-preferences"
import { Switch } from "@/components/ui/switch"
import { Skeleton } from "@/components/ui/skeleton"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  PanelsTopLeftIcon,
  ChevronDown,
  HouseIcon,
  UserRoundIcon,
  LogOutIcon,
} from "lucide-react"

export function NavUser() {
  const {
    profile,
    avatar,
    error,
    retry,
    logout: endSession,
    loggingOut,
  } = useDashboardAccount()

  if (error) {
    return (
      <div className="flex min-w-0 flex-col gap-1">
        <p role="alert" className="truncate text-xs">
          {error}
        </p>
        <Button variant="outline" size="sm" onClick={retry}>
          重试
        </Button>
      </div>
    )
  }

  if (!profile) {
    return <Skeleton className="h-8 w-20" aria-label="正在加载用户信息" />
  }

  const name = profile.displayName.trim() || profile.username || "用户"
  return (
    <AccountMenu
      name={name}
      email={profile.email}
      avatar={avatar}
      profileHref="/dashboard/profile"
      endSession={endSession}
      loggingOut={loggingOut}
      learnerLink
    />
  )
}
export function AccountMenu({
  name,
  email,
  avatar,
  profileHref,
  endSession,
  loggingOut,
  learnerLink,
}: {
  name: string
  email?: string | null
  avatar?: string
  profileHref: string
  endSession: () => Promise<void>
  loggingOut: boolean
  learnerLink?: boolean
}) {
  const router = useRouter()
  const { tabsEnabled, setTabsEnabled } = useWorkspacePreferences()
  async function logout() {
    try {
      await endSession()
    } catch (error) {
      toast.add({
        type: "error",
        title: errorMessage(error, "退出登录失败，请重试"),
      })
    }
  }

  const initials = Array.from(name)
    .slice(0, /[\p{Script=Han}]/u.test(name) ? 1 : 2)
    .join("")
    .toUpperCase()

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost"
            className="h-11 max-w-44 px-2 aria-expanded:bg-muted"
            aria-label={`${name}，账号菜单`}
          />
        }
      >
        <Avatar>
          <AvatarImage src={avatar} alt={name} />
          <AvatarFallback>{initials}</AvatarFallback>
        </Avatar>
        <span className="hidden min-w-0 truncate font-medium sm:block">
          {name}
        </span>
        <ChevronDown aria-hidden="true" className="size-4" />
      </DropdownMenuTrigger>
      <DropdownMenuContent
        className="account-menu-popup w-56"
        side="bottom"
        align="end"
        sideOffset={4}
      >
        <DropdownMenuGroup>
          <DropdownMenuLabel className="p-0 font-normal">
            <div className="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
              <Avatar>
                <AvatarImage src={avatar} alt={name} />
                <AvatarFallback>{initials}</AvatarFallback>
              </Avatar>
              <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-medium">{name}</span>
                {email && <span className="truncate text-xs">{email}</span>}
              </div>
            </div>
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem
            onClick={() => {
              router.push(profileHref)
            }}
          >
            <UserRoundIcon />
            个人资料
          </DropdownMenuItem>
          <AccountThemeMenu />
          <DropdownMenuItem
            role="menuitemcheckbox"
            aria-checked={tabsEnabled}
            closeOnClick={false}
            onClick={() => setTabsEnabled(!tabsEnabled)}
          >
            <PanelsTopLeftIcon aria-hidden="true" />
            多页签模式
            <Switch
              checked={tabsEnabled}
              aria-hidden="true"
              tabIndex={-1}
              className="pointer-events-none ml-auto"
            />
          </DropdownMenuItem>
          {learnerLink && (
            <DropdownMenuItem
              render={
                <Link href="/learn" target="_blank" rel="noopener noreferrer" />
              }
            >
              <HouseIcon aria-hidden="true" />
              学员端
            </DropdownMenuItem>
          )}
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          closeOnClick={false}
          disabled={loggingOut}
          onClick={logout}
        >
          <LogOutIcon />
          {loggingOut ? "正在退出…" : "退出登录"}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
