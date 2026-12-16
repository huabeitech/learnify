"use client"

import { useRef, useState, type RefObject } from "react"
import {
  CircleCheck,
  CircleX,
  Info,
  LoaderCircle,
  TriangleAlert,
} from "lucide-react"
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import type { ConfirmOptions } from "./types"
import { checkContent } from "./dialog"

const icons = {
  info: [Info, "text-(--sidebar-primary)"],
  success: [CircleCheck, "text-success"],
  warning: [TriangleAlert, "text-(--message-warning)"],
  error: [CircleX, "text-destructive"],
  danger: [TriangleAlert, "text-destructive"],
} as const

type MessageDialogProps = ConfirmOptions & {
  alert?: boolean
  busy?: boolean
  disabled?: boolean
  error?: string
  wide?: boolean
  onCancel: () => void
  onConfirm: NonNullable<ConfirmOptions["onConfirm"]>
  onDiscard?: () => void
  finalFocus?: RefObject<HTMLElement | null>
}

export function MessageDialog({
  alert = false,
  title,
  content,
  type = "info",
  confirmText = alert ? "知道了" : "确定",
  cancelText = "取消",
  loadingText = "正在处理…",
  busy,
  disabled,
  error,
  wide,
  destructive = type === "danger",
  onConfirm,
  onCancel,
  onDiscard,
  finalFocus,
}: MessageDialogProps) {
  checkContent(content)
  const [pending, setPending] = useState(false)
  const [failure, setFailure] = useState("")
  const lock = useRef(false)
  const cancel = useRef<HTMLButtonElement>(null)
  const [Icon, color] = icons[type]
  const working = busy || pending
  const message = failure || error

  async function submit() {
    if (lock.current || busy || disabled) return
    lock.current = true
    setFailure("")
    try {
      // Run in the click event so opening an exam window retains user activation.
      const result = onConfirm()
      if (result) {
        setPending(true)
        await result
      }
    } catch (reason) {
      setFailure(
        (reason instanceof Error && reason.message) || "操作失败，请重试"
      )
    } finally {
      lock.current = false
      setPending(false)
    }
  }

  return (
    <AlertDialog
      open
      onOpenChange={(open, details) => {
        if (open) return
        if (working || lock.current) details.cancel()
        else onCancel()
      }}
    >
      <AlertDialogContent
        className={wide ? "max-w-[480px]" : "max-w-[420px]"}
        initialFocus={alert ? true : cancel}
        finalFocus={finalFocus}
        aria-busy={working}
      >
        <div className="flex min-h-0 gap-3 overflow-y-auto overscroll-contain">
          <Icon className={cn("size-6 shrink-0", color)} aria-hidden />
          <div className="min-w-0 flex-1 space-y-2 wrap-anywhere">
            <AlertDialogTitle className="text-base leading-6 font-semibold">
              {title?.trim() || (alert ? "提示" : "确认操作")}
            </AlertDialogTitle>
            <AlertDialogDescription className="text-sm leading-[22px] text-balance whitespace-pre-line text-(--answer-feedback-foreground)">
              {content}
            </AlertDialogDescription>
            {message && (
              <p
                role="alert"
                className="text-sm leading-[22px] text-(--message-danger-text)"
              >
                {message === title ? "请稍后重试。" : message}
              </p>
            )}
          </div>
        </div>
        <div className="flex shrink-0 flex-wrap justify-end gap-2 [&_button]:px-3 [&_button]:focus-visible:ring-(--sidebar-primary)/30 max-sm:[&_button]:min-h-11">
          {!alert && (
            <Button
              type="button"
              ref={cancel}
              variant="outline"
              disabled={working}
              onClick={onCancel}
              className="max-sm:flex-1"
            >
              {cancelText}
            </Button>
          )}
          <Button
            type="button"
            focusableWhenDisabled={working}
            disabled={working || disabled}
            onClick={submit}
            className={cn(
              "aria-disabled:pointer-events-none aria-disabled:opacity-60",
              !alert && "max-sm:flex-1",
              destructive &&
                "bg-(--message-danger) text-white hover:bg-(--message-danger)/95 focus-visible:ring-destructive/40"
            )}
          >
            {working && (
              <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
            )}
            {working ? loadingText : confirmText}
          </Button>
          {onDiscard && (
            <Button
              variant="ghost"
              type="button"
              className="text-(--message-danger-text) hover:text-(--message-danger-text) max-sm:w-full sm:order-first sm:mr-auto sm:-ml-3"
              disabled={working}
              onClick={onDiscard}
            >
              放弃修改
            </Button>
          )}
        </div>
      </AlertDialogContent>
    </AlertDialog>
  )
}
