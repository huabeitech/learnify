import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { Records } from "@/features/certificates/records"
export default function Page() {
  return (
    <WorkspacePage path="/dashboard/certificate-issues">
      <Records />
    </WorkspacePage>
  )
}
