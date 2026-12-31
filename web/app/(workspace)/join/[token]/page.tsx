import "@/features/portal/portal.css"
import { JoinInvitation } from "@/features/login/join-invitation"

export const metadata = {
  title: "加入组织",
  robots: { index: false, follow: false },
  referrer: "no-referrer" as const,
}

export default async function JoinPage({
  params,
}: {
  params: Promise<{ token: string }>
}) {
  const { token } = await params
  return <JoinInvitation key={token} token={token} />
}
