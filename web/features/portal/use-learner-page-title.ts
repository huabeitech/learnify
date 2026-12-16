"use client"

import { useEffect } from "react"
import { usePathname, useSearchParams } from "next/navigation"
import { formatPageTitle } from "@/lib/page-title"

export function useLearnerPageTitle(name?: string, stage?: string) {
  const pathname = usePathname()
  const searchParams = useSearchParams()

  useEffect(() => {
    if (!name?.trim()) return

    const title = formatPageTitle(name, stage)
    const route = location.pathname + location.search
    let restore: (() => void) | undefined

    function updateTitle() {
      if (location.pathname + location.search !== route) return
      const element = document.head.querySelector("title")
      if (!element || element.textContent === title) return

      const fallback = element.textContent
      element.textContent = title
      restore = () => {
        if (element.textContent === title) element.textContent = fallback
      }
    }

    // Next.js can replace the metadata after the route content has rendered.
    const observer = new MutationObserver(updateTitle)
    observer.observe(document.head, {
      childList: true,
      subtree: true,
      characterData: true,
    })
    updateTitle()

    return () => {
      observer.disconnect()
      restore?.()
    }
  }, [name, stage, pathname, searchParams])
}
