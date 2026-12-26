import { FieldText } from "./field-text"
import { useEffect, useRef, useState, type PointerEvent } from "react"
import { PageArt } from "./art"
import type { Issue } from "./types"
import { dimensions, type Item, type Sheet } from "./layout"
export const clamp = (v: number, min: number, max: number) =>
  Math.max(min, Math.min(max, v))
export function bounded(p: Sheet, e: Item) {
  const [w, h] = dimensions(p)
  const qr = e.kind === "qr"
  const width = clamp(e.w, qr ? 100 : 8, qr ? Math.min(w, h) : w),
    height = qr ? width : clamp(e.h, 8, h)
  return {
    ...e,
    w: width,
    h: height,
    x: clamp(e.x, 0, w - width),
    y: clamp(e.y, 0, h - height),
  }
}
function snap(
  value: number,
  length: number,
  total: number,
  others: number[],
  threshold: number
) {
  for (const target of [total / 2, 0, total, ...others]) {
    for (const edge of [length / 2, 0, length]) {
      if (Math.abs(value + edge - target) < threshold)
        return { pos: target - edge, guide: target }
    }
  }
  return { pos: value, guide: undefined }
}
type Props = {
  row: Issue
  sheet: Sheet
  index: number
  active: number
  select: (i: number) => void
  update: (i: number, item: Item) => void
  zoom: number
  edit: (i: number) => void
}
export function Stage({
  row,
  sheet,
  index,
  active,
  select,
  update,
  zoom,
  edit,
}: Props) {
  const [w, h] = dimensions(sheet)
  const area = useRef<HTMLDivElement>(null)
  const board = useRef<HTMLDivElement>(null)
  const [typing, type] = useState(-1)
  const [fit, setFit] = useState(720)
  const [overflow, report] = useState(false)
  const [move, setMove] = useState<{
    i: number
    item: Item
    x?: number
    y?: number
  }>()
  const drag = useRef<{
    x: number
    y: number
    i: number
    resize: boolean
    item: Item
  } | null>(null)
  useEffect(() => {
    const el = area.current!
    const observer = new ResizeObserver(() =>
      setFit(
        Math.max(
          150,
          Math.min(el.clientWidth - 42, ((el.clientHeight - 48) * w) / h)
        )
      )
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [w, h])
  const width = fit * zoom
  function start(e: PointerEvent, i: number, item: Item, resize = false) {
    e.stopPropagation()
    select(i)
    e.currentTarget.setPointerCapture(e.pointerId)
    drag.current = { i, item, resize, x: e.clientX, y: e.clientY }
  }
  function moving(e: PointerEvent) {
    const d = drag.current
    if (!d) return
    const k = w / board.current!.getBoundingClientRect().width
    const dx = (e.clientX - d.x) * k,
      dy = (e.clientY - d.y) * k
    const { item: t, i } = d
    if (d.resize) {
      const ratio = t.w / t.h
      const fixed = t.kind !== "text" && !e.altKey
      const width = clamp(
        t.w + dx,
        t.kind === "qr" ? 100 : 8,
        Math.min(w - t.x, fixed ? (h - t.y) * ratio : Infinity)
      )
      setMove({
        i,
        item: bounded(sheet, {
          ...t,
          w: width,
          h: fixed ? width / ratio : Math.min(h - t.y, t.h + dy),
        }),
      })
    } else {
      const others = sheet.elements.filter((o, j) => !o.hidden && j !== i)
      const x = snap(
        t.x + dx,
        t.w,
        w,
        others.flatMap((o) => [o.x, o.x + o.w / 2, o.x + o.w]),
        e.altKey ? 0 : k * 5
      )
      const y = snap(
        t.y + dy,
        t.h,
        h,
        others.flatMap((o) => [o.y, o.y + o.h / 2, o.y + o.h]),
        e.altKey ? 0 : k * 5
      )
      setMove({
        i,
        item: bounded(sheet, { ...t, x: x.pos, y: y.pos }),
        x: x.guide,
        y: y.guide,
      })
    }
  }
  function open(i: number) {
    if (sheet.elements[i].kind === "text" && window.innerWidth >= 1050) {
      select(i)
      type(i)
    } else edit(i)
  }
  const view = move
    ? {
        ...row,
        proof: {
          ...row.proof,
          pages: row.proof.pages?.map((p, j) =>
            j === index
              ? {
                  ...p,
                  elements: p.elements.map((t, i) =>
                    move.i === i ? move.item : t
                  ),
                }
              : p
          ),
        },
      }
    : row
  return (
    <div
      ref={area}
      className="studio-area relative flex min-h-0 min-w-0 overflow-auto"
      onPointerDown={() => select(-1)}
    >
      <div className="m-auto shrink-0 p-4">
        <div
          ref={board}
          className="relative bg-white shadow-lg"
          style={{ width }}
          onPointerMove={moving}
          onPointerCancel={() => {
            drag.current = null
            setMove(undefined)
          }}
          onPointerUp={() => {
            if (move) update(move.i, move.item)
            drag.current = null
            setMove(undefined)
          }}
        >
          <PageArt row={view} index={index} report={report} />
          {sheet.elements.map((original, i) => {
            const t = move?.i === i ? move.item : original
            if (t.hidden || t.locked) return null
            if (typing === i && active === i && t.kind === "text")
              return (
                <div
                  key={i}
                  tabIndex={-1}
                  onPointerDown={(e) => e.stopPropagation()}
                  className="studio-inline"
                  style={{
                    left: (t.x / w) * 100 + "%",
                    top: (t.y / h) * 100 + "%",
                    width: (t.w / w) * 100 + "%",
                    height: (t.h / h) * 100 + "%",
                    fontSize: clamp(((t.size || 40) * width) / w, 14, 38),
                    color: t.color,
                    textAlign: t.align,
                  }}
                >
                  <FieldText
                    inline
                    item={t}
                    change={(v) => update(i, { ...t, ...v })}
                    finish={() => type(-1)}
                  />
                </div>
              )
            return (
              <div
                key={i}
                role="button"
                tabIndex={0}
                aria-label={
                  "编辑元素 " +
                  (t.kind === "text"
                    ? t.value
                    : t.kind === "qr"
                      ? "查验码"
                      : "图片")
                }
                className={
                  "absolute cursor-move touch-none select-none hover:outline-1 hover:outline-emerald-500 " +
                  (active === i ? "z-10 outline-2 outline-emerald-600" : "")
                }
                style={{
                  left: (t.x / w) * 100 + "%",
                  top: (t.y / h) * 100 + "%",
                  width: (t.w / w) * 100 + "%",
                  height: (t.h / h) * 100 + "%",
                }}
                onPointerDown={(e) => start(e, i, t)}
                onDoubleClick={() => open(i)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") open(i)
                }}
              >
                {active === i && (
                  <span
                    aria-label="调整元素大小"
                    className="absolute -right-2 -bottom-2 size-4 cursor-nwse-resize rounded-full border-2 border-emerald-600 bg-white shadow"
                    onPointerDown={(e) => start(e, i, t, true)}
                  />
                )}
              </div>
            )
          })}
          {move?.x !== undefined && (
            <div
              className="pointer-events-none absolute inset-y-0 border-l border-fuchsia-500"
              style={{ left: (move.x / w) * 100 + "%" }}
            />
          )}
          {move?.y !== undefined && (
            <div
              className="pointer-events-none absolute inset-x-0 border-t border-fuchsia-500"
              style={{ top: (move.y / h) * 100 + "%" }}
            />
          )}
        </div>
        {overflow && (
          <p
            role="alert"
            className="bg-background text-center text-xs text-destructive"
          >
            文字溢出，请放大文本框或精简内容
          </p>
        )}
      </div>
    </div>
  )
}
