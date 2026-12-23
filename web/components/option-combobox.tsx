"use client"

import { Combobox } from "@base-ui/react/combobox"
import { CheckIcon, ChevronsUpDownIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

export type ComboboxOption = {
  value: string
  label: string
  disabled?: boolean
}
type OptionComboboxProps = {
  id?: string
  options: ComboboxOption[]
  placeholder: string
  searchPlaceholder?: string
  emptyText?: string
  disabled?: boolean
} & (
  | { multiple?: false; value: string; onChange: (value: string) => void }
  | {
      multiple: true
      values: string[]
      onValuesChange: (values: string[]) => void
    }
)

export function OptionCombobox(props: OptionComboboxProps) {
  const labels = new Map(
    props.options.map((option) => [option.value, option.label])
  )
  const selection = props.multiple ? props.values : [props.value]
  const selected = selection.filter((value) => labels.has(value))
  const content = (
    <>
      <Combobox.Trigger
        id={props.id}
        render={
          <Button
            type="button"
            variant="outline"
            className="w-full justify-between font-normal"
          />
        }
      >
        <span className="truncate">
          {selected.length > 1
            ? `已选择 ${selected.length} 项`
            : (labels.get(selected[0]) ?? props.placeholder)}
        </span>
        <ChevronsUpDownIcon aria-hidden="true" />
      </Combobox.Trigger>
      <Combobox.Portal>
        <Combobox.Positioner
          sideOffset={4}
          className="z-50 w-(--anchor-width) max-w-(--available-width)"
        >
          <Combobox.Popup
            data-slot="popover-content"
            className="rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md"
          >
            <Combobox.Input
              render={<Input />}
              placeholder={props.searchPlaceholder ?? "搜索选项"}
              aria-label={props.searchPlaceholder ?? "搜索选项"}
            />
            <Combobox.Empty className="p-2 text-muted-foreground empty:hidden">
              {props.emptyText ?? "无匹配选项"}
            </Combobox.Empty>
            <Combobox.List className="max-h-[min(16rem,calc(var(--available-height)-3rem))] overflow-y-auto">
              {(option: ComboboxOption) => (
                <Combobox.Item
                  key={option.value}
                  value={option.value}
                  disabled={option.disabled}
                  className="flex items-center justify-between rounded-sm px-2 py-1.5 data-highlighted:bg-accent data-disabled:opacity-50"
                >
                  {option.label}
                  <Combobox.ItemIndicator>
                    <CheckIcon className="size-4" />
                  </Combobox.ItemIndicator>
                </Combobox.Item>
              )}
            </Combobox.List>
          </Combobox.Popup>
        </Combobox.Positioner>
      </Combobox.Portal>
    </>
  )
  const common = {
    items: props.options,
    disabled: props.disabled,
    itemToStringLabel: (value: string) => labels.get(value) ?? value,
    filter: (option: ComboboxOption, query: string) =>
      (option.label + " " + option.value)
        .toLocaleLowerCase()
        .includes(query.trim().toLocaleLowerCase()),
  }
  return props.multiple ? (
    <Combobox.Root<string, true, ComboboxOption>
      {...common}
      multiple
      value={props.values}
      onValueChange={props.onValuesChange}
    >
      {content}
    </Combobox.Root>
  ) : (
    <Combobox.Root<string, false, ComboboxOption>
      {...common}
      value={props.value}
      onValueChange={(value) => {
        if (value !== null) props.onChange(value)
      }}
    >
      {content}
    </Combobox.Root>
  )
}
