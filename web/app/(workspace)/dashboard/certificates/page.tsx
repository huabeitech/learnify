import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { Manage } from "@/features/certificates/manage"
export default function Page() {
  return (
    <WorkspacePage path="/dashboard/certificates">
      <Manage />
    </WorkspacePage>
  )
}
