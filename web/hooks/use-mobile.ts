"use client"

import { useCallback, useSyncExternalStore } from "react"

function getServerSnapshot() {
  return false
}

export function useIsMobile(maxWidth = 767) {
  const query = `(max-width: ${maxWidth}px)`
  const subscribe = useCallback(
    (onChange: () => void) => {
      const media = window.matchMedia(query)
      media.addEventListener("change", onChange)
      return () => media.removeEventListener("change", onChange)
    },
    [query]
  )
  const getSnapshot = useCallback(
    () => window.matchMedia(query).matches,
    [query]
  )
  return useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot)
}
