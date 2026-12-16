import type { ComponentProps, ReactNode } from "react"
import { ChevronRight, type LucideIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

type WorkspaceTreeNodeProps = Omit<ComponentProps<"div">, "children"> & {
  label: string
  icon: LucideIcon
  selected: boolean
  branch?: { expanded: boolean; onToggle: () => void }
  selectProps: ComponentProps<typeof Button>
  actions?: ReactNode
  suffix?: ReactNode
  children?: ReactNode
  dropPlacement?: "before" | "after" | "inside"
}

export function WorkspaceTreeNode({
  label,
  icon: Icon,
  selected,
  branch,
  selectProps,
  actions,
  suffix,
  children,
  dropPlacement,
  className,
  ...props
}: WorkspaceTreeNodeProps) {
  return (
    <li>
      <div
        {...props}
        className={cn(
          "relative flex min-w-0 items-center gap-0.5 rounded-md",
          dropPlacement === "before" &&
            "shadow-[inset_0_2px_var(--color-primary)]",
          dropPlacement === "after" &&
            "shadow-[inset_0_-2px_var(--color-primary)]",
          dropPlacement === "inside" && "ring-1 ring-primary ring-inset",
          className
        )}
      >
        {branch ? (
          <Button
            variant="ghost"
            size="icon-sm"
            aria-expanded={branch.expanded}
            aria-label={`${branch.expanded ? "折叠" : "展开"}${label}`}
            onClick={branch.onToggle}
          >
            <ChevronRight className={cn(branch.expanded && "rotate-90")} />
          </Button>
        ) : (
          <span aria-hidden className="w-7 shrink-0" />
        )}
        <Button
          variant={selected ? "secondary" : "ghost"}
          className="min-w-0 flex-1 justify-start"
          aria-pressed={selected}
          {...selectProps}
        >
          <Icon data-icon="inline-start" />
          <span className="truncate">{label}</span>
          {suffix}
        </Button>
        {actions}
      </div>
      {branch?.expanded && children && (
        <div className="ml-3 border-l pl-1">{children}</div>
      )}
    </li>
  )
}
