import { useState } from "react"
import { BookOpen, NotebookText } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { cn } from "@/lib/utils"
import { LessonKind } from "@/src/generated/enums"
import { CourseReader } from "./CourseReader"
import { CourseOverview, type CourseOverviewData } from "./CourseOverview"
import type { CourseStats, Lesson } from "./api"

export type CoursePreviewData = Omit<CourseOverviewData, "lessons"> & {
  lessons: Lesson[]
}

export function CoursePreview({
  course,
  stats,
  headerHost,
  initialReadingId,
  onRead,
}: {
  course: CoursePreviewData
  stats: CourseStats
  headerHost: HTMLElement | null
  initialReadingId?: number
  onRead?: (id: number) => void
}) {
  const [reading, setReading] = useState(initialReadingId !== undefined)
  const [directory, setDirectory] = useState(!!course.finalExam)
  const [lessonId, setLessonId] = useState(initialReadingId)
  const lesson =
    course.lessons.find((lesson) => lesson.id === lessonId) ?? course.lessons[0]
  const pdf = reading && lesson?.kind === LessonKind.PDF
  const destination = reading
    ? "返回课程"
    : course.standalone
      ? "查看课件"
      : "查看章节"
  const Icon = reading ? NotebookText : BookOpen

  function startReading() {
    setReading(true)
    if (lesson) onRead?.(lesson.id)
  }

  return (
    <div className="@container/preview relative isolate flex min-h-0 min-w-0 flex-1 flex-col">
      {reading ? (
        <CourseReader
          standalone={course.standalone}
          embedded
          title={course.title}
          lessons={course.lessons}
          initialLessonId={lessonId}
          onLessonChange={(id) => {
            setLessonId(id)
            onRead?.(id)
          }}
          navigationHost={headerHost}
        />
      ) : (
        <section
          aria-label="课程资料"
          className="portal-layout learner-ui min-h-0 flex-1 overflow-auto overscroll-contain text-foreground"
        >
          <div className="container mx-auto px-3 pt-2 pb-24 [--primary:var(--system-primary)] md:px-4 md:pt-3">
            <CourseOverview
              data={course}
              stats={stats}
              directory={directory}
              onDirectoryChange={setDirectory}
              onStart={startReading}
            />
          </div>
        </section>
      )}
      {lesson && (
        <Tooltip>
          <TooltipTrigger
            aria-label={destination}
            render={
              <Button
                onClick={() => (reading ? setReading(false) : startReading())}
                className={cn(
                  "absolute right-4 bottom-[max(1rem,env(safe-area-inset-bottom))] z-30 size-14 flex-col gap-0.5 rounded-full p-0 shadow-md ring-1 ring-background/70 @3xl/preview:right-6 @3xl/preview:bottom-6",
                  reading &&
                    lesson?.kind === LessonKind.Scorm &&
                    "top-1 bottom-auto size-10 @3xl/preview:bottom-auto",
                  pdf &&
                    "@max-3xl/preview:bottom-[calc(4rem+env(safe-area-inset-bottom))]"
                )}
              />
            }
          >
            <Icon aria-hidden className="size-5" />
            <span className="text-xs leading-none font-medium">
              {reading ? "课程" : course.standalone ? "课件" : "章节"}
            </span>
          </TooltipTrigger>
          <TooltipContent side="left">{destination}</TooltipContent>
        </Tooltip>
      )}
    </div>
  )
}
