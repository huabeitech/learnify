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
import { ProgressSummary } from "./LearningProgress"

export type CourseOverviewData = Progress & {
  standalone?: boolean
  courseId?: number
  enrollmentId?: number
  requirements?: { title: string; deadlineAt?: string; description: string }[]
} & Pick<CourseDetail, "title" | "summary" | "introduction" | "lessons"> & {
    coverUrl: string | File
  }
const panel = "rounded-md bg-card"
function OverviewDirectory({ lessons }: { lessons: Lesson[] }) {
  return (
    <ol className="grid px-4 pb-3 md:px-8 md:pb-5">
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
  const scorm = lessons.filter((x) => x.kind === LessonKind.Scorm).length
  const pdf = lessons.filter((x) => x.kind === LessonKind.PDF).length
  const introduction = cleanIntroductionHtml(data.introduction).trim()
  return (
    <div className="grid min-w-0 gap-3 md:gap-5 md:pt-2">
      <section className={cn(panel, "min-w-0 overflow-hidden")}>
        <div className="grid items-start gap-3 p-3 md:grid-cols-[minmax(0,0.85fr)_minmax(0,1.5fr)] md:gap-7 md:p-7 xl:grid-cols-[380px_minmax(0,1fr)] xl:gap-8 xl:p-8">
          {cover ?? <CourseCover source={data.coverUrl} className="w-full" />}
          <div className="flex min-w-0 flex-col gap-3 md:gap-4 md:self-center">
            <div className="flex items-start gap-x-6 gap-y-2 max-md:flex-wrap">
              <h1 className="min-w-0 text-xl leading-7 font-semibold wrap-anywhere max-md:py-1 md:text-2xl md:leading-9">
                {data.title}
              </h1>
              {data.finalExam &&
              data.finalExam.state !== "locked" &&
              !data.completedAt ? (
                <FinalExamAction exam={data.finalExam} />
              ) : (
                <Button
                  className="learner-submit h-9 gap-2 px-3.5"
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
            {data.summary && (
              <p className="text-sm leading-7 wrap-break-word whitespace-pre-line text-muted-foreground">
                {data.summary}
              </p>
            )}
            <dl className="flex flex-wrap gap-x-6 gap-y-3 pt-1 text-sm">
              {!data.standalone && (
                <div className="flex items-center gap-2">
                  <dt className="flex items-center gap-2 text-muted-foreground">
                    <Layers className="size-4" aria-hidden />
                    课程章节
                  </dt>
                  <dd className="font-medium tabular-nums">
                    {lessons.length} 节
                  </dd>
                </div>
              )}
              {!!lessons.length && (
                <div className="flex items-center gap-2">
                  <dt className="flex items-center gap-2 text-muted-foreground">
                    <BookOpen className="size-4" aria-hidden />
                    内容形式
                  </dt>
                  <dd className="font-medium">
                    {[
                      lessons.length > pdf + scorm && "图文",
                      pdf > 0 && "文档",
                      scorm > 0 && "SCORM",
                    ]
                      .filter(Boolean)
                      .join("、")}
                  </dd>
                </div>
              )}
              <div className="flex items-center gap-2">
                <dt className="flex items-center gap-2 text-muted-foreground">
                  <Eye className="size-4" aria-hidden />
                  查看次数
                </dt>
                <dd className="font-medium tabular-nums">
                  {stats.viewCount} 次
                </dd>
              </div>
              <div className="flex items-center gap-2">
                <dt className="flex items-center gap-2 text-muted-foreground">
                  <Users className="size-4" aria-hidden />
                  报名人数
                </dt>
                <dd className="font-medium tabular-nums">
                  {stats.learnerCount} 人
                </dd>
              </div>
            </dl>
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
            {data.enrollmentId && (
              <>
                <ProgressSummary data={data} inlineDuration />
                {data.completedAt && data.courseId && (
                  <CertificateLink source={"course:" + data.courseId} />
                )}
              </>
            )}
          </div>
        </div>
      </section>
      <section className={cn(panel, "min-w-0")}>
        <Tabs
          value={directory && !data.standalone ? "directory" : "introduction"}
          onValueChange={(value) => onDirectoryChange(value === "directory")}
          className="min-w-0 gap-0"
        >
          <div className="flex flex-wrap items-center justify-between gap-x-4 border-b px-4 md:px-8">
            <TabsList
              variant="line"
              activateOnFocus
              aria-label="课程详情"
              className="min-h-11 gap-5 p-0 md:min-h-15 md:gap-8"
            >
              <TabsTrigger
                value="introduction"
                className="min-h-11 rounded-none px-0 text-sm after:bg-(--learner-accent) group-data-horizontal/tabs:after:bottom-0 md:min-h-15 data-active:text-(--learner-accent) dark:data-active:text-(--learner-accent)"
              >
                课程介绍
              </TabsTrigger>
              {!data.standalone && (
                <TabsTrigger
                  value="directory"
                  className="min-h-11 gap-2 rounded-none px-0 text-sm after:bg-(--learner-accent) group-data-horizontal/tabs:after:bottom-0 md:min-h-15 data-active:text-(--learner-accent) dark:data-active:text-(--learner-accent)"
                >
                  课程目录
                  <Badge
                    variant="secondary"
                    className="h-5 min-w-5 px-1.5 tabular-nums"
                  >
                    {lessons.length}
                  </Badge>
                </TabsTrigger>
              )}
            </TabsList>
            <span className="hidden text-xs text-muted-foreground sm:block">
              {[
                lessons.length > pdf + scorm &&
                  `${lessons.length - pdf - scorm} 节图文`,
                pdf > 0 && `${pdf} 节文档`,
                scorm > 0 && !data.standalone && `${scorm} 节 SCORM`,
              ]
                .filter(Boolean)
                .join(" · ")}
            </span>
          </div>
          <TabsContent
            value="introduction"
            className="min-w-0 px-4 py-6 md:px-8 md:py-8"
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
