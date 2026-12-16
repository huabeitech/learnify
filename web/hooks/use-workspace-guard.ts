"use client"
import { createContext, useContext, useInsertionEffect } from "react"

export const WorkspaceGuards = createContext<Set<() => boolean> | null>(null)

export function useWorkspaceGuard(dirty: boolean | (() => boolean)) {
  const guards = useContext(WorkspaceGuards)
  // Keep the guard registered while Activity suspends a background pane's layout and passive effects.
  useInsertionEffect(() => {
    const check = typeof dirty === "function" ? dirty : () => dirty
    guards?.add(check)
    return () => {
      guards?.delete(check)
    }
  }, [guards, dirty])
}
