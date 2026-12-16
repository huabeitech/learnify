"use client"

import { useSyncExternalStore } from "react"
import { usePathname } from "next/navigation"
import { currentPagePath } from "@/lib/login-redirect"

function subscribe(onChange: () => void) {
  window.addEventListener("popstate", onChange)
  window.addEventListener("hashchange", onChange)
  return () => {
    window.removeEventListener("popstate", onChange)
    window.removeEventListener("hashchange", onChange)
  }
}

export function useCurrentPagePath() {
  const pathname = usePathname()
  return useSyncExternalStore(subscribe, currentPagePath, () => pathname)
}
