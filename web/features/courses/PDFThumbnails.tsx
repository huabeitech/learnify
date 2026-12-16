"use client"

import { useEffect, useRef, useState } from "react"
import { useVirtualizer } from "@tanstack/react-virtual"
import { PanelLeft } from "lucide-react"
import type { PDFDocumentProxy } from "pdfjs-dist"
import { Page } from "react-pdf"

import { Button } from "@/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"

type Props = {
  pdf: PDFDocumentProxy
  page: number
  go: (page: number) => void
}

const previewWidth = 104
const previewHeight = 144
const rowHeight = previewHeight + 40

function Preview({ pdf, number }: { pdf: PDFDocumentProxy; number: number }) {
  const [width, setWidth] = useState(previewWidth)
  const [failed, setFailed] = useState(false)
  if (failed)
    return <span className="text-xs text-muted-foreground">预览不可用</span>
  return (
    <Page
      pdf={pdf}
      pageNumber={number}
      width={width}
      suspense={false}
      devicePixelRatio={Math.min(window.devicePixelRatio, 2)}
      renderAnnotationLayer={false}
      renderTextLayer={false}
      loading={null}
      error={null}
      onLoadSuccess={(page) => {
        const size = page.getViewport({ scale: 1 })
        setWidth(
          Math.min(
            previewWidth,
            Math.max(1, Math.floor((previewHeight * size.width) / size.height))
          )
        )
      }}
      onLoadError={() => setFailed(true)}
      onRenderError={() => setFailed(true)}
      className="pointer-events-none shadow-sm"
    />
  )
}

export function PDFThumbnails({ pdf, page, go }: Props) {
  const viewport = useRef<HTMLElement>(null)
  // eslint-disable-next-line react-hooks/incompatible-library -- the list subscribes to its virtualizer.
  const rows = useVirtualizer({
    count: pdf.numPages,
    getScrollElement: () => viewport.current,
    estimateSize: () => rowHeight,
    overscan: 2,
  })

  useEffect(() => {
    rows.scrollToIndex(page - 1, { align: "auto" })
  }, [page, rows])

  return (
    <nav
      ref={viewport}
      aria-label="PDF 页面缩略图"
      className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-2"
    >
      <ol className="relative" style={{ height: rows.getTotalSize() }}>
        {rows.getVirtualItems().map((row) => {
          const number = row.index + 1
          return (
            <li
              key={row.key}
              data-current={page === number ? "" : undefined}
              className="group absolute inset-x-0 top-0 rounded-md hover:bg-muted data-current:bg-(--nav-selected-bg)"
              style={{
                height: rowHeight - 4,
                transform: `translateY(${row.start}px)`,
              }}
            >
              <div
                aria-hidden
                className="mx-auto mt-2 grid place-items-center overflow-hidden"
                style={{ width: previewWidth + 4, height: previewHeight + 4 }}
              >
                <div className="group-data-current:outline-2 group-data-current:outline-(--nav-selected-text)">
                  <Preview pdf={pdf} number={number} />
                </div>
              </div>
              <button
                type="button"
                aria-current={page === number ? "page" : undefined}
                aria-label={`跳到第 ${number} 页`}
                onClick={() => go(number)}
                className="absolute inset-0 flex items-end justify-center rounded-md pb-1.5 text-xs text-muted-foreground tabular-nums outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset aria-[current=page]:font-medium aria-[current=page]:text-(--nav-selected-text)"
              >
                {number}
              </button>
            </li>
          )
        })}
      </ol>
    </nav>
  )
}

export function PDFThumbnailSheet({
  pdf,
  page,
  go,
  portalContainer,
}: Props & { portalContainer?: React.RefObject<HTMLDivElement | null> }) {
  const [open, setOpen] = useState(false)
  const title = useRef<HTMLHeadingElement>(null)
  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger
        render={
          <Button
            variant="ghost"
            size="icon"
            className="max-md:size-11"
            title="页面缩略图"
            aria-label="页面缩略图"
          />
        }
      >
        <PanelLeft />
      </SheetTrigger>
      <SheetContent
        portalContainer={portalContainer}
        initialFocus={title}
        side="left"
        className="gap-0 pt-11 pb-2 data-[side=left]:w-48"
      >
        <SheetTitle ref={title} tabIndex={-1} className="sr-only">
          页面缩略图
        </SheetTitle>
        <PDFThumbnails
          pdf={pdf}
          page={page}
          go={(number) => {
            go(number)
            setOpen(false)
          }}
        />
      </SheetContent>
    </Sheet>
  )
}
