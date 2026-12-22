"use client"

import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from "react"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import { chunkSize, openPDF } from "./pdf-range"
import { ApiError, request, errorMessage } from "@/api/client"
import type { ReadingPosition } from "./api"
import {
  Ellipsis,
  Maximize,
  Minimize,
  PanelLeft,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
} from "lucide-react"
import type { PDFDocumentProxy } from "pdfjs-dist"
import { Document, Page, pdfjs } from "react-pdf"
import "react-pdf/dist/Page/TextLayer.css"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { CoursePDFLoading } from "./CoursePDFLoading"
import { PDFBookmarks } from "./PDFBookmarks"
import { PDFThumbnails, PDFThumbnailSheet } from "./PDFThumbnails"
import { useIsMobile } from "@/hooks/use-mobile"

pdfjs.GlobalWorkerOptions.workerSrc = new URL(
  "pdfjs-dist/build/pdf.worker.min.mjs",
  import.meta.url
).toString()

const assets = `/pdfjs/${pdfjs.version}/`
const options = {
  disableAutoFetch: true,
  disableStream: true,
  rangeChunkSize: chunkSize,
  cMapUrl: assets + "cmaps/",
  iccUrl: assets + "iccs/",
  standardFontDataUrl: assets + "standard_fonts/",
  wasmUrl: assets + "wasm/",
}

type Zoom = "auto" | "fit" | "1" | "1.25" | "1.5" | "2"

function PDFPage({
  number,
  availableWidth,
  zoom,
  retry,
}: {
  number: number
  availableWidth: number
  zoom: Zoom
  retry: () => void
}) {
  const slot = useRef<HTMLDivElement>(null)
  const [nearby, setNearby] = useState(false)
  const [dimensions, setDimensions] = useState({ width: 595, height: 842 })
  const [renderFailed, setRenderFailed] = useState(false)
  const [hasRendered, setHasRendered] = useState(false)
  const width = Math.floor(
    zoom === "auto"
      ? Math.min(availableWidth, 816)
      : zoom === "fit"
        ? availableWidth
        : dimensions.width * (96 / 72) * Number(zoom)
  )
  useEffect(() => {
    const element = slot.current
    if (!element) return
    const settings = {
      root: element.closest("[data-pdf-viewport]"),
      rootMargin: "800px 0px",
      scrollMargin: "800px 0px",
    }
    const observer = new IntersectionObserver(
      ([entry]) => setNearby(entry.isIntersecting),
      settings
    )
    observer.observe(element)
    return () => observer.disconnect()
  }, [])
  return (
    <div
      ref={slot}
      role="group"
      aria-label={`第 ${number} 页`}
      className="relative mx-auto overflow-hidden bg-white shadow-[0_2px_8px_#00000012,0_1px_2px_#0000000d]"
      style={{ width, aspectRatio: dimensions.width / dimensions.height }}
    >
      {renderFailed ? (
        <div className="bg-background">
          <ReadError error="此页无法显示。" retry={retry} />
        </div>
      ) : (
        <>
          {number === 1 && !hasRendered && (
            <div className="absolute inset-x-0 top-0 z-10 bg-background">
              <CoursePDFLoading />
            </div>
          )}
          {nearby && width > 0 && (
            <Page
              pageNumber={number}
              width={width}
              devicePixelRatio={Math.min(window.devicePixelRatio, 2)}
              renderAnnotationLayer={false}
              onLoadError={() => setRenderFailed(true)}
              onRenderError={() => setRenderFailed(true)}
              onRenderSuccess={
                number === 1 ? () => setHasRendered(true) : undefined
              }
              onLoadSuccess={(page) => {
                const { width, height } = page.getViewport({ scale: 1 })
                setDimensions({ width, height })
              }}
              loading={null}
              error={null}
            />
          )}
        </>
      )}
    </div>
  )
}

