import {
  CircleDot,
  CheckCircle2,
  Lock,
  BookOpen,
  Eye,
  FileText,
  Layers,
  Package,
  Play,
  Users,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { LessonKind } from "@/src/generated/enums"
import { cn } from "@/lib/utils"
import { CertificateLink } from "@/features/certificates/records"
import type { CourseStats, Lesson, CourseDetail, Progress } from "./api"
import { cleanIntroductionHtml } from "./course-introduction"
import { CourseCover } from "./media"
import { dueLabel, overdue } from "./assignment"
import { FinalExamAction, FinalExamRow } from "./FinalExamAction"
import { duration, ProgressMeter } from "./LearningProgress"

export type CourseOverviewData = Progress & {
  standalone?: boolean
  courseId?: number
  enrollmentId?: number
  requirements?: { title: string; deadlineAt?: string; description: string }[]
} & Pick<CourseDetail, "title" | "summary" | "introduction" | "lessons"> & {
    coverUrl: string | File
  }

function CourseFacts({
  data,
  stats,
}: {
  data: CourseOverviewData
  stats: CourseStats
}) {
  const { lessons } = data
  const scorm = lessons.filter((x) => x.kind === LessonKind.Scorm).length
  const pdf = lessons.filter((x) => x.kind === LessonKind.PDF).length
  const text = lessons.length - pdf - scorm
  return (
    <div className="flex flex-wrap gap-x-3 gap-y-2 text-[13px] text-muted-foreground tabular-nums @sm:gap-x-6 @sm:text-sm [&_li]:flex [&_li]:items-center [&_li]:gap-1.5 [&_svg]:size-4 [&_svg]:shrink-0">
      <ul className="flex flex-wrap gap-[inherit] empty:hidden @max-xs:[&>li:first-child]:min-w-20">
        {!data.standalone && (
          <li>
            <Layers aria-hidden />共 {lessons.length} 节
          </li>
        )}
        {!!lessons.length && (
          <li>
            <BookOpen aria-hidden />
            {[
              text > 0 && (text === lessons.length ? "图文" : `${text} 节图文`),
              pdf > 0 && (pdf === lessons.length ? "文档" : `${pdf} 节文档`),
              scorm > 0 &&
                (scorm === lessons.length ? "SCORM" : `${scorm} 节 SCORM`),
            ]
              .filter(Boolean)
              .join("、")}
          </li>
        )}
      </ul>
      <ul className="flex flex-wrap gap-[inherit] empty:hidden @max-xs:[&>li:first-child]:min-w-20">
        <li>
          <Eye aria-hidden />
          {stats.viewCount} 次查看
        </li>
        <li>
          <Users aria-hidden />
          {stats.learnerCount} 人报名
        </li>
      </ul>
    </div>
  )
}

function CourseProgress({ data }: { data: Progress }) {
  const value = Math.floor(data.progress ?? 0)
  return (
    <div className="grid min-w-0 flex-1 gap-2 text-sm tabular-nums">
      <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
        <span className="flex items-baseline gap-2 font-medium">
          {data.standalone
            ? "课件进度"
            : data.finalExam
              ? "章节进度"
              : "学习进度"}
          <span className="text-base font-semibold text-(--learner-accent)">
            {value}%
          </span>
        </span>
        <div className="flex flex-wrap gap-x-4 gap-y-1 text-[13px] text-muted-foreground">
          {!data.standalone && (
            <span>
              已完成 {data.completedChapterCount}/{data.chapterCount} 节
            </span>
          )}
          <span>累计学习 {duration(data.studySeconds)}</span>
        </div>
      </div>
      <ProgressMeter value={value} complete={!!data.completedAt} />
    </div>
  )
}

function OverviewDirectory({ lessons }: { lessons: Lesson[] }) {
  return (
    <ol className="grid px-3 pb-3 md:px-8 md:pb-5">
      {lessons.map((lesson, index) => {
        const ContentIcon =
          lesson.kind === LessonKind.Scorm
            ? Package
            : lesson.kind === LessonKind.PDF
              ? FileText
              : BookOpen
        return (
          <li
            key={lesson.id}
            className="grid grid-cols-[2rem_minmax(0,1fr)_auto] items-center gap-3 border-b border-border/70 py-3 last:border-0 md:grid-cols-[2.5rem_minmax(0,1fr)_auto] md:gap-4 md:py-4"
          >
            <span
              aria-hidden
              className="grid size-8 place-items-center rounded-md bg-muted/60 text-sm font-medium text-muted-foreground tabular-nums md:size-10"
            >
              {String(index + 1).padStart(2, "0")}
            </span>
            <div className="grid min-w-0 gap-1.5">
              <span className="text-sm font-medium break-words md:text-base">
                {lesson.title}
              </span>
              <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <ContentIcon className="size-3.5" aria-hidden />
                {lesson.kind === LessonKind.Scorm
                  ? "SCORM"
                  : lesson.kind === LessonKind.PDF
                    ? "文档"
                    : "图文"}
              </span>
            </div>
            {lesson.completedAt ? (
              <span className="flex items-center gap-1.5 text-xs text-success">
                <CheckCircle2 className="size-4" />
                已完成
              </span>
            ) : lesson.locked ? (
              <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <Lock className="size-4" />
                未解锁
              </span>
            ) : lesson.startedAt ? (
              <span className="flex items-center gap-1.5 text-xs text-primary">
                <CircleDot className="size-4" />
                学习中
              </span>
            ) : null}
          </li>
        )
      })}
    </ol>
  )
}

export function CourseOverview({
  data,
  cover,
  stats,
  directory,
  onDirectoryChange,
  onStart,
  busy = false,
  error,
}: {
  cover?: React.ReactNode
  data: CourseOverviewData
  stats: CourseStats
  directory: boolean
  onDirectoryChange: (directory: boolean) => void
  onStart: () => void
  busy?: boolean
  error?: string
}) {
  const lessons = data.lessons
  const introduction = cleanIntroductionHtml(data.introduction).trim()
  return (
    <div className="grid min-w-0 gap-3 md:gap-4">
      <section className="learner-panel min-w-0 overflow-hidden">
        <div className="grid items-start gap-3 p-3 md:grid-cols-[minmax(0,0.85fr)_minmax(0,1.5fr)] md:gap-x-7 md:gap-y-5 md:p-8 xl:grid-cols-[380px_minmax(0,1fr)] xl:gap-8">
          {cover ?? <CourseCover source={data.coverUrl} className="w-full" />}
          <div
            className={cn(
              "flex min-w-0 flex-col gap-4 md:self-center xl:gap-6",
              !!data.enrollmentId && "md:max-lg:contents"
            )}
          >
            <div className="@container flex min-w-0 flex-col gap-4 md:max-lg:my-auto xl:gap-6">
              <header className="grid gap-1.5">
                <h1 className="text-xl leading-7 font-semibold wrap-anywhere md:text-2xl md:leading-9">
                  {data.title}
                </h1>
                {data.summary && (
                  <p className="text-sm leading-6 wrap-anywhere whitespace-pre-line text-muted-foreground">
                    {data.summary}
                  </p>
                )}
              </header>
              <CourseFacts data={data} stats={stats} />
              {data.requirements?.map((task, i) => (
                <div key={i} className="grid gap-1.5 text-sm">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant="secondary" className="text-primary">
                      必修
                    </Badge>
                    {task.title !== data.title && (
                      <span className="font-medium wrap-anywhere">
                        {task.title}
                      </span>
                    )}
                    <span
                      className={cn(
                        "text-xs text-muted-foreground",
                        !data.completedAt &&
                          overdue(task.deadlineAt) &&
                          "text-destructive"
                      )}
                    >
                      {!data.completedAt && overdue(task.deadlineAt)
                        ? "已逾期 · "
                        : ""}
                      {dueLabel(task.deadlineAt, data.completedAt)}
                    </span>
                  </div>
                  {task.description && (
                    <p className="text-sm leading-6 wrap-anywhere whitespace-pre-line text-muted-foreground">
                      {task.description}
                    </p>
                  )}
                </div>
              ))}
            </div>
            <div className="@container col-span-full grid min-w-0 gap-3">
              <div className="flex flex-col gap-4 border-t border-(--list-line) pt-4 @lg:flex-row @lg:items-center @lg:gap-6 @2xl:pt-5 [&>.learner-submit]:min-h-11 [&>.learner-submit]:min-w-36 [&>.learner-submit:hover]:bg-(--action-hover)">
                {!!data.enrollmentId && <CourseProgress data={data} />}
                {data.finalExam &&
                data.finalExam.state !== "locked" &&
                !data.completedAt ? (
                  <FinalExamAction exam={data.finalExam} />
                ) : (
                  <Button
                    className="learner-submit gap-2 px-3.5"
                    disabled={busy || !lessons.length}
                    onClick={onStart}
                  >
                    <Play aria-hidden />
                    {busy
                      ? "正在打开…"
                      : data.completedAt
                        ? "查看课程"
                        : data.startedAt
                          ? "继续学习"
                          : "开始学习"}
                  </Button>
                )}
              </div>
              {error && (
                <p role="alert" className="text-sm text-destructive">
                  {error}
                </p>
              )}
              {!!data.enrollmentId && data.completedAt && !!data.courseId && (
                <CertificateLink source={"course:" + data.courseId} />
              )}
            </div>
          </div>
        </div>
      </section>
      <section className="learner-panel min-h-80 min-w-0">
        <Tabs
          value={directory && !data.standalone ? "directory" : "introduction"}
          onValueChange={(value) => onDirectoryChange(value === "directory")}
          className="min-w-0"
        >
          <div className="border-b border-(--list-line) px-3 md:px-5">
            <TabsList
              variant="line"
              activateOnFocus
              aria-label="课程详情"
              className="learner-panel-tabs"
            >
              <TabsTrigger value="introduction" className="min-h-11 px-3">
                课程介绍
              </TabsTrigger>
              {!data.standalone && (
                <TabsTrigger value="directory" className="min-h-11 px-3">
                  课程目录
                </TabsTrigger>
              )}
            </TabsList>
          </div>
          <TabsContent
            value="introduction"
            className="min-w-0 px-3 pt-4 pb-6 md:px-8 md:pt-6"
          >
            {introduction ? (
              <div
                className="max-w-4xl overflow-x-auto text-base leading-7 break-words text-foreground/90 [&_a]:text-(--learner-accent) [&_a]:underline [&_a]:underline-offset-4 [&_blockquote]:my-5 [&_blockquote]:border-l-2 [&_blockquote]:border-primary/30 [&_blockquote]:pl-4 [&_blockquote]:text-muted-foreground [&_h1]:mt-8 [&_h1]:mb-4 [&_h1]:text-xl [&_h1]:font-semibold [&_h2]:mt-8 [&_h2]:mb-4 [&_h2]:text-lg [&_h2]:font-semibold [&_h3]:mt-6 [&_h3]:mb-3 [&_h3]:font-semibold [&_h4]:mt-6 [&_h4]:mb-3 [&_h4]:font-semibold [&_h5]:mt-6 [&_h5]:mb-3 [&_h5]:font-semibold [&_h6]:mt-6 [&_h6]:mb-3 [&_h6]:font-semibold [&_hr]:my-6 [&_li]:my-2 [&_ol]:mb-5 [&_ol]:list-decimal [&_ol]:pl-6 [&_p]:mb-4 [&_pre]:overflow-x-auto [&_pre]:rounded-md [&_pre]:bg-muted [&_pre]:p-4 [&_strong]:font-semibold [&_table]:my-5 [&_table]:w-full [&_table]:border-collapse [&_td]:border [&_td]:p-3 [&_th]:border [&_th]:bg-muted/50 [&_th]:p-3 [&_th]:text-left [&_ul]:mb-5 [&_ul]:list-disc [&_ul]:pl-6 [&>:first-child]:mt-0 [&>:last-child]:mb-0"
                dangerouslySetInnerHTML={{ __html: introduction }}
              />
            ) : (
              <p className="py-8 text-center text-sm text-muted-foreground">
                暂无课程介绍
              </p>
            )}
            {data.standalone && data.finalExam && (
              <FinalExamRow exam={data.finalExam} review={onStart} />
            )}
          </TabsContent>
          <TabsContent value="directory" className="min-w-0">
            {lessons.length ? (
              <OverviewDirectory lessons={lessons} />
            ) : (
              <p className="px-4 py-12 text-center text-sm text-muted-foreground">
                暂无课程章节
              </p>
            )}
            {data.finalExam && (
              <FinalExamRow exam={data.finalExam} review={onStart} />
            )}
          </TabsContent>
        </Tabs>
      </section>
    </div>
  )
}
