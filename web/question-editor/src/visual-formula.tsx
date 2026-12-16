import { useEffect, useRef, useState, type RefObject } from "react"
import type { MathfieldElement } from "mathlive"

const templates = [
  ["分式", "ᵃ⁄ᵦ", "\\frac{#0}{#?}"],
  ["根号", "√", "\\sqrt{#0}"],
  ["上标", "xⁿ", "^{#0}"],
  ["下标", "xₙ", "_{#0}"],
  ["求和", "∑", "\\sum_{#?}^{#?}"],
  ["积分", "∫", "\\int_{#?}^{#?}"],
] as const

export interface VisualFormulaHandle {
  readLatex: () => string
  focus: () => void
}

export function VisualFormula({
  initialValue,
  fieldRef,
  onEdit,
}: {
  initialValue: string
  fieldRef: RefObject<VisualFormulaHandle | null>
  onEdit: () => void
}) {
  const mathfield = useRef<MathfieldElement | null>(null)
  const host = useRef<HTMLDivElement>(null)
  const keys = useRef<HTMLDivElement>(null)
  const [initial] = useState(initialValue)
  const [status, setStatus] = useState<"loading" | "ready" | "error">("loading")
  useEffect(() => {
    let cancelled = false
    let cleanup: (() => void) | undefined
    import("./mathlive-runtime")
      .then(({ createMathfield }) => {
        if (cancelled) return
        const field = createMathfield()
        field.mathVirtualKeyboardPolicy = "manual"
        field.setAttribute("aria-label", "公式编辑区")
        field.setValue(initial, { silenceNotifications: true })
        const container = keys.current!
        const keyboard = window.mathVirtualKeyboard
        const previous = keyboard.container
        keyboard.container = container
        host.current!.appendChild(field)
        field.menuItems = []
        mathfield.current = field
        // MathLive may normalize an imported LaTeX expression on mount.
        const normalized = field.value
        fieldRef.current = {
          readLatex: () => (field.value === normalized ? initial : field.value),
          focus: () => {
            HTMLElement.prototype.focus.call(field)
            field.focus()
          },
        }
        field.addEventListener("input", onEdit)
        setStatus("ready")
        if (field.closest("dialog")?.contains(document.activeElement))
          field.focus()
        cleanup = () => {
          field.removeEventListener("input", onEdit)
          if (keyboard.container === container) {
            keyboard.hide()
            keyboard.container = previous
          }
          mathfield.current = null
          fieldRef.current = null
          field.remove()
        }
      })
      .catch(() => {
        if (!cancelled) setStatus("error")
      })
    return () => {
      cancelled = true
      cleanup?.()
    }
  }, [initial, fieldRef, onEdit])
  return (
    <div className="qe-visual-formula">
      <div className="qe-formula-tools" role="group" aria-label="常用公式结构">
        {templates.map(([label, symbol, fragment]) => (
          <button
            key={label}
            type="button"
            title={label}
            aria-label={label}
            disabled={status !== "ready"}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => {
              const field = mathfield.current
              if (field) {
                field.focus()
                field.insert(fragment, {
                  format: "latex",
                  selectionMode: "placeholder",
                })
              }
            }}
          >
            <span aria-hidden="true">{symbol}</span>
            {label}
          </button>
        ))}
      </div>
      <div ref={host} className="qe-math-host" />
      {status === "loading" && <span role="status">正在加载公式编辑器…</span>}
      {status === "error" && (
        <span role="alert">
          公式编辑器加载失败，可切换到 LaTeX 源码继续编辑。
        </span>
      )}
      <div ref={keys} className="qe-math-keys" />
    </div>
  )
}
