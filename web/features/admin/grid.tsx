import { useState } from "react"
import type { DataGridColumn } from "@/components/data-grid/data-grid"
import { Switch } from "@/components/ui/switch"
import { toast } from "@/components/ui/toast"

export function col<T extends object>(
  id: string,
  header: string,
  read: (item: T) => string | number,
  size = 156
): DataGridColumn<T> {
  return {
    id,
    header,
    accessorFn: read,
    size,
    cell: ({ row }) => (
      <span className="truncate" title={String(read(row.original))}>
        {read(row.original)}
      </span>
    ),
  }
}

export function EnabledSwitch({
  checked,
  disabled,
  label,
  reload,
  update,
}: {
  checked: boolean
  disabled: boolean
  label: string
  reload: () => void
  update: (enabled: boolean) => Promise<unknown>
}) {
  const [pending, setPending] = useState(false)
  async function toggle(enabled: boolean) {
    if (pending || disabled) return
    setPending(true)
    try {
      await update(enabled)
      reload()
    } catch (error) {
      toast.add({
        type: "error",
        title: error instanceof Error ? error.message : "状态更新失败",
      })
    } finally {
      setPending(false)
    }
  }
  return (
    <div className="flex items-center gap-2">
      <Switch
        aria-label={label}
        checked={checked}
        disabled={pending || disabled}
        onCheckedChange={toggle}
      />
      <span>{checked ? "启用" : "停用"}</span>
    </div>
  )
}
