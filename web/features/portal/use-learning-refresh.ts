import { useEffect } from "react"

const channelName = "learnify:learning"

// Only send an invalidation key. Each tab reads its own authorized data.
export function notifyLearningChange(path: string) {
  if (typeof BroadcastChannel === "undefined") return
  const channel = new BroadcastChannel(channelName)
  channel.postMessage(path)
  channel.close()
}

export function useLearningRefresh(
  reload: (() => void) | undefined,
  path?: string,
  relatedPath?: string
) {
  useEffect(() => {
    if (!path || !reload) return
    let timer: number | undefined
    const refresh = () => {
      if (document.hidden) return
      // The browser can dispatch both visibilitychange and focus on return.
      window.clearTimeout(timer)
      timer = window.setTimeout(reload, 0)
    }
    const channel =
      typeof BroadcastChannel !== "undefined"
        ? new BroadcastChannel(channelName)
        : undefined
    if (channel) {
      channel.onmessage = ({ data }) => {
        if (data === path || data === relatedPath) refresh()
      }
    }
    window.addEventListener("focus", refresh)
    document.addEventListener("visibilitychange", refresh)
    return () => {
      window.clearTimeout(timer)
      channel?.close()
      window.removeEventListener("focus", refresh)
      document.removeEventListener("visibilitychange", refresh)
    }
  }, [reload, path, relatedPath])
}
