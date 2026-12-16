import type { ReactElement } from "react"

export type DialogOptions = {
  title?: string
  content: string | ReactElement
  type?: "info" | "success" | "warning" | "error" | "danger"
  confirmText?: string
}

export type ConfirmOptions = DialogOptions & {
  destructive?: boolean
  cancelText?: string
  loadingText?: string
  onConfirm?: () => void | Promise<void>
}
