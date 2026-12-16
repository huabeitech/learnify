import Link from "next/link"
import { ArrowUpRight, BookOpenCheck, History, Star } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Empty,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty"
import { Separator } from "@/components/ui/separator"

const statistics = [
  { label: "累计练习", href: "/learn/user/practice-records", icon: History },
  { label: "待复习错题", href: "/learn/user/mistakes", icon: BookOpenCheck },
  { label: "收藏试题", href: "/learn/user/favorites", icon: Star },
] as const

/** Until learner records are connected, unknown values must not appear as zero. */
export function PortalUserHome() {
  return (
    <div className="flex flex-col gap-6 p-1 sm:p-3">
      <section
        aria-labelledby="learning-overview-heading"
        className="flex flex-col gap-4"
      >
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 id="learning-overview-heading" className="text-base font-medium">
            学习概览
          </h2>
          <span className="text-xs text-muted-foreground">统计暂不可用</span>
        </div>
        <div className="grid grid-cols-2 gap-3 lg:grid-cols-3">
          {statistics.map(({ label, href, icon: Icon }) => (
            <Link
              key={href}
              href={href}
              className="group flex min-w-0 flex-col gap-4 rounded-md bg-muted/50 p-4 transition-colors hover:bg-accent"
            >
              <div className="flex items-center justify-between gap-2">
                <Icon className="size-5 text-primary" aria-hidden="true" />
                <ArrowUpRight
                  className="size-4 text-muted-foreground"
                  aria-hidden="true"
                />
              </div>
              <div className="flex flex-col gap-1">
                <span
                  className="text-2xl font-semibold tabular-nums"
                  aria-label="数据暂不可用"
                >
                  —
                </span>
                <span className="text-sm text-muted-foreground">{label}</span>
              </div>
            </Link>
          ))}
        </div>
        <Button
          nativeButton={false}
          render={<Link href="/learn/practice" />}
          className="min-h-11 self-start"
        >
          去练习
        </Button>
      </section>
      <Separator />
      <section aria-labelledby="recent-activity-heading">
        <h2 id="recent-activity-heading" className="text-base font-medium">
          最近动态
        </h2>
        <Empty className="min-h-44">
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <History aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle>学习动态暂不可用</EmptyTitle>
          </EmptyHeader>
        </Empty>
      </section>
    </div>
  )
}
