import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import CoursesPage from "@/features/courses/page"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/courses">
      <DashboardContent layout="split">
        <CoursesPage />
      </DashboardContent>
    </WorkspacePage>
  )
}
