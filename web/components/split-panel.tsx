"use client"

import {
  useId,
  useRef,
  useState,
  type ComponentPropsWithoutRef,
  type CSSProperties,
  type ReactNode,
} from "react"
import { Separator } from "@/components/ui/separator"
import { cn } from "@/lib/utils"

type SplitPanelProps = ComponentPropsWithoutRef<"div"> & {
  left: ReactNode
  resizeLabel: string
  initialPosition?: number
  minWidth?: number
  maxWidthRatio?: number
}

export function SplitPanel({
  left,
  children,
  resizeLabel,
  initialPosition = 30,
  minWidth = 232,
  maxWidthRatio = 0.55,
  className,
  style,
  ...props
}: SplitPanelProps) {
  const leftId = useId()
  const [position, setPosition] = useState(initialPosition)
  const resizeStart = useRef({ x: 0, position: initialPosition, range: 1 })
  const hasLeftPanel = left != null && left !== false

  return (
    <div
      {...props}
      className={cn(
        "grid size-full grid-rows-[minmax(0,1fr)]",
        hasLeftPanel
          ? "grid-cols-[var(--left-width)_1px_minmax(0,1fr)] max-[850px]:grid-cols-1 max-[850px]:grid-rows-[minmax(0,min(38%,320px))_minmax(0,1fr)]"
          : "grid-cols-1",
        className
      )}
      style={
        {
          ...style,
          "--left-width": `calc(${minWidth}px + (${maxWidthRatio * 100}% - ${minWidth}px) * ${position / 100})`,
        } as CSSProperties
      }
    >
      {hasLeftPanel && (
        <div
          id={leftId}
          className="grid min-h-0 min-w-0 grid-rows-[minmax(0,1fr)]"
        >
          {left}
        </div>
      )}
      {hasLeftPanel && (
        <div
          className="relative z-10 flex cursor-col-resize touch-none items-center justify-center select-none before:absolute before:inset-y-0 before:w-5 max-[850px]:hidden"
          role="separator"
          tabIndex={0}
          aria-label={resizeLabel}
          aria-controls={leftId}
          aria-orientation="vertical"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={Math.round(position)}
          onPointerDown={(event) => {
            if (!event.isPrimary || event.button !== 0) return
            const handle = event.currentTarget
            const workspaceStyle = getComputedStyle(handle.parentElement!)
            const availableWidth =
              parseFloat(workspaceStyle.width) -
              parseFloat(workspaceStyle.paddingLeft) -
              parseFloat(workspaceStyle.paddingRight)
            resizeStart.current = {
              x: event.clientX,
              position: position,
              range: Math.max(1, availableWidth * maxWidthRatio - minWidth),
            }
            handle.setPointerCapture(event.pointerId)
          }}
          onPointerMove={(event) => {
            if (!event.currentTarget.hasPointerCapture(event.pointerId)) return
            const { x, position: initialPosition, range } = resizeStart.current
            const nextPosition =
              initialPosition + ((event.clientX - x) / range) * 100
            setPosition(Math.max(0, Math.min(100, nextPosition)))
          }}
          onKeyDown={(event) => {
            switch (event.key) {
              case "ArrowLeft":
                setPosition((position) => Math.max(0, position - 4))
                break
              case "ArrowRight":
                setPosition((position) => Math.min(100, position + 4))
                break
              case "Home":
                setPosition(0)
                break
              case "End":
                setPosition(100)
                break
              default:
                return
            }
            event.preventDefault()
          }}
        >
          <Separator orientation="vertical" aria-hidden="true" />
          <span
            aria-hidden="true"
            className="pointer-events-none absolute h-6 w-1 rounded-md bg-border"
          />
        </div>
      )}

      {children}
    </div>
  )
}
