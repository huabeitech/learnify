"use client"

import { ScormPlayer } from "./scorm/ScormPlayer"
import { ProgressMeter } from "./LearningProgress"
import { useLearningRefresh } from "@/features/portal/use-learning-refresh"
import { StudyBar } from "./CourseStudy"
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react"
import {
  CheckCircle2,
  Lock,
  Package,
  ArrowUp,
  ChevronDown,
  ChevronLeft,
  FileText,
  List,
  TextAlignStart,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { cn } from "@/lib/utils"
import { LessonKind } from "@/src/generated/enums"
import type { CourseDetail, Lesson, ReadingPosition } from "./api"
import { LessonPreview, type LessonHeading } from "./lesson-preview"
import { CourseReaderLayout } from "./CourseReaderLayout"

function Directory({
  showProgress,
  graduated,
  lessons,
  current,
  select,
}: {
  showProgress: boolean
  graduated: boolean
  lessons: Lesson[]
  current?: number
  select: (id: number) => void
}) {
  const completed = lessons.filter((l) => l.completedAt).length
  const percent = lessons.length
    ? Math.floor((100 * completed) / lessons.length)
    : 0
  return (
    <nav aria-label="课程章节" className="grid gap-1 px-3 pb-5">
      {showProgress && (
        <div className="mx-3 mb-2 grid gap-2 border-b pt-2 pb-4 text-sm">
          <div className="flex items-center justify-between gap-2">
            <span className="font-medium">章节进度</span>
            <span className="text-xs text-muted-foreground tabular-nums">
              {completed}/{lessons.length} 章 · {percent}%
            </span>
          </div>
          <ProgressMeter value={percent} complete={graduated} />
        </div>
      )}
      {lessons.map((lesson, index) => {
        const active = current === lesson.id
        return (
          <button
            key={lesson.id}
            disabled={lesson.locked}
            aria-label={
              lesson.title +
              (lesson.locked
                ? "，未解锁"
                : lesson.completedAt
                  ? "，已完成"
                  : "")
            }
            aria-current={active ? "page" : undefined}
            className={cn(
              "flex min-h-11 w-full items-start gap-3 rounded-md px-3 py-3 text-left text-sm transition-colors outline-none hover:bg-muted/60 focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-65 disabled:hover:bg-transparent",
              active
                ? "bg-(--nav-selected-bg) font-medium text-(--nav-selected-text)"
                : "text-muted-foreground hover:text-foreground"
            )}
            onClick={() => select(lesson.id)}
          >
            <span
              aria-hidden
              className="flex h-5 w-5 shrink-0 items-center justify-center text-xs tabular-nums"
            >
              {lesson.locked ? (
                <Lock className="size-4" />
              ) : lesson.completedAt ? (
                <CheckCircle2 className="size-4 text-success" />
              ) : (
                String(index + 1).padStart(2, "0")
              )}
            </span>
            <span className="min-w-0 flex-1 leading-5 break-words">
              {lesson.title}
            </span>
            {lesson.kind === LessonKind.Scorm && (
              <Package
                className="mt-0.5 size-3.5 shrink-0"
                aria-label="SCORM 课件"
              />
            )}
            {lesson.kind === LessonKind.PDF && (
              <FileText
                aria-label="文档章节"
                className="mt-0.5 size-3.5 shrink-0"
              />
            )}
          </button>
        )
      })}
    </nav>
  )
}

function ChapterContents({
  items,
  active,
  onSelect,
  touch = false,
}: {
  items: LessonHeading[]
  active: string
  onSelect: (item: LessonHeading) => void
  touch?: boolean
}) {
  const navigation = useRef<HTMLElement>(null)
  useEffect(() => {
    const viewport = navigation.current?.closest<HTMLElement>(
      '[data-slot="scroll-area-viewport"]'
    )
    const selected = navigation.current?.querySelector<HTMLButtonElement>(
      '[aria-current="location"]'
    )
    if (!viewport || !selected) return
    const bounds = viewport.getBoundingClientRect()
    const item = selected.getBoundingClientRect()
    if (
      !bounds.height ||
      (item.top >= bounds.top && item.bottom <= bounds.bottom)
    )
      return
    // Scroll only the TOC viewport; scrollIntoView would also move the lesson.
    viewport.closest("[data-user-scroll]")?.removeAttribute("data-user-scroll")
    viewport.scrollBy({
      top: item.top - bounds.top - (bounds.height - item.height) / 2,
      behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
        ? "instant"
        : "smooth",
    })
  }, [active])
  return (
    <nav ref={navigation} aria-label="本章标题" className="grid border-l">
      {items.map((item) => (
        <button
          key={item.id}
          aria-current={active === item.id ? "location" : undefined}
          onClick={() => onSelect(item)}
          className={cn(
            "-ml-px border-l-2 border-transparent py-2 pr-1 pl-4 text-left text-xs leading-5 break-words text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
            touch && "min-h-11 text-sm",
            item.level === 3 && "pl-7",
            active === item.id &&
              "border-(--learner-accent) font-medium text-(--learner-accent)"
          )}
        >
          {item.title}
        </button>
      ))}
    </nav>
  )
}

export function CourseReader({
  title,
  standalone = false,
  lessons: initial,
  studyPath,
  reload,
  rules,
  pdfUrl,
  headerAction,
  embedded = false,
  navigationHost,
  initialLessonId,
  onLessonChange,
}: {
  title: string
  standalone?: boolean
  lessons: Lesson[]
  pdfUrl?: (id: number) => string
  headerAction?: ReactNode
  embedded?: boolean
  navigationHost?: HTMLElement | null
  initialLessonId?: number
  onLessonChange?: (id: number) => void
  reload?: () => void
  studyPath?: string
  rules?: CourseDetail
}) {
  const [refresh, setRefresh] = useState<{
    base?: CourseDetail
    data: CourseDetail
  }>()
  const refreshStudy = useCallback(
    (data: CourseDetail) => setRefresh({ base: rules, data }),
    [rules]
  )
  const updated = refresh?.base === rules ? refresh?.data : undefined
  const chapters = updated?.lessons ?? initial
  const settings = updated ?? rules
  const exam = settings?.finalExam
  useLearningRefresh(
    reload,
    exam && exam.state !== "locked" ? "/exams/" + exam.id : undefined
  )
  const solo = standalone || settings?.standalone
  const [ready, setReady] = useState<number>()
  const viewportRef = useRef<HTMLDivElement>(null)
  const header = useRef<HTMLElement>(null)
  const [id, setId] = useState(() => {
    const last = chapters.find((l) => l.id === initialLessonId)
    return studyPath
      ? (
          (last && !last.completedAt && !last.locked
            ? last
            : (chapters.find((l) => !l.completedAt && !l.locked) ?? last)) ??
          chapters[0]
        )?.id
      : (initialLessonId ?? chapters[0]?.id)
  })
  const [positions, setPositions] = useState<Record<number, ReadingPosition>>(
    {}
  )
  const [open, setOpen] = useState(false)
  const heading = useRef<HTMLHeadingElement>(null)
  const contentFrame = useRef<HTMLIFrameElement>(null)
  const [outline, setOutline] = useState<LessonHeading[]>([])
  const [activeHeading, setActiveHeading] = useState("")
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false)
  const [showBackToTop, setShowBackToTop] = useState(false)
  const lesson = chapters.find((chapter) => chapter.id === id)
  function contentTop() {
    return (
      header.current?.getBoundingClientRect().bottom ??
      viewportRef.current?.getBoundingClientRect().top ??
      0
    )
  }
  useEffect(() => {
    heading.current?.focus({ preventScroll: true })
  }, [id])
  useEffect(() => {
    const viewport = viewportRef.current ?? document.documentElement
    const scrollTarget = viewportRef.current ?? window
    let animation = 0
    const update = () => {
      cancelAnimationFrame(animation)
      animation = requestAnimationFrame(() => {
        setShowBackToTop(viewport.scrollTop > 160)
        const frame = contentFrame.current
        if (!frame || !outline.length) return
        const frameTop = frame.getBoundingClientRect().top
        const offset = contentTop() + 40
        let current = outline[0].id
        for (const item of outline) {
          const target = frame.contentDocument?.getElementById(item.id)
          if (target && frameTop + target.getBoundingClientRect().top <= offset)
            current = item.id
        }
        if (
          viewport.scrollTop > 0 &&
          viewport.clientHeight + viewport.scrollTop >=
            viewport.scrollHeight - 2
        )
          current = outline[outline.length - 1].id
        setActiveHeading(current)
      })
    }
    const frame = contentFrame.current
    const observer = new ResizeObserver(update)
    if (frame) observer.observe(frame)
    update()
    scrollTarget.addEventListener("scroll", update, { passive: true })
    window.addEventListener("resize", update)
    return () => {
      observer.disconnect()
      cancelAnimationFrame(animation)
      scrollTarget.removeEventListener("scroll", update)
      window.removeEventListener("resize", update)
    }
  }, [outline])
  const flush = useRef<(() => Promise<boolean>) | null>(null)
  const go = useCallback(
    async (next: number) => {
      if (flush.current && !(await flush.current())) return
      setOpen(false)
      if (next === id) return
      setReady(undefined)
      setId(next)
      onLessonChange?.(next)
      setOutline([])
      setActiveHeading("")
      const viewport = viewportRef.current ?? document.documentElement
      viewport.scrollTo({ top: 0 })
    },
    [id, onLessonChange]
  )
  if (!lesson)
    return (
      <CourseReaderLayout
        title={title}
        headerRef={header}
        scrollRef={embedded ? viewportRef : undefined}
        headerAction={headerAction}
      >
        <main id="course-content" tabIndex={-1} className="p-6 outline-none">
          暂无可学习章节
        </main>
      </CourseReaderLayout>
    )
  const ViewerIcon = lesson.kind === LessonKind.Scorm ? Package : FileText
  const usesViewer = lesson.kind !== LessonKind.Text
  const directory = (
    <Directory
      showProgress={!!studyPath}
      graduated={!!settings?.completedAt}
      lessons={chapters}
      current={id}
      select={go}
    />
  )
  function scrollToHeading(item: LessonHeading) {
    const frame = contentFrame.current
    const target = frame?.contentDocument?.getElementById(item.id)
    if (!frame || !target) return
    const viewport = viewportRef.current ?? document.documentElement
    viewport.scrollTo({
      top:
        viewport.scrollTop +
        frame.getBoundingClientRect().top +
        target.getBoundingClientRect().top -
        (contentTop() + 32),
      behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
        ? "instant"
        : "smooth",
    })
    target.focus({ preventScroll: true })
  }
  const directoryNavigation = (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger
        render={
          <Button
            variant="outline"
            className="learner-action shrink-0 md:min-h-11"
          />
        }
      >
        <List data-icon="inline-start" aria-hidden />
        目录
      </SheetTrigger>
      <SheetContent
        side="left"
        forceOverlay
        className="w-[min(340px,90vw)] gap-0 [&_[data-slot=sheet-close]]:min-h-11 [&_[data-slot=sheet-close]]:min-w-11"
      >
        <SheetHeader>
          <SheetTitle>课程目录</SheetTitle>
          {!embedded && (
            <p className="pt-2 pr-8 text-sm leading-6 break-words">{title}</p>
          )}
        </SheetHeader>
        <ScrollArea className="min-h-0 flex-1">{directory}</ScrollArea>
      </SheetContent>
    </Sheet>
  )
  return (
    <CourseReaderLayout
      title={title}
      headerRef={header}
      scrollRef={embedded ? viewportRef : undefined}
      headerAction={headerAction}
      navigation={solo ? null : directoryNavigation}
      navigationHost={navigationHost}
    >
      <div
        className={cn(
          "grid min-w-0 items-start motion-safe:transition-[grid-template-columns] motion-safe:duration-200 motion-safe:ease-in-out",
          solo
            ? "grid-cols-1"
            : sidebarCollapsed
              ? "@5xl/reader:grid-cols-[0px_minmax(0,1fr)]"
              : "@5xl/reader:grid-cols-[320px_minmax(0,1fr)]"
        )}
      >
        {!solo && (
          <div className="sticky top-(--course-header-height) z-10 hidden h-[calc(var(--course-viewport-height)-var(--course-header-height))] min-w-0 @5xl/reader:block">
            <aside
              id="course-chapters"
              aria-label="课程目录"
              inert={sidebarCollapsed}
              className="relative h-full overflow-clip"
            >
              <div className="absolute inset-y-0 right-0 flex w-[320px] flex-col border-r bg-muted/20 pt-4">
                <ScrollArea className="min-h-0 flex-1">{directory}</ScrollArea>
              </div>
            </aside>
            <Button
              variant="outline"
              size="icon"
              className={cn(
                "absolute top-5 left-full size-8 rounded-full shadow-sm transition-transform duration-200 ease-in-out motion-reduce:transition-none",
                !sidebarCollapsed && "-translate-x-1/2"
              )}
              aria-label={sidebarCollapsed ? "展开课程章节" : "收起课程章节"}
              title={sidebarCollapsed ? "展开课程章节" : "收起课程章节"}
              aria-expanded={!sidebarCollapsed}
              aria-controls="course-chapters"
              onClick={() => setSidebarCollapsed((value) => !value)}
            >
              <ChevronLeft
                aria-hidden
                className={cn(sidebarCollapsed && "rotate-180")}
              />
            </Button>
          </div>
        )}
        <main
          id="course-content"
          tabIndex={-1}
          className="min-w-0 outline-none"
        >
          <div
            className={cn(
              "mx-auto grid min-w-0 items-start",
              !usesViewer &&
                "max-w-[1184px] @7xl/reader:grid-cols-[minmax(0,1fr)_208px]"
            )}
          >
            <article
              className={cn(
                "mx-auto w-full min-w-0",
                usesViewer
                  ? "flex h-[calc(var(--course-viewport-height)-var(--course-header-height))] flex-col"
                  : "max-w-[52rem] px-4 pt-5 pb-8 md:px-5 md:pt-8 md:pb-12 @3xl/reader:px-10 @3xl/reader:pt-12 @3xl/reader:pb-16 @7xl/reader:px-12"
              )}
            >
              {(!solo || embedded) && (
                <header
                  className={cn(
                    usesViewer
                      ? "flex shrink-0 items-center gap-3 border-b px-4 py-3 @5xl/reader:px-10"
                      : "mb-5 md:mb-8",
                    embedded &&
                      lesson.kind === LessonKind.Scorm &&
                      "pr-16 @5xl/reader:pr-16"
                  )}
                >
                  {usesViewer && (
                    <ViewerIcon
                      aria-hidden
                      className="size-5 shrink-0 text-muted-foreground"
                    />
                  )}
                  <h1
                    ref={heading}
                    tabIndex={-1}
                    className={cn(
                      "font-semibold tracking-tight outline-none",
                      usesViewer
                        ? "truncate text-base"
                        : "text-xl leading-snug text-balance break-words md:text-2xl @3xl/reader:text-[28px]"
                    )}
                    title={usesViewer ? lesson.title : undefined}
                  >
                    {lesson.title}
                  </h1>
                </header>
              )}
              {!usesViewer && outline.length > 0 && (
                <Collapsible
                  key={`toc-${id}`}
                  className="mb-7 border-y py-2 @7xl/reader:hidden"
                >
                  <CollapsibleTrigger
                    render={
                      <Button
                        variant="ghost"
                        className="group learner-action w-full justify-start md:min-h-11"
                      />
                    }
                  >
                    <TextAlignStart data-icon="inline-start" aria-hidden />
                    本章内容
                    <ChevronDown
                      data-icon="inline-end"
                      aria-hidden
                      className="ml-auto transition-transform group-aria-expanded:rotate-180"
                    />
                  </CollapsibleTrigger>
                  <CollapsibleContent className="px-3 pt-2 pb-3">
                    <ChapterContents
                      items={outline}
                      active={activeHeading}
                      onSelect={scrollToHeading}
                      touch
                    />
                  </CollapsibleContent>
                </Collapsible>
              )}
              {lesson.kind === LessonKind.Scorm ? (
                <ScormPlayer
                  key={`scorm-${id}`}
                  path={studyPath}
                  lesson={lesson}
                  onRefresh={refreshStudy}
                  onReady={setReady}
                  flush={flush}
                />
              ) : (
                <LessonPreview
                  key={`lesson-${id}`}
                  lesson={lesson}
                  onOpen={studyPath ? setReady : undefined}
                  pdfUrl={pdfUrl?.(lesson.id)}
                  position={positions[lesson.id] ?? lesson.position}
                  onPosition={(next) =>
                    setPositions((old) => ({ ...old, [lesson.id]: next }))
                  }
                  reading
                  frameRef={contentFrame}
                  onOutlineChange={setOutline}
                />
              )}
              {studyPath && (
                <StudyBar
                  finalExam={settings?.finalExam}
                  key={lesson.id}
                  path={studyPath}
                  lesson={lesson}
                  ready={ready === lesson.id}
                  required={
                    lesson.kind !== LessonKind.Scorm &&
                    settings?.completionMode === "duration"
                      ? (lesson.requiredSeconds ??
                        settings.defaultRequiredSeconds)
                      : undefined
                  }
                  next={
                    chapters.find(
                      (l) => l.id !== lesson.id && !l.completedAt && !l.locked
                    )?.id ??
                    chapters.find((l) => l.id !== lesson.id && !l.completedAt)
                      ?.id
                  }
                  onRefresh={refreshStudy}
                  onGo={go}
                />
              )}
            </article>
            {!usesViewer && outline.length > 0 && (
              <aside
                aria-label="本章导航"
                className="sticky top-[calc(var(--course-header-height)+2rem)] hidden h-[calc(var(--course-viewport-height)-var(--course-header-height)-8rem)] min-w-0 flex-col pt-1 pr-6 @7xl/reader:flex"
              >
                <h2 className="mb-4 flex shrink-0 items-center gap-2 text-xs font-medium">
                  <TextAlignStart className="size-3.5" aria-hidden />
                  本章内容
                </h2>
                <ScrollArea
                  className="course-outline-scroll min-h-0 flex-1 overflow-hidden"
                  onWheelCapture={(event) => {
                    event.currentTarget.dataset.userScroll = ""
                  }}
                  onTouchMoveCapture={(event) => {
                    event.currentTarget.dataset.userScroll = ""
                  }}
                >
                  <ChapterContents
                    items={outline}
                    active={activeHeading}
                    onSelect={scrollToHeading}
                  />
                </ScrollArea>
              </aside>
            )}
          </div>
        </main>
      </div>
      <Button
        size="icon"
        aria-label="回到顶部"
        inert={!showBackToTop}
        title="回到顶部"
        className={cn(
          embedded
            ? "absolute bottom-[calc(5rem+env(safe-area-inset-bottom))] @3xl/reader:bottom-[5.5rem]"
            : "fixed bottom-[max(1rem,env(safe-area-inset-bottom))] @3xl/reader:bottom-6",
          "right-4 z-20 size-11 rounded-full shadow-sm transition-[opacity,translate] duration-150 ease-out motion-reduce:transition-none @3xl/reader:right-6",
          showBackToTop
            ? "translate-y-0 opacity-100"
            : "translate-y-1 opacity-0"
        )}
        onClick={() => {
          const viewport = viewportRef.current ?? document.documentElement
          viewport.scrollTo({
            top: 0,
            behavior: window.matchMedia("(prefers-reduced-motion: reduce)")
              .matches
              ? "instant"
              : "smooth",
          })
          heading.current?.focus({ preventScroll: true })
        }}
      >
        <ArrowUp className="size-5" aria-hidden />
      </Button>
    </CourseReaderLayout>
  )
}
