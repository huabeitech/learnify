import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import { PeoplePage } from "@/features/people/page"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/settings/departments">
      <DashboardContent
        surface
        flush
        className="h-full min-h-0 overflow-hidden"
      >
        <PeoplePage kind="departments" />
      </DashboardContent>
    </WorkspacePage>
  )
}
