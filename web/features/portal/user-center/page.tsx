"use client"

import { dialog } from "@/components/dialog"
import { Suspense, useEffect, useState, type ReactNode } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import {
  BookOpenCheck,
  Building2,
  History,
  FileCheck2,
  House,
  Star,
  UserRound,
} from "lucide-react"
import { useAccount } from "@/components/account-provider"
import { Button } from "@/components/ui/button"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card"
import {
  Empty,
  EmptyHeader,
  EmptyTitle,
  EmptyMedia,
} from "@/components/ui/empty"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import { cn } from "@/lib/utils"
import { currentPagePath, loginHref } from "@/lib/login-redirect"
import { PortalProfileForm, PortalPasswordForm } from "../profile/forms"
import { PortalUserHome } from "./home"
import { LearnerRecords, RecordsSkeleton } from "./records"

const pages = [
  {
    href: "/learn/user",
    label: "首页",
    icon: House,
    section: "home",
  },
  {
    href: "/learn/user/practice-records",
    label: "练习记录",
    icon: History,
    section: "practice-records",
  },
  {
    href: "/learn/user/exam-records",
    label: "考试记录",
    icon: FileCheck2,
    section: "exam-records",
  },
  {
    href: "/learn/user/mistakes",
    label: "错题本",
    icon: BookOpenCheck,
    section: "mistakes",
  },
  {
    href: "/learn/user/favorites",
    label: "试题收藏",
    icon: Star,
    section: "favorites",
  },
  {
    href: "/learn/user/profile",
    label: "个人资料",
    icon: UserRound,
    section: "profile",
  },
] as const

function UserCenterContent({
  section,
  children,
}: {
  section: string
  children: ReactNode
}) {
  if (section === "profile" || section === "account") {
    return (
      <TabsContent value={section} className="pt-2">
        {children}
      </TabsContent>
    )
  }
  return <div className="pt-2">{children}</div>
}

function confirmLeave() {
  return dialog.confirm({
    type: "warning",
    destructive: true,
    title: "放弃资料修改？",
    content: "离开后，当前未保存的个人资料修改将丢失。",
    cancelText: "继续编辑",
    confirmText: "放弃修改",
  })
}

