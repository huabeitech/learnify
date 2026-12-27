"use client"

import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

type ListPaginationProps = {
  page: number
  total: number
  pageSize: number
  compact?: boolean
  loading?: boolean
  pageSizeOptions?: number[]
  onPageChange: (page: number) => void
  onPageSizeChange?: (pageSize: number) => void
}

export function ListPagination({
  page,
  total,
  pageSize,
  compact = false,
  loading = false,
  pageSizeOptions = [10, 20, 50, 100],
  onPageChange,
  onPageSizeChange,
}: ListPaginationProps) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const showPageNavigation = !compact || totalPages > 1 || page > 1
  const canGoPreviousPage = page > 1
  const canGoNextPage = page < totalPages

  function handlePageSizeChange(value: string | null) {
    if (!value) {
      return
    }
    const nextPageSize = Number(value)
    if (
      !Number.isInteger(nextPageSize) ||
      nextPageSize <= 0 ||
      nextPageSize === pageSize
    ) {
      return
    }
    onPageSizeChange?.(nextPageSize)
  }

  return (
    <div
      className={cn(
        "flex text-sm text-muted-foreground",
        compact
          ? "flex-wrap items-center justify-between gap-2"
          : "flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
      )}
    >
      <div className="flex items-center gap-3">
        {showPageNavigation && <span>{`第 ${page} / ${totalPages} 页`}</span>}
        <span>{`共 ${total} 条`}</span>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        {onPageSizeChange && (
          <Select value={String(pageSize)} onValueChange={handlePageSizeChange}>
            <SelectTrigger
              aria-label="每页条数"
              size={compact ? "sm" : "default"}
              className="w-24"
            >
              <SelectValue>{pageSize} 条/页</SelectValue>
            </SelectTrigger>
            <SelectContent>
              {pageSizeOptions.map((size) => (
                <SelectItem key={size} value={String(size)}>
                  {`${size} 条/页`}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
        {showPageNavigation && (
          <>
            <Button
              variant="outline"
              size={compact ? "sm" : "default"}
              onClick={() => onPageChange(page - 1)}
              disabled={loading || !canGoPreviousPage}
            >
              <ChevronLeftIcon />
              上一页
            </Button>
            <Button
              variant="outline"
              size={compact ? "sm" : "default"}
              onClick={() => onPageChange(page + 1)}
              disabled={loading || !canGoNextPage}
            >
              下一页
              <ChevronRightIcon />
            </Button>
          </>
        )}
      </div>
    </div>
  )
}
