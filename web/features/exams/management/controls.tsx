import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

export function ExamSelect<T extends string>({
  value,
  options,
  label,
  change,
  disabled,
}: {
  value: T
  options: Record<T, string>
  label: string
  change: (value: T) => void
  disabled?: boolean
}) {
  return (
    <Select
      value={value}
      disabled={disabled}
      onValueChange={(next) => next != null && change(next as T)}
    >
      <SelectTrigger aria-label={label}>
        <SelectValue>{options[value]}</SelectValue>
      </SelectTrigger>
      <SelectContent>
        <SelectGroup>
          {(Object.entries(options) as [T, string][]).map(([key, title]) => (
            <SelectItem key={key} value={key}>
              {title}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
    </Select>
  )
}
