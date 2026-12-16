import Link from "next/link"
import { ArrowLeft } from "lucide-react"
import { Button } from "@/components/ui/button"

export function ExamBack() {
  return (
    <Button
      variant="ghost"
      aria-label="返回考试列表"
      nativeButton={false}
      className="min-h-11 self-start px-0 text-(--learner-accent) md:min-h-8"
      render={<Link href="/learn/exams" />}
    >
      <ArrowLeft data-icon="inline-start" aria-hidden="true" />
      返回考试
    </Button>
  )
}
