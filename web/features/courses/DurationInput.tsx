import { Input } from "@/components/ui/input"

export function DurationInput({
  value,
  onChange,
}: {
  value: number
  onChange: (seconds: number) => void
}) {
  return (
    <Input
      type="number"
      className="w-24"
      aria-label="学习时长（分钟）"
      min={1}
      step={1}
      defaultValue={value / 60}
      title="请输入大于零的整数分钟"
      onInvalid={(e) =>
        e.currentTarget.setCustomValidity("请输入大于零的整数分钟")
      }
      onChange={(e) => {
        e.target.setCustomValidity("")
        const n = e.target.valueAsNumber
        if (Number.isSafeInteger(n) && n > 0 && Number.isSafeInteger(n * 60))
          onChange(n * 60)
      }}
      onBlur={(e) => {
        if (!e.target.validity.valid || !e.target.value) {
          e.target.value = String(value / 60)
          e.target.setCustomValidity("")
        }
      }}
    />
  )
}
