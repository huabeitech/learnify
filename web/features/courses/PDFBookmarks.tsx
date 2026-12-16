"use client"

import { useEffect, useState } from "react"
import type { PDFDocumentProxy } from "pdfjs-dist"
import { ListTree } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Popover,
  PopoverContent,
  PopoverTitle,
  PopoverTrigger,
} from "@/components/ui/popover"

type Outline = Awaited<ReturnType<PDFDocumentProxy["getOutline"]>>

export function PDFBookmarks({
  pdf,
  go,
  portalContainer,
}: {
  pdf: PDFDocumentProxy
  go: (page: number) => void
  portalContainer?: React.RefObject<HTMLDivElement | null>
}) {
  const [items, setItems] = useState<Outline>([])
  const [open, setOpen] = useState(false)
  const [error, setError] = useState(false)
  useEffect(() => {
    let active = true
    pdf
      .getOutline()
      .then((result) => {
        if (active && result) setItems(result)
      })
      .catch(() => {})
    return () => {
      active = false
    }
  }, [pdf])
  if (!items.length) return null

  async function select(dest: Outline[number]["dest"]) {
    try {
      const target =
        typeof dest === "string" ? await pdf.getDestination(dest) : dest
      if (!target) throw new Error()
      const ref = target[0]
      const pageIndex =
        typeof ref === "number" ? ref : await pdf.getPageIndex(ref)
      if (
        !Number.isInteger(pageIndex) ||
        pageIndex < 0 ||
        pageIndex >= pdf.numPages
      )
        throw new Error()
      go(pageIndex + 1)
      setOpen(false)
    } catch {
      setError(true)
    }
  }

  function list(entries: Outline) {
    return (
      <ul>
        {entries.map((entry, index) => (
          <li key={index}>
            {entry.dest ? (
              <button
                className="w-full rounded-md px-2 py-2 text-left break-words hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
                onClick={() => void select(entry.dest)}
              >
                {entry.title}
              </button>
            ) : (
              <span className="block px-2 py-2 text-muted-foreground">
                {entry.title}
              </span>
            )}
            {entry.items?.length > 0 && (
              <div className="ml-3 border-l pl-1">{list(entry.items)}</div>
            )}
          </li>
        ))}
      </ul>
    )
  }

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        setError(false)
      }}
    >
      <PopoverTrigger
        render={
          <Button
            variant="ghost"
            size="icon"
            className="max-[360px]:w-10 max-md:size-11"
            aria-label="PDF 书签"
            title="PDF 书签"
          />
        }
      >
        <ListTree />
      </PopoverTrigger>
      <PopoverContent
        portalContainer={portalContainer}
        side="top"
        align="start"
        className="max-h-[50dvh] max-w-[90vw] overflow-y-auto"
      >
        <PopoverTitle className="px-2">文档书签</PopoverTitle>
        {list(items)}
        {error && (
          <p role="alert" className="px-2 text-sm text-destructive">
            无法定位此书签，请使用页码跳转。
          </p>
        )}
      </PopoverContent>
    </Popover>
  )
}
