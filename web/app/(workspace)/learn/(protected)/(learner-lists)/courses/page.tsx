import type { Metadata } from "next"
import { Suspense } from "react"
import { CourseList } from "@/features/portal/courses/list"

export async function generateMetadata({
  searchParams,
}: {
  searchParams: Promise<{ tab?: string | string[] }>
}): Promise<Metadata> {
  const { tab } = await searchParams
  const selected = Array.isArray(tab) ? tab[0] : tab
  return { title: selected === "mine" ? "我的课程" : "全部课程" }
}

export default function Page() {
  return (
    <Suspense>
      <CourseList />
    </Suspense>
  )
}
