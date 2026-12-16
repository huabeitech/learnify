import { DashboardContent } from "@/components/dashboard-content"
import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { CourseEnrollmentRecords } from "@/features/courses/enrollment-records"

export default function Page() {
  return (
    <WorkspacePage path="/dashboard/courses/records">
      <DashboardContent surface className="h-full">
        <CourseEnrollmentRecords />
      </DashboardContent>
    </WorkspacePage>
  )
}
