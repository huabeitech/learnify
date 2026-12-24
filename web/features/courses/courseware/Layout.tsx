import { useEffect, useRef, useState, type ReactNode } from "react"
import { PanelLeftOpen, PanelLeftClose } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet"
import { cn } from "@/lib/utils"

const defaults = { left: 204, middle: 340, hide: false }
const storage = "learnify.studio.layout"
const clamp = (n: number, low: number, high: number) =>
  Math.max(low, Math.min(high, n))
function initial() {
  try {
    const v = JSON.parse(localStorage.getItem(storage) || "null")
    if (
      Number.isFinite(v?.left) &&
      Number.isFinite(v.middle) &&
      typeof v.hide === "boolean"
    )
      return v as typeof defaults
  } catch {}
  return defaults
}

export function Layout({
  history,
  children,
  preview,
  showPreview,
  drawer,
  setDrawer,
}: {
  history: ReactNode
  children: (opener: ReactNode, compact: boolean) => ReactNode
  preview: ReactNode
  showPreview: boolean
  drawer: boolean
  setDrawer: (v: boolean) => void
}) {
  const area = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(0)
  const [narrow, setNarrow] = useState(false)
  const [pref, set] = useState(initial)
  const [drag, startDrag] = useState<{
    x: number
    a: number
    b: number
  } | null>(null)
  useEffect(() => {
    const small = window.matchMedia("(max-width: 980px)")
    const update = () => setNarrow(small.matches)
    small.addEventListener("change", update)
    update()
    const observer = new ResizeObserver(([e]) =>
      setWidth(Math.floor(e.contentRect.width))
    )
    observer.observe(area.current!)
    return () => {
      observer.disconnect()
      small.removeEventListener("change", update)
    }
  }, [])
  function change(next: typeof defaults) {
    set(next)
    try {
      localStorage.setItem(storage, JSON.stringify(next))
    } catch {}
  }
  const overlay = width < 998,
    compact = narrow || width < 800
  const shown = !overlay && !pref.hide
  const a = shown ? clamp(pref.left, 185, Math.min(380, width - 772)) : 0
  const b = clamp(pref.middle, 320, width - a - 452)
  const toggle = () =>
    overlay ? setDrawer(!drawer) : change({ ...pref, hide: shown })
  function splitter(first: boolean) {
    const min = first ? 185 : 320,
      max = first ? Math.min(380, preview ? a + b - 320 : 380) : width - a - 452
    const name = first ? "调整记录和对话宽度" : "调整对话和预览宽度"
    function move(start: { a: number; b: number }, delta: number) {
      if (first) {
        const left = clamp(start.a + delta, min, max)
        change({
          ...pref,
          left,
          middle: preview ? start.b + start.a - left : pref.middle,
        })
      } else change({ ...pref, middle: clamp(start.b + delta, min, max) })
    }
    return (
      <div
        role="separator"
        aria-orientation="vertical"
        aria-label={name}
        aria-valuemin={min}
        aria-valuemax={max}
        aria-valuenow={first ? a : b}
        tabIndex={0}
        title={name + "，双击恢复默认"}
        className="group relative z-10 flex w-px shrink-0 cursor-col-resize touch-none items-center justify-center bg-border select-none before:absolute before:inset-y-0 before:w-3 hover:bg-primary focus-visible:bg-primary"
        onDoubleClick={() => change({ ...defaults, hide: pref.hide })}
        onKeyDown={(e) => {
          if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
            e.preventDefault()
            move({ a, b }, e.key === "ArrowLeft" ? -16 : 16)
          }
        }}
        onPointerDown={(e) => {
          if (e.button === 0) {
            e.currentTarget.setPointerCapture(e.pointerId)
            startDrag({ x: e.clientX, a, b })
          }
        }}
        onPointerMove={(e) => {
          if (drag && e.currentTarget.hasPointerCapture(e.pointerId))
            move(drag, e.clientX - drag.x)
        }}
        onLostPointerCapture={() => {
          startDrag(null)
        }}
      >
        <div className="h-10 w-1 shrink-0 rounded-xs bg-muted-foreground/35 group-hover:bg-primary group-focus-visible:bg-primary" />
      </div>
    )
  }
  const sidebar = (
    <div className="flex h-full flex-col bg-muted/40 px-3">
      <div className="flex h-14 shrink-0 items-center justify-between pl-2 font-semibold">
        创作记录
        <Button
          variant="ghost"
          size="icon"
          aria-label="收起创作记录"
          onClick={toggle}
        >
          <PanelLeftClose />
        </Button>
      </div>
      {history}
    </div>
  )
  return (
    <div ref={area} className="flex size-full min-h-0 overflow-hidden text-sm">
      {shown && (
        <>
          <aside className="shrink-0" style={{ width: a }}>
            {sidebar}
          </aside>
          {splitter(true)}
        </>
      )}
      {overlay && (
        <Sheet open={drawer} onOpenChange={setDrawer}>
          <SheetContent
            side="left"
            className="w-72 gap-0 p-0 [&>button]:hidden"
          >
            <SheetTitle className="sr-only">创作记录</SheetTitle>
            {sidebar}
          </SheetContent>
        </Sheet>
      )}
      <div
        className={cn(
          "flex min-w-0 flex-col",
          !preview || compact ? "flex-1" : "shrink-0",
          compact && showPreview && preview && "hidden"
        )}
        style={{ width: b }}
      >
        {children(
          !shown && (
            <Button
              variant="ghost"
              size="icon"
              aria-label="展开创作记录"
              onClick={toggle}
            >
              <PanelLeftOpen />
            </Button>
          ),
          compact
        )}
      </div>
      {preview && !compact && splitter(false)}
      {preview && (
        <div
          className={cn(
            "flex min-h-0 min-w-0 flex-1 flex-col",
            !compact && "[&_.return-chat]:hidden",
            compact && !showPreview && "hidden"
          )}
        >
          {preview}
        </div>
      )}
    </div>
  )
}
