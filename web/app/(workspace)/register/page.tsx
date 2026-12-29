import { Suspense } from "react"
import { Registration } from "@/features/login/registration"

export const metadata = { title: "创建免费组织" }

export default function RegisterPage() {
  return (
    <main className="flex min-h-dvh items-center justify-center bg-background px-6 py-12">
      <div className="w-full max-w-sm">
        <Suspense>
          <Registration />
        </Suspense>
      </div>
    </main>
  )
}
