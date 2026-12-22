import { Suspense, type ReactNode } from "react"
import { Platform } from "@/features/admin/platform"
import { TooltipProvider } from "@/components/ui/tooltip"
import { LoginLoading } from "@/features/login/login-view"

export const metadata = { title: "平台管理后台" }
export default function AdminLayout({ children }: { children: ReactNode }) {
  return (
    <TooltipProvider>
      <Suspense fallback={<LoginLoading />}>
        <Platform>{children}</Platform>
      </Suspense>
    </TooltipProvider>
  )
}
