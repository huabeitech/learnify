import { createContext, useContext } from "react"
import type { Person } from "./api"
import type { Edit } from "./editor"

export type Actions = {
  openOrganization: (id: number, restoreFocus?: () => void) => void
  edit: (e: Edit) => void
  revision: number
  refresh: () => void
}

export const AdminContext = createContext<(Actions & { user: Person }) | null>(
  null
)

export function useAdmin() {
  const value = useContext(AdminContext)
  if (!value) throw new Error("缺少平台管理上下文")
  return value
}
