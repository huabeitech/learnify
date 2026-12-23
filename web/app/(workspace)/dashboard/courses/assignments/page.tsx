import { DashboardContent } from "@/components/dashboard-content"
import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { CourseAssignments } from "@/features/courses/assignments"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/courses/assignments">
      <DashboardContent layout="panel" className="h-full">
        <CourseAssignments />
      </DashboardContent>
    </WorkspacePage>
  )
}
