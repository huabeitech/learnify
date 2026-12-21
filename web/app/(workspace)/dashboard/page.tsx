import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import { Workbench } from "@/features/workbench/workbench"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard">
      <DashboardContent flush className="mx-auto max-w-[1440px]">
        <Workbench />
      </DashboardContent>
    </WorkspacePage>
  )
}
