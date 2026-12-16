"use client"

import { useEffect, useSyncExternalStore } from "react"
import { usePathname } from "next/navigation"
import { dialogStore } from "./dialog"
import { MessageDialog } from "./message-dialog"

export function DialogProvider() {
  const pathname = usePathname()
  const request = useSyncExternalStore(
    dialogStore.subscribe,
    dialogStore.current,
    () => undefined
  )
  useEffect(() => dialogStore.cancelAll, [pathname])
  if (!request) return null

  return (
    <MessageDialog
      key={request.id}
      {...request.options}
      alert={request.alert}
      onCancel={() => dialogStore.finish(request, false)}
      onConfirm={async () => {
        await request.options.onConfirm?.()
        dialogStore.finish(request, true)
      }}
    />
  )
}