export function PortalUserCenterPage({
  section,
}: {
  section: (typeof pages)[number]["section"] | "account"
}) {
  const { profile, avatar, loading, authenticated, error, retry } = useAccount()
  const router = useRouter()
  const [busy, setBusy] = useState(false)
  const [dirty, setDirty] = useState(false)

  useEffect(() => {
    if (!loading && !authenticated) router.replace(loginHref(currentPagePath()))
  }, [loading, authenticated, router])

  useEffect(() => {
    if (!dirty && !busy) return
    const beforeUnload = (event: BeforeUnloadEvent) => event.preventDefault()
    const beforeNavigate = async (event: MouseEvent) => {
      const link = (event.target as Element).closest?.<HTMLAnchorElement>(
        "a[href]"
      )
      if (
        !link ||
        event.defaultPrevented ||
        link.hasAttribute("download") ||
        (link.target && link.target !== "_self") ||
        link.origin !== location.origin ||
        event.ctrlKey ||
        event.metaKey ||
        event.shiftKey ||
        event.altKey ||
        event.button !== 0
      )
        return
      if (
        link.pathname === location.pathname &&
        link.search === location.search
      )
        return
      event.preventDefault()
      event.stopPropagation()
      const href = link.href
      if (!busy && (await confirmLeave())) router.push(href)
    }
    window.addEventListener("beforeunload", beforeUnload)
    document.addEventListener("click", beforeNavigate, true)
    return () => {
      window.removeEventListener("beforeunload", beforeUnload)
      document.removeEventListener("click", beforeNavigate, true)
    }
  }, [dirty, busy, router])

  const isProfile = section === "profile" || section === "account"
  const isRecords = section === "practice-records" || section === "exam-records"
  const activeSection = isProfile ? "profile" : section
  const current = pages.find((page) => page.section === activeSection)!
  const name = profile?.displayName.trim() || profile?.username || "用户"
  const Icon = current.icon

  return (
    <div
      className={cn(
        "portal-profile-shell grid items-start gap-2.5 xl:grid-cols-[260px_minmax(0,1fr)]",
        section === "exam-records" &&
          "flex-1 grid-rows-[auto_1fr] xl:grid-rows-1"
      )}
    >
      <aside
        className="flex min-w-0 flex-col gap-2.5"
        aria-label="个人中心侧边栏"
      >
        <Card className="hidden ring-0 md:flex md:max-xl:py-3">
          <CardHeader className="items-center justify-items-center gap-3 text-center md:max-xl:grid-cols-[40px_minmax(0,1fr)] md:max-xl:justify-items-start md:max-xl:gap-x-3 md:max-xl:gap-y-0 md:max-xl:text-left">
            {loading ? (
              <Skeleton
                className="size-16 md:max-xl:col-span-2 md:max-xl:size-10"
                aria-label="正在加载用户信息"
              />
            ) : profile ? (
              <>
                <Avatar className="size-16 md:max-xl:col-start-1 md:max-xl:row-span-2 md:max-xl:row-start-1 md:max-xl:size-10">
                  <AvatarImage src={avatar} alt="" />
                  <AvatarFallback>
                    {Array.from(name).slice(0, 2).join("")}
                  </AvatarFallback>
                </Avatar>
                <CardTitle className="w-full break-all md:max-xl:col-start-2 md:max-xl:row-start-1 md:max-xl:self-end">
                  {name}
                </CardTitle>
                {profile.organizationName && (
                  <CardDescription className="flex max-w-full items-start justify-center gap-1.5 md:max-xl:col-start-2 md:max-xl:row-start-2 md:max-xl:self-start">
                    <Building2
                      className="mt-0.5 size-4 shrink-0"
                      aria-hidden="true"
                    />
                    <span className="min-w-0 break-all">
                      {profile.organizationName}
                    </span>
                  </CardDescription>
                )}
              </>
            ) : (
              <CardTitle>个人中心</CardTitle>
            )}
          </CardHeader>
        </Card>
        <nav
          aria-label="个人中心"
          className="portal-user-nav flex justify-between gap-0 overflow-x-auto rounded-md bg-background px-1 py-1.5 min-[390px]:gap-1 min-[390px]:px-2 md:grid md:grid-cols-3 md:gap-1 md:p-2.5 xl:grid-cols-1"
        >
          {pages.map(({ href, label, icon: Icon, section: target }) => (
            <Link
              key={href}
              href={href}
              aria-current={activeSection === target ? "page" : undefined}
              className="flex min-h-11 min-w-11 flex-auto items-center justify-center rounded-md px-0.5 text-center text-[13px] whitespace-nowrap min-[390px]:text-sm md:min-w-0 md:justify-start md:gap-2 md:p-2.5 md:text-left"
            >
              <Icon
                className="hidden size-4 shrink-0 md:block"
                aria-hidden="true"
              />
              {label}
            </Link>
          ))}
        </nav>
      </aside>
      <section
        className={
          isRecords
            ? cn(
                "min-h-80 min-w-0 rounded-md bg-background px-4 py-4 lg:px-7 lg:py-5",
                section === "exam-records" && "flex flex-col self-stretch"
              )
            : "min-h-80 min-w-0 rounded-md bg-background px-3 py-2"
        }
        aria-labelledby="portal-profile-heading"
      >
        {isRecords && !error && !loading && profile ? (
          <Suspense fallback={<RecordsSkeleton />}>
            <LearnerRecords
              exam={section === "exam-records"}
              key={profile.id ?? profile.username}
            />
          </Suspense>
        ) : (
          <Tabs
            value={section}
            onValueChange={async (value) => {
              if (value === section || busy) return
              if (dirty && !(await confirmLeave())) return
              router.push(
                value === "account"
                  ? "/learn/user/profile/account"
                  : "/learn/user/profile"
              )
            }}
          >
            {isProfile ? (
              <>
                <h1 id="portal-profile-heading" className="sr-only">
                  个人资料
                </h1>
                <div className="border-b border-border">
                  <TabsList
                    variant="line"
                    aria-label="个人资料设置"
                    className="portal-profile-tabs"
                  >
                    <TabsTrigger
                      value="profile"
                      className="min-h-11 px-3"
                      disabled={busy}
                    >
                      个人资料
                    </TabsTrigger>
                    <TabsTrigger
                      value="account"
                      className="min-h-11 px-3"
                      disabled={busy}
                    >
                      账号设置
                    </TabsTrigger>
                  </TabsList>
                </div>
              </>
            ) : section === "home" ? (
              <h1 id="portal-profile-heading" className="sr-only">
                个人中心首页
              </h1>
            ) : (
              <div className="flex min-h-8 items-center border-b border-border pb-2">
                <h1 id="portal-profile-heading" className="text-sm font-medium">
                  {current.label}
                </h1>
              </div>
            )}
            <UserCenterContent section={section}>
              {error ? (
                <div className="m-4 flex flex-col items-start gap-3">
                  <p role="alert" className="text-sm">
                    {error}
                  </p>
                  <Button variant="outline" onClick={retry}>
                    重试
                  </Button>
                </div>
              ) : loading || !profile ? (
                <Skeleton className="m-4 h-80" aria-label="正在加载个人中心" />
              ) : section === "home" ? (
                <PortalUserHome />
              ) : section === "profile" ? (
                <PortalProfileForm
                  key={profile.id ?? profile.username}
                  user={profile}
                  busy={busy}
                  setBusy={setBusy}
                  setDirty={setDirty}
                />
              ) : section === "account" ? (
                <PortalPasswordForm
                  key={profile.id ?? profile.username}
                  busy={busy}
                  setBusy={setBusy}
                  setDirty={setDirty}
                />
              ) : (
                <Empty className="min-h-64">
                  <EmptyHeader>
                    <EmptyMedia variant="icon">
                      <Icon aria-hidden="true" />
                    </EmptyMedia>
                    <EmptyTitle>暂未开放</EmptyTitle>
                  </EmptyHeader>
                </Empty>
              )}
            </UserCenterContent>
          </Tabs>
        )}
      </section>
    </div>
  )
}
