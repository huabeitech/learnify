import { LoaderCircle } from "lucide-react"

export function CoursePDFLoading() {
  return (
    <div
      role="status"
      className="flex min-h-24 items-center justify-center gap-2 text-sm text-muted-foreground"
    >
      <LoaderCircle aria-hidden className="size-4 motion-safe:animate-spin" />
      正在加载 PDF…
    </div>
  )
}
