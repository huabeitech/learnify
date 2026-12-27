"use client"

import { Records } from "@/features/certificates/records"
import { dialog } from "@/components/dialog"
import { useEffect, useState } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { Building2, ChartNoAxesColumn, UserRound } from "lucide-react"
import { errorMessage } from "@/api/client"
import { useAccount } from "@/components/account-provider"
import { Button } from "@/components/ui/button"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import { toast } from "@/components/ui/toast"
import { currentPagePath, loginHref } from "@/lib/login-redirect"
import { PortalProfileForm, PortalPasswordForm } from "../profile/forms"
import { recordNavigation } from "./navigation"
import { PortalUserHome } from "./home"
import { ReviewList } from "../review/list"
import { LearnerRecords } from "./records"

const pages = [
  {
    href: "/learn/user",
    label: "学习概览",
    icon: ChartNoAxesColumn,
  },
  ...recordNavigation,
  {
    href: "/learn/user/profile",
    label: "个人资料",
    icon: UserRound,
  },
] as const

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
  section:
    | "home"
    | "profile"
    | "account"
    | "certificates"
    | "practice-records"
    | "exam-records"
    | "mistakes"
    | "favorites"
}) {
  const {
    profile,
    avatar,
    loading,
    authenticated,
    error,
    retry,
    logout,
    loggingOut,
  } = useAccount()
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
  const review = section === "mistakes" || section === "favorites"
  const isRecords = section === "practice-records" || section === "exam-records"
  const activeHref = isProfile
    ? "/learn/user/profile"
    : isRecords || review || section === "certificates"
      ? `/learn/user/${section}`
      : "/learn/user"
  const name = profile?.displayName.trim() || profile?.username || "用户"

  return (
    <div className="grid items-start gap-3 md:gap-4 @min-[78rem]/portal:grid-cols-[232px_minmax(0,1fr)]">
      <aside
        className="learner-panel flex min-w-0 flex-col overflow-hidden"
        aria-label="个人中心侧边栏"
      >
        <Card className="hidden rounded-none border-b shadow-none ring-0 md:flex md:@max-[78rem]/portal:py-2">
          <CardHeader className="items-center justify-items-center gap-3 text-center md:@max-[78rem]/portal:grid-cols-[40px_minmax(0,1fr)] md:@max-[78rem]/portal:justify-items-start md:@max-[78rem]/portal:gap-x-3 md:@max-[78rem]/portal:gap-y-0 md:@max-[78rem]/portal:text-left">
            {loading ? (
              <Skeleton
                className="size-16 md:@max-[78rem]/portal:col-span-2 md:@max-[78rem]/portal:size-10"
                aria-label="正在加载用户信息"
              />
            ) : profile ? (
              <>
                <Avatar className="size-16 md:@max-[78rem]/portal:col-start-1 md:@max-[78rem]/portal:row-span-2 md:@max-[78rem]/portal:row-start-1 md:@max-[78rem]/portal:size-10">
                  <AvatarImage src={avatar} alt="" />
                  <AvatarFallback>
                    {Array.from(name).slice(0, 2).join("")}
                  </AvatarFallback>
                </Avatar>
                <CardTitle className="w-full break-all md:@max-[78rem]/portal:col-start-2 md:@max-[78rem]/portal:row-start-1 md:@max-[78rem]/portal:self-end">
                  {name}
                </CardTitle>
                {profile.organizationName && (
                  <CardDescription className="flex max-w-full items-start justify-center gap-1.5 md:@max-[78rem]/portal:col-start-2 md:@max-[78rem]/portal:row-start-2 md:@max-[78rem]/portal:self-start">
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
          className="portal-user-nav grid grid-cols-4 gap-x-1 gap-y-2.5 px-1.5 py-[5px] min-[560px]:grid-cols-7 md:gap-y-1 md:p-2 @min-[78rem]/portal:grid-cols-1 @min-[78rem]/portal:p-2.5"
        >
          {pages.map(({ href, label, icon: Icon }) => (
            <Link
              key={href}
              href={href}
              aria-current={activeHref === href ? "page" : undefined}
              className="flex min-h-11 min-w-11 items-center justify-center rounded-md px-0.5 text-center text-[13px] whitespace-nowrap max-md:relative max-md:min-h-[34px] max-md:before:absolute max-md:before:inset-x-0 max-md:before:-inset-y-[5px] md:min-h-9 md:min-w-0 md:gap-2 md:px-1 md:text-sm lg:px-2 @min-[78rem]/portal:justify-start @min-[78rem]/portal:text-left"
            >
              <Icon
                className="hidden size-4 shrink-0 lg:block"
                aria-hidden="true"
              />
              {label}
            </Link>
          ))}
        </nav>
      </aside>
      {section === "certificates" ? (
        <Records mine />
      ) : review ? (
        <ReviewList
          key={section + profile?.id}
          favorites={section === "favorites"}
        />
      ) : isRecords ? (
        <div className="learner-ui min-w-0">
          <LearnerRecords exam={section === "exam-records"} />
        </div>
      ) : error ? (
        <div className="learner-panel p-4">
          <p role="alert" className="text-sm">
            {error}
          </p>
          <Button variant="outline" onClick={retry}>
            重试
          </Button>
        </div>
      ) : loading || !profile ? (
        <Skeleton className="h-80" aria-label="正在加载个人中心" />
      ) : section === "home" ? (
        <PortalUserHome key={profile.id ?? profile.username} />
      ) : (
        <section
          className="learner-panel min-h-80 min-w-0"
          aria-labelledby="portal-profile-heading"
        >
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
            <h1 id="portal-profile-heading" className="sr-only">
              个人资料
            </h1>
            <div className="border-b border-(--list-line) px-3 md:px-5">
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
            <TabsContent value={section} className="px-3 py-2 md:px-4">
              {section === "profile" ? (
                <PortalProfileForm
                  key={profile.id ?? profile.username}
                  user={profile}
                  busy={busy}
                  setBusy={setBusy}
                  setDirty={setDirty}
                />
              ) : section === "account" ? (
                <>
                  <PortalPasswordForm
                    key={profile.id ?? profile.username}
                    busy={busy}
                    setBusy={setBusy}
                    setDirty={setDirty}
                  />
                  <div className="mx-4 border-t py-4 md:hidden">
                    <Button
                      variant="outline"
                      className="min-h-11"
                      disabled={busy || loggingOut}
                      onClick={async () => {
                        if (dirty && !(await confirmLeave())) return
                        try {
                          await logout()
                          setDirty(false)
                        } catch (error) {
                          toast.add({
                            type: "error",
                            title: errorMessage(error, "退出登录失败，请重试"),
                          })
                        }
                      }}
                    >
                      {loggingOut ? "正在退出…" : "退出登录"}
                    </Button>
                  </div>
                </>
              ) : null}
            </TabsContent>
          </Tabs>
        </section>
      )}
    </div>
  )
}
