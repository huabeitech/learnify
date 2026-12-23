"use client"

import { Popover } from "@base-ui/react/popover"
import { CheckIcon, ChevronRightIcon, ChevronsUpDownIcon } from "lucide-react"
import { type KeyboardEvent, useRef, useState } from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { ScrollArea } from "@/components/ui/scroll-area"
import { cn } from "@/lib/utils"

export type TreeSelectOption = {
  value: string
  label: string
  children?: TreeSelectOption[]
}

type TreeSelectProps = {
  id?: string
  options: TreeSelectOption[]
  disabled?: boolean
  placeholder: string
  searchPlaceholder: string
  emptyText: string
} & (
  | { multiple?: false; value: string; onChange: (value: string) => void }
  | {
      multiple: true
      values: string[]
      onValuesChange: (values: string[]) => void
    }
)

function selectedPath(
  options: TreeSelectOption[],
  value: string
): TreeSelectOption[] {
  for (const option of options) {
    if (option.value === value) return [option]
    const children = selectedPath(option.children ?? [], value)
    if (children.length) return [option, ...children]
  }
  return []
}

function searchTree(
  options: TreeSelectOption[],
  query: string,
  parentPath = ""
): TreeSelectOption[] {
  return options.flatMap((option) => {
    const path = parentPath + option.label
    if (path.toLocaleLowerCase().includes(query)) return [option]
    const children = searchTree(option.children ?? [], query, path + " / ")
    return children.length ? [{ ...option, children }] : []
  })
}

export function TreeSelect(props: TreeSelectProps) {
  const { id, options, disabled, placeholder, searchPlaceholder, emptyText } =
    props
  const [open, setOpen] = useState(false)
  const [search, setSearch] = useState("")
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [searchCollapsed, setSearchCollapsed] = useState<Set<string>>(new Set())
  const searchInput = useRef<HTMLInputElement>(null)
  const values = props.multiple ? props.values : [props.value]
  const paths = values
    .map((value) => selectedPath(options, value))
    .filter((path) => path.length > 0)
  const selection =
    paths.length > 1
      ? `已选择 ${paths.length} 项`
      : paths[0]?.map((option) => option.label).join(" / ")
  const query = search.trim().toLocaleLowerCase()
  const matchingOptions = query ? searchTree(options, query) : options

  function changeOpen(nextOpen: boolean) {
    setOpen(nextOpen)
    if (nextOpen) {
      setSearch("")
      setSearchCollapsed(new Set())
      setExpanded(
        new Set(
          paths.flatMap((path) =>
            path.slice(0, -1).map((option) => option.value)
          )
        )
      )
    }
  }

  function toggleBranch(branch: string) {
    const updateBranches = query ? setSearchCollapsed : setExpanded
    updateBranches((current) => {
      const next = new Set(current)
      if (next.has(branch)) next.delete(branch)
      else next.add(branch)
      return next
    })
  }

  function navigateResults(event: KeyboardEvent<HTMLDivElement>) {
    if (event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229)
      return
    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return
    const buttons = Array.from(
      event.currentTarget.querySelectorAll<HTMLButtonElement>(
        "[data-tree-option]"
      )
    )
    if (!buttons.length) return
    event.preventDefault()
    const index = buttons.findIndex((button) => button === event.target)
    const next =
      event.key === "ArrowDown"
        ? Math.min(index + 1, buttons.length - 1)
        : index < 0
          ? buttons.length - 1
          : Math.max(index - 1, 0)
    buttons[next].focus({ preventScroll: true })
    buttons[next].scrollIntoView({ block: "nearest", inline: "nearest" })
  }

  function renderOptions(nodes: TreeSelectOption[], nested = false) {
    return (
      <ul
        className={cn(
          "flex flex-col gap-1",
          nested ? "ms-3 mt-1 border-s ps-2" : "min-w-max p-1"
        )}
      >
        {nodes.map((node) => {
          const children = node.children ?? []
          const hasChildren = children.length > 0
          const isExpanded =
            hasChildren &&
            (query
              ? !searchCollapsed.has(node.value)
              : expanded.has(node.value))
          const selected = values.includes(node.value)
          return (
            <li key={node.value}>
              <div
                className="flex items-center gap-1"
                onKeyDown={(event) => {
                  if (!hasChildren || event.nativeEvent.isComposing) return
                  if (event.key !== "ArrowRight" && event.key !== "ArrowLeft")
                    return
                  event.preventDefault()
                  if ((event.key === "ArrowRight") !== isExpanded) {
                    toggleBranch(node.value)
                  }
                }}
              >
                {hasChildren ? (
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-xs"
                    aria-label={`${isExpanded ? "收起" : "展开"}${node.label}`}
                    aria-expanded={isExpanded}
                    onClick={() => toggleBranch(node.value)}
                  >
                    <ChevronRightIcon
                      className={cn(isExpanded && "rotate-90")}
                    />
                  </Button>
                ) : (
                  <span className="w-6 shrink-0" />
                )}
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  data-tree-option=""
                  aria-expanded={hasChildren ? isExpanded : undefined}
                  aria-pressed={selected}
                  className="h-auto min-h-7 min-w-0 flex-1 scroll-m-1 justify-between rounded-sm py-1 text-start font-normal aria-pressed:bg-accent"
                  onClick={() => {
                    if (props.multiple) {
                      props.onValuesChange(
                        selected
                          ? props.values.filter((value) => value !== node.value)
                          : [...props.values, node.value]
                      )
                      return
                    }
                    props.onChange(node.value)
                    changeOpen(false)
                  }}
                >
                  <span className="whitespace-nowrap">{node.label}</span>
                  {selected && <CheckIcon aria-hidden="true" />}
                </Button>
              </div>
              {isExpanded && renderOptions(children, true)}
            </li>
          )
        })}
      </ul>
    )
  }

  return (
    <Popover.Root open={open} onOpenChange={changeOpen}>
      <Popover.Trigger
        id={id}
        disabled={disabled}
        render={
          <Button
            type="button"
            variant="outline"
            className="w-full justify-between font-normal"
          />
        }
      >
        <span className="truncate">{selection || placeholder}</span>
        <ChevronsUpDownIcon aria-hidden="true" />
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner
          align="start"
          sideOffset={4}
          className="z-50 w-max max-w-(--available-width) min-w-[min(var(--anchor-width),var(--available-width))]"
        >
          <Popover.Popup
            data-slot="popover-content"
            aria-label={placeholder}
            onKeyDown={navigateResults}
            initialFocus={(type) =>
              type === "touch" ? true : searchInput.current
            }
            className="flex max-h-(--available-height) flex-col gap-1 rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md"
          >
            <Input
              ref={searchInput}
              aria-label={searchPlaceholder}
              placeholder={searchPlaceholder}
              value={search}
              onChange={(event) => {
                setSearch(event.target.value)
                setSearchCollapsed(new Set())
              }}
            />
            <ScrollArea
              horizontal
              className="grid max-h-64 min-h-0 min-w-0 grid-cols-[minmax(0,1fr)] grid-rows-[minmax(0,1fr)] [&_[data-slot=scroll-area-viewport]]:overscroll-contain"
            >
              {matchingOptions.length ? (
                renderOptions(matchingOptions)
              ) : (
                <p role="status" className="p-2 text-muted-foreground">
                  {emptyText}
                </p>
              )}
            </ScrollArea>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  )
}
