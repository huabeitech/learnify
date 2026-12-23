import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import { ProfileSettings } from "@/components/profile-settings"

export default function ProfilePage() {
  return (
    <WorkspacePage path="/dashboard/profile">
      <DashboardContent layout="panel">
        <ProfileSettings />
      </DashboardContent>
    </WorkspacePage>
  )
}
