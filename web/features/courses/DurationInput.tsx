import { useState } from "react"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group"
import { Clock3 } from "lucide-react"

export function DurationInput({
  id,
  value,
  onChange,
}: {
  id: string
  value: number
  onChange: (seconds: number) => void
}) {
  const [editing, setEditing] = useState<string>()
  return (
    <InputGroup className="h-11 md:h-10">
      <InputGroupAddon>
        <Clock3 />
      </InputGroupAddon>
      <InputGroupInput
        id={id}
        type="number"
        className="text-base tabular-nums md:text-sm"
        aria-label="学习时长（分钟）"
        min={1}
        step={1}
        value={editing ?? value / 60}
        onBlur={() => setEditing(undefined)}
        onFocus={(e) => e.target.select()}
        title="请输入大于零的整数分钟"
        onChange={(e) => {
          setEditing(e.currentTarget.value)
          const minutes = e.currentTarget.valueAsNumber
          if (
            Number.isSafeInteger(minutes * 60) &&
            Number.isInteger(minutes) &&
            minutes > 0
          )
            onChange(minutes * 60)
        }}
      />
      <InputGroupAddon align="inline-end">分钟</InputGroupAddon>
    </InputGroup>
  )
}
