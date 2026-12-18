import { createContext, useContext, useId } from "react"

export const WatermarkContext = createContext<string | undefined>(undefined)

export function Watermark() {
  const id = useId()
  const label = useContext(WatermarkContext)
  if (!label) return null
  return (
    <svg
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 z-10 size-full select-none"
    >
      <defs>
        <pattern
          id={id}
          width="232"
          height="122"
          patternUnits="userSpaceOnUse"
          patternTransform="rotate(-20)"
        >
          <text x="12" y="48" className="fill-foreground/10 text-sm">
            {label}
          </text>
        </pattern>
      </defs>
      <rect width="100%" height="100%" fill={`url(#${id})`} />
    </svg>
  )
}
