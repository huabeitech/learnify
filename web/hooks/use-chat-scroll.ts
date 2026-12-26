import { useCallback, useEffect, useRef } from "react"

export function useChatScroll() {
  const list = useRef<HTMLDivElement>(null)
  const follow = useRef(true)

  useEffect(() => {
    const el = list.current
    if (!el) return
    const observer = new ResizeObserver(() => {
      if (follow.current && el.clientHeight) el.scrollTop = el.scrollHeight
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const onScroll = useCallback(() => {
    const el = list.current
    if (el?.clientHeight)
      follow.current = el.scrollHeight - el.scrollTop - el.clientHeight < 64
  }, [])

  const resume = useCallback(() => {
    follow.current = true
  }, [])

  const scrollToLatest = useCallback(
    (top?: number) => {
      const el = list.current
      if (!el || !follow.current || !el.clientHeight) return
      el.scrollTop = top ?? el.scrollHeight
      onScroll()
    },
    [onScroll]
  )

  return { list, onScroll, resume, scrollToLatest }
}
