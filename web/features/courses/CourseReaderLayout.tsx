import { useEffect, useState, type ReactNode, type RefObject } from "react"
import { createPortal } from "react-dom"

import { BrandLogo } from "@/components/brand-logo"
import { cn } from "@/lib/utils"
import "@/features/portal/portal.css"

export function CourseReaderLayout({
  title = "课程学习",
  navigation,
  headerAction,
  headerRef,
  navigationHost,
  scrollRef,
  children,
}: {
  title?: string
  navigation?: ReactNode
  headerAction?: ReactNode
  navigationHost?: HTMLElement | null
  headerRef?: RefObject<HTMLElement | null>
  scrollRef?: RefObject<HTMLDivElement | null>
  children: ReactNode
}) {
  const [compact, setCompact] = useState(false)
  useEffect(() => {
    const viewport = scrollRef?.current
    if (!viewport) return
    // History previews share the dialog width with the version list.
    const observer = new ResizeObserver(([entry]) => {
      setCompact(entry.contentRect.width < 1024)
    })
    observer.observe(viewport)
    return () => observer.disconnect()
  }, [scrollRef])
  return (
    <div
      className={cn(
        "@container/reader",
        scrollRef ? "[container-type:size] relative min-h-0 flex-1" : undefined
      )}
    >
      <div
        ref={scrollRef}
        className={cn(
          scrollRef
            ? "h-full overflow-y-auto overscroll-contain [--course-header-height:0px] [--course-viewport-height:100cqh]"
            : "min-h-dvh [--course-header-height:6rem] [--course-viewport-height:100dvh] md:[--course-header-height:7rem] @3xl/reader:[--course-header-height:4rem]",
          "learner-ui bg-background text-foreground"
        )}
      >
        {scrollRef ? (
          compact && navigationHost && createPortal(navigation, navigationHost)
        ) : (
          <>
            <a href="#course-content" className="portal-skip-link">
              跳到课程内容
            </a>
            <header
              ref={headerRef}
              id="course-reader-header"
              className="sticky top-0 z-30 bg-background shadow-[inset_0_-1px_var(--border)]"
            >
              <div className="flex min-h-12 flex-wrap items-center gap-x-4 px-3 md:min-h-14 md:px-4 @3xl/reader:h-16 @3xl/reader:flex-nowrap @3xl/reader:gap-x-6 @3xl/reader:px-6">
                <div className="flex h-12 shrink-0 items-center md:h-14 @3xl/reader:h-16">
                  <BrandLogo className="max-md:w-28" />
                </div>
                <div className="order-3 flex h-12 min-w-0 basis-full items-center gap-3 border-t md:h-14 @3xl/reader:order-none @3xl/reader:h-auto @3xl/reader:basis-auto @3xl/reader:border-t-0 @3xl/reader:border-l @3xl/reader:pl-6">
                  {navigation && (
                    <div className="shrink-0 @5xl/reader:hidden">
                      {navigation}
                    </div>
                  )}
                  <p
                    className="min-w-0 truncate text-sm font-medium @3xl/reader:text-base"
                    title={title}
                  >
                    {title}
                  </p>
                </div>
                <div className="ml-auto flex h-12 shrink-0 items-center md:h-14 @3xl/reader:h-16 max-[375px]:[&_a>span.truncate]:hidden">
                  {headerAction}
                </div>
              </div>
            </header>
          </>
        )}
        {children}
      </div>
    </div>
  )
}
