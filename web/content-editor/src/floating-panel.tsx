import {
  autoUpdate,
  computePosition,
  flip,
  hide,
  offset,
  shift,
  size,
  type Placement,
  type ReferenceElement,
} from "@floating-ui/dom"
import { useLayoutEffect, useRef, type ReactNode } from "react"

// A manual popover stays inside the editor's DOM and theme while escaping scroll clipping.
export function FloatingPanel({
  anchor,
  placement,
  label,
  className = "",
  children,
  focusOnOpen = false,
}: {
  anchor: ReferenceElement
  placement: Placement
  label: string
  className?: string
  focusOnOpen?: boolean
  children: ReactNode
}) {
  const ref = useRef<HTMLDivElement>(null)
  const focused = useRef(false)
  useLayoutEffect(() => {
    const el = ref.current!
    el.showPopover?.()
    return () => {
      el.hidePopover?.()
    }
  }, [])
  useLayoutEffect(() => {
    const el = ref.current!
    let active = true
    const update = async () => {
      const { x, y, middlewareData } = await computePosition(anchor, el, {
        strategy: "fixed",
        placement,
        middleware: [
          offset(6),
          flip({ padding: 8 }),
          shift({ padding: 8 }),
          size({
            padding: 8,
            apply: ({ availableHeight }) => {
              el.style.maxHeight = Math.max(0, availableHeight) + "px"
            },
          }),
          hide(),
        ],
      })
      if (!active) return
      Object.assign(el.style, {
        left: x + "px",
        top: y + "px",
        visibility: middlewareData.hide?.referenceHidden ? "hidden" : "visible",
      })
      if (
        focusOnOpen &&
        !focused.current &&
        !middlewareData.hide?.referenceHidden
      ) {
        focused.current = true
        const first =
          el.querySelector<HTMLElement>("[data-initial-focus]") ??
          el.querySelector<HTMLElement>("button")
        first?.focus({ preventScroll: true })
      }
    }
    const stop = autoUpdate(anchor, el, update)
    return () => {
      active = false
      stop()
    }
  }, [anchor, placement, focusOnOpen])
  return (
    <div
      ref={ref}
      popover="manual"
      role="group"
      aria-label={label}
      className={"ce-panel " + className}
    >
      {children}
    </div>
  )
}