export default function CoursePDFReader({
  url,
  retry,
  download,
  focusPage,
  position,
  positionURL,
  attachmentId,
  onPosition,
  onLoaded,
}: {
  url: string
  retry: () => void
  download?: ReactNode
  focusPage?: number
  position?: ReadingPosition
  onPosition?: (next: ReadingPosition) => void
  onLoaded?: () => void
  positionURL?: string
  attachmentId?: number
}) {
  const reading = Boolean(download)
  const [file, setFile] = useState<Awaited<ReturnType<typeof openPDF>>>()
  const [failure, setFailure] = useState<{ message: string; stale: boolean }>()
  useEffect(() => {
    if (!reading) return
    const controller = new AbortController()
    const fail = (error: unknown) => {
      if (controller.signal.aborted) return
      setFailure({
        message: errorMessage(error, "文档加载失败，请重试"),
        stale:
          error instanceof ApiError && [404, 412].includes(error.status ?? 0),
      })
      controller.abort()
    }
    void openPDF(url, controller, fail)
      .then((data) => {
        if (!controller.signal.aborted) setFile(data)
      })
      .catch(fail)
    return () => controller.abort()
  }, [url, reading])
  const compact = useIsMobile(1023)
  const viewport = useRef<HTMLDivElement>(null)
  const pages = useRef<HTMLDivElement>(null)
  const [availableWidth, setAvailableWidth] = useState(0)
  const [pdf, setPdf] = useState<PDFDocumentProxy>()
  const [page, setPage] = useState(position?.page ?? 1)
  const root = useRef<HTMLDivElement>(null)
  const [more, setMore] = useState(false)
  const [collapsed, setCollapsed] = useState(false)
  const [fullscreen, setFullscreen] = useState(false)
  useEffect(() => {
    const element = root.current
    function change() {
      setFullscreen(document.fullscreenElement === element)
    }
    function escape(event: KeyboardEvent) {
      if (
        event.key === "Escape" &&
        !document.fullscreenElement &&
        !event.defaultPrevented
      )
        setFullscreen(false)
    }
    document.addEventListener("fullscreenchange", change)
    window.addEventListener("keydown", escape)
    return () => {
      document.removeEventListener("fullscreenchange", change)
      window.removeEventListener("keydown", escape)
    }
  }, [])
  async function toggleFullscreen() {
    setMore(false)
    if (fullscreen) {
      if (document.fullscreenElement === root.current)
        await document.exitFullscreen()
      setFullscreen(false)
    } else {
      try {
        await root.current!.requestFullscreen()
      } catch {
        setFullscreen(true)
      }
    }
  }
  const fullLabel = fullscreen ? "退出全屏" : "全屏阅读"
  const thumbnailLabel = collapsed ? "展开页面缩略图" : "收起页面缩略图"
  const [draftPage, setDraftPage] = useState<string | null>(null)
  const [zoom, setZoom] = useState<Zoom>(reading ? "auto" : "fit")
  const [locked, setLocked] = useState(false)
  const anchor = useRef({
    page: position?.page ?? 1,
    fraction: position?.offset ?? 0,
  })
  const pending = useRef(false)
  const onSave = useRef(onPosition)
  useLayoutEffect(() => {
    onSave.current = onPosition
  })
  useEffect(() => {
    if (!pdf || !positionURL || !attachmentId) return
    const flush = () => {
      if (!pending.current) return
      pending.current = false
      const next = {
        attachmentId,
        page: anchor.current.page,
        offset: Math.min(1, anchor.current.fraction),
      }
      onSave.current?.(next)
      void request(positionURL, {
        method: "PUT",
        keepalive: true,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(next),
      }).catch(() => {
        pending.current = true
      })
    }
    const timer = window.setInterval(flush, 3000)
    window.addEventListener("pagehide", flush)
    return () => {
      clearInterval(timer)
      window.removeEventListener("pagehide", flush)
      flush()
    }
  }, [pdf, positionURL, attachmentId])

  useLayoutEffect(() => {
    if (focusPage && pdf && availableWidth > 0)
      pages.current?.children[focusPage - 1]?.scrollIntoView({ block: "start" })
  }, [focusPage, pdf, availableWidth])

  useEffect(() => {
    const element = viewport.current
    if (!element) return
    const observer = new ResizeObserver(([entry]) =>
      setAvailableWidth(Math.floor(entry.contentRect.width))
    )
    observer.observe(element)
    return () => observer.disconnect()
  }, [])

  function go(number: number) {
    const sheet = pages.current?.children[number - 1]
    const view = viewport.current
    if (!sheet || !view) return
    const top =
      sheet.getBoundingClientRect().top - view.getBoundingClientRect().top
    view.scrollTop += top - parseFloat(getComputedStyle(view).paddingTop)
    anchor.current = { page: number, fraction: 0 }
    pending.current = true
    setPage(number)
  }

  function trackPage() {
    const sheets = pages.current?.children
    const view = viewport.current
    if (!sheets?.length || !view) return
    const top = view.getBoundingClientRect().top
    const line = top + Math.min(80, view.clientHeight / 4)
    let low = 0,
      high = sheets.length - 1
    while (low < high) {
      const mid = Math.ceil((low + high) / 2)
      if (sheets[mid].getBoundingClientRect().top <= line) low = mid
      else high = mid - 1
    }
    const atEnd =
      view.scrollTop > 0 &&
      view.scrollTop + view.clientHeight >= view.scrollHeight - 2
    const current = atEnd ? sheets.length - 1 : low
    const rect = sheets[current].getBoundingClientRect()
    anchor.current = {
      page: current + 1,
      fraction: Math.max(0, top - rect.top) / Math.max(1, rect.height),
    }
    pending.current = true
    setPage(current + 1)
  }

  // Keep the same passage in view when zoom or the chapter sidebar changes width.
  useLayoutEffect(() => {
    const view = viewport.current
    const sheet = pages.current?.children[anchor.current.page - 1]
    if (
      !reading ||
      !view ||
      !sheet ||
      (anchor.current.page === 1 && anchor.current.fraction <= 0)
    )
      return
    const rect = sheet.getBoundingClientRect()
    view.scrollTop +=
      rect.top -
      view.getBoundingClientRect().top +
      rect.height * anchor.current.fraction
  }, [availableWidth, reading, zoom, pdf])

  function submitPage() {
    const value = Number(draftPage)
    if (pdf && draftPage?.trim() && Number.isInteger(value))
      go(Math.max(1, Math.min(pdf.numPages, value)))
    setDraftPage(null)
  }

  if (failure?.stale && positionURL)
    return (
      <div role="alert" className="grid justify-items-center gap-3 p-6">
        课程内容已更新，请刷新目录查看最新章节。
        <Button onClick={() => window.location.reload()}>刷新目录</Button>
      </div>
    )
  if (failure) return <ReadError error={failure.message} retry={retry} />
  const narrow = availableWidth < 440
  const small = availableWidth < 340
  const zoomControl = (
    <label className="relative flex shrink-0 items-center">
      <select
        aria-label="PDF 缩放"
        value={zoom}
        onChange={(e) => setZoom(e.target.value as Zoom)}
        className="h-8 cursor-pointer appearance-none rounded-md bg-transparent pr-6 pl-2 text-sm hover:bg-muted focus-visible:outline-ring max-md:h-11"
      >
        <option value="auto">自动</option>
        <option value="fit">适宽</option>
        <option value="1">100%</option>
        <option value="1.25">125%</option>
        <option value="1.5">150%</option>
        <option value="2">200%</option>
      </select>
      <ChevronDown
        aria-hidden
        className="pointer-events-none absolute right-1.5 size-3.5 text-muted-foreground"
      />
    </label>
  )
  const fullButton = (
    <Button
      variant="ghost"
      size="icon"
      className="max-md:size-11"
      title={fullLabel}
      aria-label={fullLabel}
      onClick={toggleFullscreen}
    >
      {fullscreen ? <Minimize /> : <Maximize />}
    </Button>
  )
  return (
    <div
      ref={root}
      className={
        reading
          ? fullscreen
            ? "fixed inset-0 z-40 flex bg-background"
            : "flex min-h-0 flex-1"
          : undefined
      }
    >
      {reading && pdf && !compact && !collapsed && !fullscreen && (
        <aside
          aria-label="页面预览"
          className="flex w-36 shrink-0 flex-col border-r bg-background py-2 xl:w-40"
        >
          <PDFThumbnails pdf={pdf} page={page} go={go} />
        </aside>
      )}
      <div
        className={
          reading
            ? "relative flex min-h-0 min-w-0 flex-1 flex-col bg-muted"
            : "min-w-0 bg-muted"
        }
      >
        <div
          ref={viewport}
          data-pdf-viewport={reading ? "" : undefined}
          role={reading ? "region" : undefined}
          aria-label={reading ? "PDF 正文" : undefined}
          tabIndex={reading ? 0 : undefined}
          onScroll={reading ? trackPage : undefined}
          className={
            reading
              ? "min-h-0 flex-1 overflow-auto overscroll-contain px-2 pt-3 pb-3 outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset sm:px-6 sm:pt-6 sm:pb-24"
              : "p-3 md:p-5"
          }
        >
          {locked ? (
            <p
              role="alert"
              className="p-4 text-center text-sm text-muted-foreground"
            >
              此 PDF 需要密码。请下载原文件后打开。
            </p>
          ) : (
            <Document
              file={reading ? (file ?? null) : url}
              noData={<CoursePDFLoading />}
              options={options}
              suspense={false}
              onLoadSuccess={(doc) => {
                if (anchor.current.page > doc.numPages) {
                  anchor.current = { page: 1, fraction: 0 }
                  setPage(1)
                }
                pending.current = true
                setPdf(doc)
                onLoaded?.()
              }}
              onPassword={() => setLocked(true)}
              loading={<CoursePDFLoading />}
              error={
                <ReadError
                  error="无法读取 PDF，请重试或下载原文件。"
                  retry={retry}
                />
              }
            >
              <div ref={pages} className="grid w-max min-w-full gap-3 sm:gap-5">
                {availableWidth > 0 &&
                  Array.from({ length: pdf?.numPages ?? 0 }, (_, i) => (
                    <PDFPage
                      key={i}
                      number={i + 1}
                      availableWidth={availableWidth}
                      zoom={zoom}
                      retry={retry}
                    />
                  ))}
              </div>
            </Document>
          )}
        </div>
        {reading && (
          <div
            role="group"
            aria-label="PDF 阅读工具"
            className="z-10 flex shrink-0 items-center justify-center gap-0.5 bg-background px-1 text-sm max-[390px]:gap-0 max-sm:border-t max-sm:pb-[env(safe-area-inset-bottom)] sm:absolute sm:bottom-5 sm:left-1/2 sm:-translate-x-1/2 sm:gap-1 sm:rounded-md sm:py-0.5 sm:shadow-[0_3px_18px_#00000024] sm:ring-1 sm:ring-foreground/10"
          >
            {pdf && (
              <>
                {compact || fullscreen ? (
                  <PDFThumbnailSheet
                    portalContainer={fullscreen ? root : undefined}
                    pdf={pdf}
                    page={page}
                    go={go}
                  />
                ) : (
                  <Button
                    variant="ghost"
                    size="icon"
                    title={thumbnailLabel}
                    aria-label={thumbnailLabel}
                    aria-expanded={!collapsed}
                    onClick={() => setCollapsed(!collapsed)}
                  >
                    <PanelLeft />
                  </Button>
                )}
                <PDFBookmarks
                  portalContainer={fullscreen ? root : undefined}
                  pdf={pdf}
                  go={go}
                />
                <Button
                  variant="ghost"
                  size="icon"
                  className="max-md:size-11"
                  title="上一页"
                  aria-label="PDF 上一页"
                  disabled={page <= 1}
                  onClick={() => go(page - 1)}
                >
                  <ChevronLeft />
                </Button>
                <Input
                  aria-label="PDF 页码"
                  inputMode="numeric"
                  autoComplete="off"
                  className="h-7 w-10 shrink-0 px-1 text-center text-sm tabular-nums max-md:size-11"
                  value={draftPage ?? page}
                  onFocus={(event) => event.currentTarget.select()}
                  onChange={(event) => setDraftPage(event.target.value)}
                  onBlur={submitPage}
                  onKeyDown={(event) => {
                    if (event.key === "Enter") event.currentTarget.blur()
                    if (event.key === "Escape") {
                      setDraftPage(null)
                      event.currentTarget.select()
                    }
                  }}
                />
                <span className="pr-1 text-xs whitespace-nowrap text-muted-foreground tabular-nums">
                  / {pdf.numPages}
                </span>
                <Button
                  variant="ghost"
                  size="icon"
                  className="max-md:size-11"
                  title="下一页"
                  aria-label="PDF 下一页"
                  disabled={page >= pdf.numPages}
                  onClick={() => go(page + 1)}
                >
                  <ChevronRight />
                </Button>
              </>
            )}
            {pdf && narrow ? (
              <Popover open={more} onOpenChange={setMore}>
                <PopoverTrigger
                  render={
                    <Button
                      variant="ghost"
                      size="icon"
                      className="size-11"
                      aria-label="更多阅读工具"
                    />
                  }
                >
                  <Ellipsis />
                </PopoverTrigger>
                <PopoverContent
                  portalContainer={fullscreen ? root : undefined}
                  side="top"
                  align="end"
                  className="flex w-auto flex-row items-center gap-1 p-1"
                >
                  {zoomControl}
                  {small && fullButton}
                  {download}
                </PopoverContent>
              </Popover>
            ) : (
              pdf && zoomControl
            )}
            {pdf && !small && fullButton}
            {(!pdf || !narrow) && download}
          </div>
        )}
      </div>
    </div>
  )
}
