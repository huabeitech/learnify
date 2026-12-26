import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { Rules } from "@/features/certificates/rules"
export default function Page() {
  return (
    <WorkspacePage path="/dashboard/certificate-rules">
      <Rules />
    </WorkspacePage>
  )
}
