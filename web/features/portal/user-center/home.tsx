import Link from "next/link"
import { ChevronRight, CircleHelp } from "lucide-react"
import type { PracticeRecord } from "@/api/practices"
import { Button } from "@/components/ui/button"
import {
  Popover,
  PopoverTrigger,
  PopoverContent,
} from "@/components/ui/popover"
import { Skeleton } from "@/components/ui/skeleton"
import { useResource, type PageResult } from "@/hooks/use-dashboard-paged-list"
import { LearnerSection } from "../learner-section"
import { path } from "../review/actions"
import type { ReviewPage } from "../review/list"
import { useLearningRefresh } from "../use-learning-refresh"
import { ExamRecordRow, PracticeRecordRow, type ExamRecord } from "./record-row"
import { learningStats, useLearningOverview } from "../use-learning-overview"
import { StudyTrend } from "./study-trend"

function Retry({ error, reload }: { error: string; reload: () => void }) {
  return (
    <div
      role="alert"
      className="learner-panel flex flex-wrap items-center justify-center gap-3 p-4 text-sm"
    >
      {error}
      <Button variant="outline" className="learner-action" onClick={reload}>
        重试
      </Button>
    </div>
  )
}

function Summary() {
  const { data, error, reload } = useLearningOverview()
  if (error) return <Retry error={error} reload={reload} />
  if (!data) return <Skeleton className="h-88" aria-label="正在加载学习概览" />
  const stats = learningStats(data)
  return (
    <>
      <div className="grid grid-cols-2 gap-px overflow-hidden rounded-[10px] bg-(--list-line) md:grid-cols-4">
        {stats.map(({ label, icon: Icon, value, unit, href, title }) => (
          <div key={label} className="relative bg-card">
            <Link
              href={href}
              className="block h-full px-3 py-3 hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset sm:px-5 md:py-4"
            >
              <div className="flex items-center gap-1.5 text-[13px] text-muted-foreground">
                <Icon className="size-4 text-muted-foreground" aria-hidden />
                {label}
              </div>
              <div className="mt-1 flex flex-wrap items-baseline gap-x-1.5 md:mt-2">
                <strong className="text-[22px] leading-tight font-semibold wrap-anywhere tabular-nums md:text-[26px]">
                  {value.toLocaleString("zh-CN")}
                </strong>
                <span className="text-xs text-muted-foreground">{unit}</span>
              </div>
            </Link>
            {title && (
              <Popover>
                <PopoverTrigger
                  aria-label="答题统计说明"
                  className="absolute top-0 right-0 flex size-11 items-center justify-center rounded-md text-muted-foreground hover:text-foreground max-[360px]:justify-end max-[360px]:pr-2 md:top-1 md:right-1 md:size-9"
                >
                  <CircleHelp className="size-3.5" />
                </PopoverTrigger>
                <PopoverContent className="max-w-[90vw] text-[13px]">
                  {title}
                </PopoverContent>
              </Popover>
            )}
          </div>
        ))}
      </div>
      <StudyTrend days={data.days} studySeconds={data.studySeconds} />
    </>
  )
}

function Mistakes() {
  const { data, error, reload } = useResource<ReviewPage>(
    path + "?collection=pending&pageSize=1"
  )
  useLearningRefresh(reload, path, "/practice-records")
  if (error) return <Retry error={error} reload={reload} />
  if (!data || (!data.pending && !data.mastered)) return null
  return (
    <section className="learner-panel grid grid-cols-[1fr_auto] items-center gap-x-4 px-4 py-2 text-sm sm:grid-cols-[auto_1fr_auto] sm:gap-x-6 md:px-5">
      <Link
        className="inline-flex min-h-11 w-fit items-center gap-1 text-base font-semibold hover:underline"
        href="/learn/user/mistakes"
      >
        错题本
        <ChevronRight className="size-4 text-muted-foreground" />
      </Link>
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[13px] text-muted-foreground max-sm:col-span-2 max-sm:row-start-2 max-sm:pt-1 max-sm:pb-2">
        <span>
          待复习{" "}
          <strong className="text-(--learner-accent)">{data.pending}</strong> 题
        </span>
        <span>已掌握 {data.mastered} 题</span>
        <progress
          aria-label="错题掌握进度"
          value={data.mastered}
          max={data.pending + data.mastered}
          className="hidden h-1.5 max-w-44 min-w-12 flex-1 appearance-none overflow-hidden rounded-full bg-muted text-primary sm:block [&::-moz-progress-bar]:bg-current [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:bg-current"
        />
      </div>
      {data.available > 0 && (
        <Button
          className="learner-action ml-auto"
          nativeButton={false}
          render={<Link href="/learn/practice-review?collection=pending" />}
        >
          开始复习
        </Button>
      )}
    </section>
  )
}

function Recent({ exam = false }: { exam?: boolean }) {
  const kind = exam ? "考试" : "练习"
  const endpoint = exam ? "/exam-records" : "/practice-records"
  const { data, error, reload } = useResource<
    PageResult<ExamRecord | PracticeRecord>
  >(endpoint + "?page=1&pageSize=3")
  useLearningRefresh(reload, endpoint)
  return (
    <LearnerSection
      title={"最近" + kind}
      actions={
        <Link
          className="inline-flex min-h-11 items-center text-[13px] text-(--learner-accent) hover:underline"
          aria-label={"查看全部" + kind + "记录"}
          href={"/learn/user" + endpoint}
        >
          查看全部
          <ChevronRight className="size-4" />
        </Link>
      }
    >
      <div className="px-3 md:px-5">
        {error ? (
          <Retry error={error} reload={reload} />
        ) : !data ? (
          <Skeleton className="my-4 h-28" />
        ) : !data.items.length ? (
          <p className="py-6 text-center text-[13px] text-muted-foreground md:py-10 md:text-sm">
            暂无{kind}记录
          </p>
        ) : (
          <ul className="@container divide-y">
            {data.items.map((r) =>
              "examId" in r ? (
                <ExamRecordRow key={r.id} record={r} overview />
              ) : (
                <PracticeRecordRow key={r.id} record={r} overview />
              )
            )}
          </ul>
        )}
      </div>
    </LearnerSection>
  )
}

export function PortalUserHome() {
  return (
    <div className="learner-ui grid min-w-0 grid-cols-1 gap-3 md:gap-4">
      <h1 className="sr-only">学习概览</h1>
      <Summary />
      <Mistakes />
      <div className="grid grid-cols-1 items-start gap-3 md:grid-cols-2 md:gap-4">
        <Recent />
        <Recent exam />
      </div>
    </div>
  )
}
