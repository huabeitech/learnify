"use client"

import {
  Building2,
  ChevronDown,
  ChevronRight,
  LayoutDashboard,
  UserRound,
} from "lucide-react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { useId, useState } from "react"
import { useAccount } from "@/components/account-provider"
import {
  Avatar,
  AvatarFallback,
  AvatarImage,
  avatarInitial,
} from "@/components/ui/avatar"
import { Skeleton } from "@/components/ui/skeleton"
import { canAccessDashboard } from "@/lib/dashboard-menu"
import type { CurrentUser } from "@/lib/profile"
import { PortalTaskError } from "./task-access"
import { learningStats, useLearningOverview } from "./use-learning-overview"

const accountLinkClassName =
  "group flex min-h-12 items-center gap-2.5 px-3.5 text-sm font-medium hover:text-(--learner-accent) focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset @min-[48rem]/portal:px-5"

function LearningStats() {
  const { data, error, reload } = useLearningOverview()
  if (error) return <PortalTaskError error={error} retry={reload} />
  if (!data)
    return <Skeleton className="my-4 h-32" aria-label="正在加载学习概览" />
  return (
    <dl className="grid grid-cols-2 gap-x-3 gap-y-5 py-5">
      {learningStats(data).map(({ label, value, unit }) => (
        <div key={label} className="aaabbb flex min-w-0 flex-col gap-1">
          <dt className="text-[13px] text-muted-foreground">{label}</dt>
          <dd className="order-first flex flex-wrap items-baseline gap-x-1 text-xs text-muted-foreground">
            <strong className="text-[22px] leading-tight font-semibold wrap-anywhere text-foreground tabular-nums">
              {value.toLocaleString("zh-CN")}
            </strong>
            {unit}
          </dd>
        </div>
      ))}
    </dl>
  )
}

export function LearnerAccountPanel() {
  const { profile, avatar } = useAccount()
  const pathname = usePathname()
  if (!profile) return null
  return (
    <AccountPanel
      key={JSON.stringify([
        pathname,
        profile.id ?? profile.username,
        profile.organizationName,
      ])}
      profile={profile}
      avatar={avatar}
      isHome={pathname === "/learn"}
    />
  )
}

function AccountPanel({
  profile,
  avatar,
  isHome,
}: {
  profile: CurrentUser
  avatar?: string
  isHome: boolean
}) {
  const [expanded, setExpanded] = useState(false)
  const overviewId = useId()
  const name = profile.displayName.trim() || profile.username
  return (
    <aside
      aria-label="当前账号"
      data-home={isHome}
      className="learner-panel min-w-0 overflow-hidden @max-[48rem]/portal:data-[home=false]:hidden @min-[48rem]/portal:col-start-2"
    >
      <div className="flex items-center gap-3 px-3.5 py-3 @min-[48rem]/portal:flex-col @min-[48rem]/portal:gap-2 @min-[48rem]/portal:p-5 @min-[48rem]/portal:text-center">
        <Avatar className="size-11 @min-[48rem]/portal:size-14">
          <AvatarImage src={avatar} alt="" />
          <AvatarFallback className="bg-(--learner-tint) font-semibold text-(--learner-accent)">
            {avatarInitial(name)}
          </AvatarFallback>
        </Avatar>
        <div className="min-w-0 flex-1 @min-[48rem]/portal:w-full @min-[48rem]/portal:flex-none">
          <p className="text-base font-semibold wrap-anywhere @min-[48rem]/portal:text-lg">
            {name}
          </p>
          <p className="mt-0.5 flex items-start gap-1 text-[13px] leading-5 text-muted-foreground @min-[48rem]/portal:justify-center">
            <Building2 className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
            <span className="sr-only">当前组织</span>
            <span className="min-w-0 wrap-anywhere">
              {profile.organizationName?.trim() || "未提供组织名称"}
            </span>
          </p>
        </div>
        <button
          type="button"
          aria-label="学习概览"
          aria-expanded={expanded}
          aria-controls={overviewId}
          onClick={() => setExpanded(!expanded)}
          className="flex min-h-11 min-w-11 shrink-0 items-center justify-center gap-1 rounded-md text-[13px] font-medium text-(--learner-accent) focus-visible:ring-2 focus-visible:ring-ring @min-[48rem]/portal:hidden"
        >
          概览
          <ChevronDown
            aria-hidden="true"
            className={expanded ? "size-4 rotate-180" : "size-4"}
          />
        </button>
      </div>
      <div
        id={overviewId}
        data-expanded={expanded}
        className="hidden data-[expanded=true]:block @min-[48rem]/portal:block"
      >
        <div className="border-y border-(--list-line) px-3.5 @min-[48rem]/portal:px-5">
          <LearningStats />
        </div>
        <div className="divide-y divide-(--list-line)">
          <Link href="/learn/user" className={accountLinkClassName}>
            <UserRound className="size-4 shrink-0" aria-hidden="true" />
            个人中心
            <ChevronRight
              className="ml-auto size-4 shrink-0 text-muted-foreground group-hover:text-current"
              aria-hidden="true"
            />
          </Link>
          {canAccessDashboard(profile) && (
            <Link
              href="/dashboard"
              target="_blank"
              rel="noopener noreferrer"
              className={accountLinkClassName}
            >
              <LayoutDashboard className="size-4 shrink-0" aria-hidden="true" />
              管理后台
              <ChevronRight
                className="ml-auto size-4 shrink-0 text-muted-foreground group-hover:text-current"
                aria-hidden="true"
              />
            </Link>
          )}
        </div>
      </div>
    </aside>
  )
}
