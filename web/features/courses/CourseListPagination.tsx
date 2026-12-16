import { ChevronLeft, ChevronRight } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import type { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"

export function CourseListPagination({
  list,
}: {
  list: ReturnType<typeof useDashboardPagedList>
}) {
  const { page, last, size, total, loading, setPage, setSize } = list
  const pages = Array.from(new Set([1, page - 1, page, page + 1, last]))
    .filter((n) => n >= 1 && n <= last)
    .sort((a, b) => a - b)
  return (
    <nav
      aria-label="课程分页"
      className="flex shrink-0 items-center justify-between gap-2 border-t px-3 py-2 text-sm text-muted-foreground md:px-4"
    >
      <span>共 {total} 门课程</span>
      <div className="flex items-center gap-1">
        <div className="mr-1 hidden md:block">
          <Select
            value={String(size)}
            onValueChange={(value) => {
              if (value) setSize(Number(value))
            }}
          >
            <SelectTrigger aria-label="每页条数">
              <SelectValue>{size} 条/页</SelectValue>
            </SelectTrigger>
            <SelectContent>
              {[10, 20, 50, 100].map((n) => (
                <SelectItem key={n} value={String(n)}>
                  {n} 条/页
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <span className="mr-2 md:hidden">
          {page} / {last}
        </span>
        <Button
          variant="outline"
          size="icon"
          className="size-11 md:size-8"
          aria-label="上一页"
          disabled={loading || page <= 1}
          onClick={() => setPage(page - 1)}
        >
          <ChevronLeft />
        </Button>
        <div className="hidden items-center gap-1 md:flex">
          {pages.map((n, i) => (
            <span key={n} className="flex items-center gap-1">
              {i > 0 && n - pages[i - 1] > 1 && <span aria-hidden>…</span>}
              <Button
                variant={page === n ? "secondary" : "outline"}
                size="icon"
                aria-label={`第 ${n} 页`}
                aria-current={page === n ? "page" : undefined}
                className="aria-[current=page]:bg-(--nav-selected-bg) aria-[current=page]:text-(--nav-selected-text)"
                disabled={loading}
                onClick={() => setPage(n)}
              >
                {n}
              </Button>
            </span>
          ))}
        </div>
        <Button
          variant="outline"
          size="icon"
          className="size-11 md:size-8"
          aria-label="下一页"
          disabled={loading || page >= last}
          onClick={() => setPage(page + 1)}
        >
          <ChevronRight />
        </Button>
      </div>
    </nav>
  )
}
