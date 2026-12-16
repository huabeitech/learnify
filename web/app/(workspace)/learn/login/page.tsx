import { redirect } from "next/navigation"

import { loginHref, resolveLoginRedirect } from "@/lib/login-redirect"

export default async function LegacyLearnerLoginPage({
  searchParams,
}: {
  searchParams: Promise<{ redirect?: string | string[] }>
}) {
  const { redirect: target } = await searchParams
  redirect(
    loginHref(
      resolveLoginRedirect(Array.isArray(target) ? target[0] : target, "/learn")
    )
  )
}
