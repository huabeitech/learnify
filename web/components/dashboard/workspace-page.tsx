"use client"

import {
  createContext,
  useContext,
  useLayoutEffect,
  type ReactNode,
} from "react"

export const WorkspacePages = createContext<
  ((path: string, content: ReactNode) => void) | null
>(null)

// Route components supply their resolved page, so cached panes never retain a live Next router outlet.
export function WorkspacePage({
  path,
  children,
}: {
  path: string
  children: ReactNode
}) {
  const register = useContext(WorkspacePages)
  useLayoutEffect(() => {
    register?.(path, children)
  }, [register, path, children])
  return register ? null : children
}
