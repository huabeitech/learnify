import { useId, type ComponentProps, type ReactNode } from "react"
import { Search } from "lucide-react"
import { Input } from "@/components/ui/input"
import { ListPagination } from "@/components/list-pagination"
import { Badge } from "@/components/ui/badge"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { cn } from "@/lib/utils"

export function LearnerSection({
  title,
  unboxed = false,
  heading: Heading = "h2",
  tabs,
  actions,
  filters,
  children,
}: {
  title: string
  unboxed?: boolean
  heading?: "h1" | "h2"
  tabs?: ReactNode
  actions?: ReactNode
  filters?: ReactNode
  children: ReactNode
}) {
  const id = useId()
  return (
    <section
      aria-labelledby={id}
      className={cn(
        "min-w-0",
        !unboxed && "rounded-md border border-(--learner-border) bg-card"
      )}
    >
      <header
        className={cn(
          "flex flex-wrap items-center justify-between gap-x-2 md:min-h-12 md:gap-x-4",
          unboxed
            ? "mb-4 border-b border-(--learner-border) [&_button]:bg-card [&_input]:bg-card"
            : "border-b px-3 md:px-5",
          filters && "max-md:flex-col max-md:items-stretch"
        )}
      >
        <Heading
          id={id}
          className={
            tabs
              ? "sr-only"
              : "flex min-h-11 items-center gap-2 text-[15px] font-semibold before:h-3.5 before:w-0.75 before:rounded-sm before:bg-(--menu-marker) max-md:text-sm md:min-h-12"
          }
        >
          {title}
        </Heading>
        {tabs}
        {actions}
        {filters}
      </header>
      {children}
    </section>
  )
}

export function LearnerFilters({
  searchLabel,
  keyword,
  onSearch,
  onSubmit,
  filterLabel,
  choices,
  value,
  onFilter,
}: {
  searchLabel: string
  keyword: string
  onSearch: (value: string) => void
  onSubmit?: () => void
  filterLabel: string
  choices: { value: string; label: string }[]
  value: string
  onFilter: (value: string) => void
}) {
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        onSubmit?.()
      }}
      role="search"
      className="flex min-w-0 gap-2 pt-1 pb-2.5 max-[375px]:flex-col md:w-104 md:py-0"
    >
      <div className="relative min-w-0 flex-1">
        <Search
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          aria-label={searchLabel}
          placeholder={searchLabel}
          type="search"
          value={keyword}
          onChange={(e) => onSearch(e.target.value)}
          className="h-9 pl-9 text-base md:h-[34px] md:text-[13px]"
        />
      </div>
      {(choices.length > 1 || value) && (
        <Select
          value={value}
          onValueChange={(next) => {
            if (next !== null) onFilter(next)
          }}
        >
          <SelectTrigger
            aria-label={filterLabel}
            className="min-h-9 w-30 max-w-2/5 text-[13px] leading-5 max-[375px]:w-full max-[375px]:max-w-full md:min-h-[34px] md:w-34"
          >
            <SelectValue className="min-w-0">
              <span className="truncate">
                {choices.find((c) => c.value === value)?.label ?? "当前分类"}
              </span>
            </SelectValue>
          </SelectTrigger>
          <SelectContent
            align="end"
            alignItemWithTrigger={false}
            className="max-w-[min(22rem,90vw)]"
          >
            <SelectGroup>
              {choices.map(({ value, label }) => (
                <SelectItem
                  className="min-h-11 wrap-anywhere whitespace-normal md:min-h-8"
                  key={value}
                  value={value}
                >
                  {label}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      )}
    </form>
  )
}

export const learnerEntryClass =
  "border-(--learner-accent)/20 bg-(--learner-tint) text-(--learner-accent) hover:border-(--learner-accent)/50 hover:bg-(--learner-tint)"

export type LearnerTone = "active" | "warning" | "success" | "error"
export function LearnerStatus({
  tone,
  children,
  className,
}: {
  tone?: LearnerTone
  children: ReactNode
  className?: string
}) {
  return (
    <Badge
      variant="secondary"
      className={cn(
        "min-h-5 rounded-sm px-1.5 text-xs font-medium",
        tone === "active" && "bg-(--learner-tint) text-(--learner-accent)",
        tone === "warning" &&
          "bg-(--warning-background) text-(--warning-foreground)",
        tone === "success" && "bg-success/10 text-success",
        tone === "error" && "bg-answer-incorrect/10 text-answer-incorrect",
        className
      )}
    >
      {children}
    </Badge>
  )
}

export function LearnerPagination({
  label,
  unboxed = false,
  showSinglePage = false,
  hideDivider = false,
  ...props
}: ComponentProps<typeof ListPagination> & {
  label: string
  unboxed?: boolean
  showSinglePage?: boolean
  hideDivider?: boolean
}) {
  if (!props.total || (!showSinglePage && props.total <= props.pageSize))
    return null
  return (
    <footer
      aria-label={label + "分页"}
      className={cn(
        "max-[375px]:[&_[data-slot=select-trigger]]:w-full max-md:[&_button]:h-8 max-md:[&_button]:text-[13px] max-md:[&>div]:text-[13px]",
        unboxed ? "mt-3 md:mt-6" : "mx-3 py-3 md:mx-6 md:py-4",
        !unboxed && !hideDivider && "border-t"
      )}
    >
      <ListPagination {...props} />
    </footer>
  )
}
