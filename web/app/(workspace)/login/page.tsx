import type { Metadata } from "next"
import { Suspense } from "react"

import { LoginLoading, LoginView } from "@/features/login/login-view"

export const metadata: Metadata = { title: "登录" }

export default function LoginPage() {
  return (
    <Suspense fallback={<LoginLoading />}>
      <LoginView />
    </Suspense>
  )
}
