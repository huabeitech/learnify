import type { Metadata } from "next"
import { LearnerHome } from "@/features/portal/home"

export const metadata: Metadata = { title: "首页" }

export default function Page() {
  return <LearnerHome />
}
