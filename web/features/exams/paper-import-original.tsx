"use client"

import { useEffect, useRef, useState } from "react"
import dynamic from "next/dynamic"
import { requestDownload } from "@/api/client"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import type { SourceBlock } from "./paper-import-types"

const PDFReader = dynamic(() => import("../courses/CoursePDFReader"), {
  ssr: false,
  loading: () => (
    <p role="status" className="p-4">
      正在加载原页…
    </p>
  ),
})

// Isolate Word styles and keep embedded content offline and script-free.
const wordFrame = `<!doctype html><html><head>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:">
<style>
body { margin: 0; }
body .docx-wrapper { background: #f5f5f5; padding: 12px 0; }
body .docx-wrapper > section.docx { box-shadow: 0 1px 5px #0002; margin-bottom: 12px; }
</style></head><body></body></html>`

function WordPreview({
  nodes,
  active,
}: {
  nodes: Node[]
  active?: SourceBlock
}) {
  const [doc, setDoc] = useState<Document | null>(null)
  useEffect(() => {
    if (!doc) return
    doc.body.replaceChildren(...nodes)
    doc.querySelectorAll("a").forEach((link) => link.removeAttribute("href"))
    const pages = doc.querySelectorAll<HTMLElement>("section.docx")
    const fit = () => {
      const width = doc.documentElement.clientWidth
      if (!width) return
      pages.forEach((page) => {
        page.style.zoom = String(Math.min(1, (width - 24) / page.offsetWidth))
      })
    }
    fit()
    const resize = new ResizeObserver(fit)
    resize.observe(doc.documentElement)
    return () => resize.disconnect()
  }, [doc, nodes])
  useEffect(() => {
    if (!doc || !active?.page) return
    doc
      .querySelectorAll("section.docx")
      [active.page - 1]?.scrollIntoView({ block: "start" })
  }, [doc, active, nodes])
  return (
    <iframe
      title="Word 原件"
      sandbox="allow-same-origin"
      className="min-h-0 w-full flex-1"
      srcDoc={wordFrame}
      onLoad={(event) => setDoc(event.currentTarget.contentDocument)}
    />
  )
}

function FilePreview({
  url,
  word,
  active,
  retry,
}: {
  url: string
  word: boolean
  active?: SourceBlock
  retry: () => void
}) {
  const fileRequest = useRef<Promise<Blob> | null>(null)
  const [preview, setPreview] = useState<string | Node[]>()
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    let stopped = false
    let objectUrl: string | undefined
    async function load() {
      const file = await (fileRequest.current ??= requestDownload(url, 30_000))
      if (stopped) return
      if (word) {
        const { parseAsync, renderDocument } = await import("docx-preview")
        const options = {
          useBase64URL: true,
          renderAltChunks: false,
          ignoreLastRenderedPageBreak: false,
        }
        const nodes = await renderDocument(
          await parseAsync(file, options),
          options
        )
        if (!stopped) setPreview(nodes)
      } else {
        objectUrl = URL.createObjectURL(file)
        setPreview(objectUrl)
      }
    }
    void load().catch(() => {
      if (!stopped) setFailed(true)
    })
    return () => {
      stopped = true
      if (objectUrl) URL.revokeObjectURL(objectUrl)
    }
  }, [url, word])
  if (failed)
    return <ReadError error="原件预览失败，可重试或下载原件。" retry={retry} />
  if (!preview)
    return (
      <p role="status" className="p-4 text-sm text-muted-foreground">
        正在加载原件…
      </p>
    )
  if (typeof preview !== "string")
    return <WordPreview nodes={preview} active={active} />
  return <PDFReader url={preview} focusPage={active?.page ?? 1} retry={retry} />
}

export function OriginalFile({
  url,
  word,
  active,
  visible,
}: {
  url: string
  word: boolean
  active?: SourceBlock
  visible: boolean
}) {
  const [attempt, setAttempt] = useState(0)
  return (
    <div
      className={
        visible
          ? "flex min-h-0 grow flex-col overflow-auto overscroll-contain"
          : "hidden"
      }
      role="region"
      aria-label="原件预览"
    >
      <FilePreview
        key={url + ":" + attempt}
        url={url}
        word={word}
        active={visible ? active : undefined}
        retry={() => setAttempt((v) => v + 1)}
      />
    </div>
  )
}
