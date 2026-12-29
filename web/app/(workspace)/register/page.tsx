import "@/features/portal/portal.css"
import { Suspense } from "react"
import { Registration } from "@/features/login/registration"

export const metadata = { title: "创建免费组织" }

export default function RegisterPage() {
  return (
    <Suspense
      fallback={
        <p
          role="status"
          className="grid min-h-svh place-items-center text-sm text-muted-foreground"
        >
          正在加载…
        </p>
      }
    >
      <Registration />
    </Suspense>
  )
}
