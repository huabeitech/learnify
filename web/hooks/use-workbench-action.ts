import { useEffect, useEffectEvent } from "react"
import { useSearchParams } from "next/navigation"

// Consume the shortcut once so restoring a cached tab won't reopen a dialog.
export function useWorkbenchAction(run: (action: string) => void) {
  const action = useSearchParams().get("workbench")
  const handle = useEffectEvent(run)
  useEffect(() => {
    const url = new URL(window.location.href)
    if (!action || url.searchParams.get("workbench") !== action) return
    url.searchParams.delete("workbench")
    window.history.replaceState(null, "", url)
    handle(action)
  }, [action])
}
