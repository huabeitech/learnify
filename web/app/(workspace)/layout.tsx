import type { ReactNode } from "react"
import { AccountProvider } from "@/components/account-provider"

export default function WorkspaceLayout({ children }: { children: ReactNode }) {
  return <AccountProvider>{children}</AccountProvider>
}
