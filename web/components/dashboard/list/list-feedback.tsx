import type { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { ListPagination } from "@/components/list-pagination"
import { Button } from "@/components/ui/button"
import { Alert, AlertDescription } from "@/components/ui/alert"

export function Pager({
  paging,
  compact,
}: {
  compact?: boolean
  paging: ReturnType<typeof useDashboardPagedList>
}) {
  return (
    <ListPagination
      compact={compact}
      page={paging.page}
      total={paging.total}
      pageSize={paging.size}
      loading={paging.loading}
      onPageChange={paging.setPage}
      onPageSizeChange={paging.setSize}
    />
  )
}

export function ReadError({
  error,
  retry,
}: {
  error: string
  retry: () => void
}) {
  return (
    <Alert variant="destructive" role="alert">
      <AlertDescription className="flex flex-wrap items-center gap-2">
        {error}
        <Button variant="outline" size="sm" onClick={retry}>
          重试
        </Button>
      </AlertDescription>
    </Alert>
  )
}
