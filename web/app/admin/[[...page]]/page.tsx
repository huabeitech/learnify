import { Platform } from "@/features/admin/platform"
import { TooltipProvider } from "@/components/ui/tooltip"
export const metadata = { title: "平台管理后台" }
export default function Page() {
  return (
    <TooltipProvider>
      <Platform />
    </TooltipProvider>
  )
}
