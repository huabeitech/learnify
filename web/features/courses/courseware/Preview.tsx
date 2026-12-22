import { useRef, useEffect, useState } from "react"
import { errorMessage } from "@/api/client"
import { post, type Content } from "./data"
export function Preview({
  id,
  content,
  index,
  onPage,
  onExcerpt,
  jump,
}: {
  jump?: number
  onExcerpt?: (text: string) => void
  onPage?: (n: number) => void
  id: number
  content: Content
  index: number
}) {
  const frame = useRef<HTMLIFrameElement>(null)
  useEffect(() => {
    function receive(e: MessageEvent) {
      if (
        e.source === frame.current?.contentWindow &&
        typeof e.data?.excerpt === "string"
      )
        onExcerpt?.(e.data.excerpt)
      if (
        e.source === frame.current?.contentWindow &&
        Number.isInteger(e.data?.coursePage)
      )
        onPage?.(e.data.coursePage - 1)
    }
    window.addEventListener("message", receive)
    return () => window.removeEventListener("message", receive)
  }, [onPage, onExcerpt])
  useEffect(() => {
    if (jump) frame.current?.contentWindow?.postMessage({ jump }, "*")
  }, [jump])
  const [html, setHtml] = useState({ data: "", generation: 0 })
  const [error, setError] = useState("")
  useEffect(() => {
    const controller = new AbortController()
    const timer = setTimeout(() => {
      post<string>(
        "/" + id + "/preview",
        { content },
        "POST",
        controller.signal
      )
        .then((data) => {
          if (!controller.signal.aborted) {
            setHtml((old) => ({ data, generation: old.generation + 1 }))
            setError("")
          }
        })
        .catch((e) => {
          if (!controller.signal.aborted)
            setError(errorMessage(e, "预览加载失败"))
        })
    }, 160)
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [content, id])
  if (error) return <p className="p-4 text-destructive">{error}</p>
  return html.data ? (
    <iframe
      ref={frame}
      key={html.generation}
      name={String(index + 1)}
      title="课件实时预览"
      className="size-full rounded-md border-0 bg-white"
      sandbox="allow-scripts"
      srcDoc={html.data}
    />
  ) : (
    <p className="p-4">加载预览…</p>
  )
}
