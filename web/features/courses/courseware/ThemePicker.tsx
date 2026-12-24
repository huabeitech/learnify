import { Check } from "lucide-react"
import { themes, type Theme } from "./data"
export function ThemePicker({
  value,
  onChange,
}: {
  value: Theme
  onChange: (theme: Theme) => void
}) {
  return (
    <div
      role="group"
      aria-label="课件主题"
      className="flex flex-wrap items-center gap-2 text-xs"
    >
      <span className="text-muted-foreground">主题 · {themes[value][0]}</span>
      {(Object.keys(themes) as Theme[]).map((t) => (
        <button
          type="button"
          aria-label={themes[t][0]}
          aria-pressed={value === t}
          title={themes[t][0]}
          key={t}
          onClick={() => onChange(t)}
          style={{ backgroundColor: themes[t][1] }}
          className="grid size-7 place-items-center rounded-md text-white hover:opacity-85 aria-pressed:ring-2 aria-pressed:ring-ring aria-pressed:ring-offset-1"
        >
          {value === t && <Check className="size-4" />}
        </button>
      ))}
    </div>
  )
}
