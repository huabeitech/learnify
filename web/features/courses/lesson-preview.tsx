import { useEffect, useRef, type RefObject } from "react"
import { useTheme } from "next-themes"
import { LessonKind } from "@/src/generated/enums"
import { CoursePDFAttachment } from "./media"
import type { Lesson, ReadingPosition } from "./api"

export type LessonHeading = { id: string; title: string; level: number }

export function LessonPreview({
  lesson,
  pdfUrl,
  position,
  onPosition,
  onOpen,
  reading = false,
  frameRef,
  onOutlineChange,
}: {
  lesson: Lesson
  pdfUrl?: string
  position?: ReadingPosition
  onPosition?: (next: ReadingPosition) => void
  onOpen?: (id: number) => void
  reading?: boolean
  frameRef?: RefObject<HTMLIFrameElement | null>
  onOutlineChange?: (headings: LessonHeading[]) => void
}) {
  const resizeObserver = useRef<ResizeObserver>(null)
  useEffect(() => () => resizeObserver.current?.disconnect(), [])
  const resolvedMode = useTheme().resolvedTheme === "dark" ? "dark" : "light"
  // A theme change can reload the same iframe without a chapter change.
  const opened = useRef(false)
  function reportOpen() {
    if (opened.current) return
    opened.current = true
    onOpen?.(lesson.id)
  }

  if (lesson.kind === LessonKind.PDF) {
    if (lesson.convertStatus === "processing")
      return (
        <p
          role="status"
          className="p-8 text-center text-sm text-muted-foreground"
        >
          正在生成文档预览…
        </p>
      )
    if (lesson.convertStatus === "failed")
      return (
        <p role="alert" className="p-8 text-center text-sm text-destructive">
          {lesson.convertError || "转换失败，请返回章节编辑重试。"}
        </p>
      )
    return lesson.attachmentId ? (
      <CoursePDFAttachment
        source={
          pdfUrl ?? `/training/course-documents/${lesson.attachmentId}/pdf`
        }
        position={position}
        onPosition={onPosition}
        onLoaded={reportOpen}
        positionURL={pdfUrl?.replace(/\/pdf$/, "/position")}
        attachmentId={lesson.attachmentId}
        filename={lesson.attachmentName}
      />
    ) : (
      <span className="text-muted-foreground">此章节尚未添加文档。</span>
    )
  }
  if (!lesson.content?.trim())
    return <p className="text-muted-foreground">此章节暂无正文。</p>
  const html = lesson.content
  // Course authors provide HTML. Isolate it from the console and disable active and remote content.
  const frame = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<meta name="color-scheme" content="${resolvedMode}">
<style>body{display:flow-root;margin:0;font:17px/1.85 system-ui,sans-serif;overflow-wrap:anywhere}body>:first-child{margin-block-start:0}img{max-width:100%}p{margin:0 0 1em}h1,h2,h3{line-height:1.45;margin:1.6em 0 .6em}blockquote{margin:1.5em 0;padding:1em 1.4em;background:rgba(128,128,128,.09);border-radius:8px}pre{overflow:auto}table{border-collapse:collapse}td,th{border:1px solid rgba(128,128,128,.32);padding:7px 12px}th{background:rgba(128,128,128,.09)}a{color:LinkText;text-underline-offset:3px}</style>
${
  reading
    ? `<style>
body{font-size:16px;line-height:1.8;color:var(--reader-foreground);background:transparent}
h1,h2,h3,h4,h5,h6{font-weight:600;line-height:1.5;letter-spacing:-.015em;scroll-margin-top:140px;outline:none}
h1,h2{font-size:22px;margin:2em 0 .8em}h3{font-size:18px;margin:1.8em 0 .7em}
h4,h5,h6{font-size:16px;margin:1.6em 0 .6em}
p,ul,ol{margin-block:0 1.25em}li+li{margin-top:.4em}
blockquote{margin:1.5em 0;padding:.8em 1.25em;border-left:3px solid var(--reader-border);border-radius:0 6px 6px 0;background:var(--reader-muted)}
blockquote>:last-child{margin-bottom:0}pre{padding:16px;border:1px solid var(--reader-border);border-radius:6px;background:var(--reader-muted);font-size:14px}
code{font-family:ui-monospace,monospace;font-size:.875em}a{color:var(--reader-primary)}
table{display:block;max-width:100%;overflow-x:auto;margin:1.5em 0;font-size:14px;line-height:1.65}
td,th{border-color:var(--reader-border);padding:10px 14px}th{background:var(--reader-muted);text-align:left;font-weight:600}
img{height:auto;border-radius:6px}hr{margin:2em 0;border:0;border-top:1px solid var(--reader-border)}
@media(max-width:640px){h1,h2{font-size:20px}td,th{padding:8px 10px}}
</style>`
    : ""
}</head><body>${html}</body></html>`
  return (
    <iframe
      ref={frameRef}
      className="block w-full"
      title={lesson.title}
      sandbox="allow-same-origin"
      srcDoc={frame}
      onLoad={({ currentTarget: frame }) => {
        resizeObserver.current?.disconnect()
        const body = frame.contentDocument?.body
        if (!body) return
        reportOpen()
        if (reading) {
          // Inherit the same semantic theme inside the sandboxed document.
          const theme = getComputedStyle(frame)
          for (const token of ["foreground", "border", "muted", "primary"]) {
            body.style.setProperty(
              `--reader-${token}`,
              theme.getPropertyValue(`--${token}`)
            )
          }
        }
        if (onOutlineChange) {
          const headings = Array.from(
            body.querySelectorAll<HTMLHeadingElement>("h1,h2,h3")
          )
            .filter((heading) => heading.textContent?.trim())
            .map((heading, index) => {
              // Keep anchors already used by links in the authored content.
              if (!heading.id) {
                let anchor = `learnify-heading-${index}`
                while (body.ownerDocument.getElementById(anchor)) anchor += "-"
                heading.id = anchor
              }
              heading.tabIndex = -1
              return {
                id: heading.id,
                title: heading.textContent!.trim(),
                level: Number(heading.tagName[1]),
              }
            })
          onOutlineChange(headings)
        }
        // The sandbox still disallows script execution. Observe the document
        // from the parent so the chapter shares the surrounding reader scroll.
        const resize = () => {
          const height = Math.max(
            body.getBoundingClientRect().height,
            body.scrollHeight
          )
          // Bound viewport-relative sizing in author-supplied HTML.
          frame.style.height = Math.min(24000, Math.ceil(height)) + "px"
        }
        resize()
        resizeObserver.current = new ResizeObserver(resize)
        resizeObserver.current.observe(body)
      }}
    />
  )
}
