import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import { PeoplePage } from "@/features/people/page"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/settings/departments">
      <DashboardContent layout="split">
        <PeoplePage kind="departments" />
      </DashboardContent>
    </WorkspacePage>
  )
}
