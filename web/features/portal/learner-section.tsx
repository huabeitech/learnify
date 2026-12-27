import { useId, useRef, type ComponentProps, type ReactNode } from "react"
import { Search, CircleX } from "lucide-react"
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
  headerClassName,
  tabs,
  actions,
  filters,
  children,
}: {
  title: string
  unboxed?: boolean
  heading?: "h1" | "h2"
  headerClassName?: string
  tabs?: ReactNode
  actions?: ReactNode
  filters?: ReactNode
  children: ReactNode
}) {
  const id = useId()
  return (
    <section
      aria-labelledby={id}
      className={cn("min-w-0", !unboxed && "learner-panel")}
    >
      <header
        className={cn(
          "flex flex-wrap items-center justify-between gap-x-2 md:min-h-12 md:gap-x-4",
          unboxed
            ? "mb-3 rounded-[10px] bg-card px-3.5 md:mb-4 md:px-5"
            : "border-b border-(--list-line) px-3.5 md:px-5",
          filters && "max-md:flex-col max-md:items-stretch",
          headerClassName
        )}
      >
        <Heading
          id={id}
          className={
            tabs
              ? "sr-only"
              : "flex min-h-11 items-center text-base font-semibold md:min-h-12"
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
  children,
  mobileSearchBar = false,
  searchLabel,
  keyword,
  onSearch,
  onSubmit,
  filterLabel,
  choices,
  value,
  onFilter,
}: {
  children?: ReactNode
  mobileSearchBar?: boolean
  searchLabel: string
  keyword: string
  onSearch: (value: string) => void
  onSubmit?: () => void
  filterLabel: string
  choices: { value: string; label: string }[]
  value: string
  onFilter: (value: string) => void
}) {
  const input = useRef<HTMLInputElement>(null)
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
          ref={input}
          aria-label={searchLabel}
          placeholder={searchLabel}
          type="search"
          value={keyword}
          onChange={(e) => onSearch(e.target.value)}
          className="h-9 pl-9 text-base md:h-[34px] md:text-[13px]"
        />
        {mobileSearchBar && keyword && (
          <button
            type="button"
            aria-label="清空关键词"
            className="absolute top-1/2 right-0 grid size-11 -translate-y-1/2 place-items-center rounded-full text-muted-foreground md:hidden"
            onClick={() => {
              input.current?.focus()
              onSearch("")
            }}
          >
            <CircleX className="size-4 fill-muted-foreground stroke-muted" />
          </button>
        )}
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
      {children}
    </form>
  )
}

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
  ...props
}: ComponentProps<typeof ListPagination> & {
  label: string
  unboxed?: boolean
}) {
  if (!props.total || props.total <= props.pageSize) return null
  return (
    <footer
      aria-label={label + "分页"}
      className={cn(
        "max-[375px]:[&_[data-slot=select-trigger]]:w-full max-md:[&_button]:h-8 max-md:[&_button]:text-[13px] max-md:[&>div]:text-[13px]",
        unboxed ? "mt-3 md:mt-6" : "mx-3 py-3 md:mx-6 md:py-4",
        !unboxed && "border-t border-(--list-line)"
      )}
    >
      <ListPagination {...props} />
    </footer>
  )
}
