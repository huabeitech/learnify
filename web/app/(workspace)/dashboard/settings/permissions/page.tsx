import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import { PeoplePage } from "@/features/people/page"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/settings/permissions">
      <DashboardContent layout="split">
        <PeoplePage kind="permissions" />
      </DashboardContent>
    </WorkspacePage>
  )
}
