import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import CoursesPage from "@/features/courses/courseware/Page"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/courses/studio">
      <DashboardContent layout="flush">
        <CoursesPage />
      </DashboardContent>
    </WorkspacePage>
  )
}
