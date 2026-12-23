import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { DashboardContent } from "@/components/dashboard-content"
import CoursesPage from "@/features/courses/courseware/Page"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/courses/studio">
      <DashboardContent
        surface
        flush
        className="h-full min-h-0 overflow-hidden"
      >
        <CoursesPage />
      </DashboardContent>
    </WorkspacePage>
  )
}
