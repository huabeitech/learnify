import { useEffect, useRef } from "react"
import type { Item } from "./layout"
import { variables } from "./types"
export function FieldText({
  item,
  change,
  inline = false,
  finish,
}: {
  inline?: boolean
  finish?: () => void
  item: Item
  change: (v: Partial<Item>) => void
}) {
  const ref = useRef<HTMLTextAreaElement>(null)
  useEffect(() => {
    if (!inline) return
    // Wait for the modal to finish restoring focus after replacing the canvas handle.
    const frame = requestAnimationFrame(() => ref.current?.focus())
    return () => cancelAnimationFrame(frame)
  }, [inline])
  function replace(value: string) {
    const input = ref.current!
    let start = input.selectionStart,
      end = input.selectionEnd
    for (const m of item.value.matchAll(/【[^】]*】/g)) {
      const from = m.index,
        to = from + m[0].length
      if (start > from && start < to) start = from
      if (end > from && end < to) end = to
    }
    change({
      value: item.value.slice(0, start) + value + item.value.slice(end),
    })
    requestAnimationFrame(() => {
      input.focus()
      input.setSelectionRange(start + value.length, start + value.length)
    })
  }
  const input = (
    <textarea
      aria-label={inline ? "画布文字" : "文字内容"}
      onBlur={finish}

      onFocus={(e) => {
        if (inline) e.target.select()
      }}
      ref={ref}
      rows={3}
      maxLength={800}
      value={item.value}
      onChange={(e) => change({ value: e.target.value })}
      onSelect={(e) => {
        const input = e.currentTarget
        for (const m of item.value.matchAll(/【[^】]*】/g)) {
          const from = m.index,
            to = from + m[0].length
          const a = input.selectionStart,
            b = input.selectionEnd
          if ((a > from && a < to) || (b > from && b < to))
            input.setSelectionRange(Math.min(a, from), Math.max(b, to))
        }
      }}
      onKeyDown={(e) => {
        if (inline && e.key === "Escape") {
          e.preventDefault()
          e.stopPropagation()
          finish?.()
          return
        }
        const input = e.currentTarget
        if (input.selectionStart !== input.selectionEnd) return
        const i = input.selectionStart
        const token =
          e.key === "Backspace"
            ? item.value.slice(0, i).match(/【[^】]*】$/)?.[0]
            : e.key === "Delete"
              ? item.value.slice(i).match(/^【[^】]*】/)?.[0]
              : null
        if (token) {
          e.preventDefault()
          const start = e.key === "Delete" ? i : i - token.length
          input.setSelectionRange(start, start + token.length)
          replace("")
        }
      }}
    />
  )
  if (inline) return input
  return (
    <>
      <label>文字内容{input}</label>
      <select
        aria-label="插入动态字段"
        value=""
        onChange={(e) => replace("【" + e.target.value + "】")}
      >
        <option value="">＋ 插入动态字段</option>
        {variables.map((v) => (
          <option key={v}>{v}</option>
        ))}
      </select>
      {item.value.match(/【(达标日期|颁发日期|有效期至)】/) && (
        <label>
          日期格式
          <select
            value={item.dateFormat || "iso"}
            onChange={(e) => change({ dateFormat: e.target.value })}
          >
            <option value="iso">2027-01-15</option>
            <option value="cn">2027年1月15日</option>
            <option value="dot">2027.01.15</option>
            <option value="han">二〇二七年一月十五日</option>
          </select>
        </label>
      )}
    </>
  )
}
