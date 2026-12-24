import { Suspense } from "react"
import { ReviewSession } from "@/features/portal/review/session"

export const metadata = { title: "个人复习" }
export default function Page() {
  return (
    <Suspense fallback="正在准备试题…">
      <ReviewSession />
    </Suspense>
  )
}
