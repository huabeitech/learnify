import { useRef } from "react"
import { Upload as Icon } from "lucide-react"
import { compress } from "./paint"
export function Upload({
  apply,
  fail,
  label,
  background = false,
}: {
  apply: (value: string) => void
  fail: (message: string) => void
  label: string
  background?: boolean
}) {
  const ref = useRef<HTMLInputElement>(null)
  return (
    <>
      <button className="w-full border" onClick={() => ref.current?.click()}>
        <Icon />
        {label}
      </button>
      <input
        hidden
        ref={ref}
        type="file"
        accept="image/png,image/jpeg,image/webp"
        aria-label={label}
        onChange={async (e) => {
          const file = e.target.files?.[0]
          e.target.value = ""
          if (!file) return
          try {
            apply(await compress(file, background))
          } catch (err) {
            fail((err as Error).message)
          }
        }}
      />
    </>
  )
}
