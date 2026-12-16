import {
  type ReactNode,
  type RefObject,
  useId,
  useLayoutEffect,
  useRef,
} from "react"
import { X } from "lucide-react"

interface EditorDialogProps {
  title: string
  icon?: ReactNode
  layout?: "single" | "split"
  confirmLabel: string
  initialFocus: RefObject<HTMLElement | null>
  /** Return false to keep the dialog open for correction. */
  onConfirm: () => boolean
  onClose: (confirmed: boolean) => void
  children: ReactNode
}

export function EditorDialog({
  title,
  icon,
  layout = "single",
  confirmLabel,
  initialFocus,
  onConfirm,
  onClose,
  children,
}: EditorDialogProps) {
  const dialog = useRef<HTMLDialogElement>(null)
  const titleId = useId()
  useLayoutEffect(() => {
    const element = dialog.current!
    element.showModal()
    initialFocus.current?.focus()
    return () => element.close()
  }, [initialFocus])

  function close(confirmed: boolean) {
    dialog.current?.close()
    onClose(confirmed)
  }
  function confirm() {
    if (onConfirm()) close(true)
  }
  return (
    <dialog
      ref={dialog}
      className="qe-dialog"
      data-layout={layout}
      aria-labelledby={titleId}
      onCancel={(event) => {
        event.preventDefault()
        close(false)
      }}
      onKeyDownCapture={(event) => {
        if (
          event.nativeEvent.isComposing ||
          event.nativeEvent.keyCode === 229 ||
          event.defaultPrevented
        )
          return
        if (event.key === "Escape") {
          event.preventDefault()
          event.stopPropagation()
          close(false)
        } else if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
          event.preventDefault()
          event.stopPropagation()
          confirm()
        }
      }}
    >
      <div className="qe-dialog-heading">
        <h2 id={titleId}>
          {icon && (
            <span className="qe-dialog-icon" aria-hidden="true">
              {icon}
            </span>
          )}
          {title}
        </h2>
        <button
          type="button"
          aria-label="关闭弹窗"
          onClick={() => close(false)}
        >
          <X size={18} />
        </button>
      </div>
      <div className="qe-dialog-body">{children}</div>
      <div className="qe-dialog-footer">
        <button type="button" onClick={() => close(false)}>
          取消
        </button>
        <button type="button" className="qe-save" onClick={confirm}>
          {confirmLabel}
        </button>
      </div>
    </dialog>
  )
}
