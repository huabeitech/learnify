"use client"

import { AlertDialog as Primitive } from "@base-ui/react/alert-dialog"
import { cn } from "@/lib/utils"

export const AlertDialog = Primitive.Root
export const AlertDialogTitle = Primitive.Title
export const AlertDialogDescription = Primitive.Description

export function AlertDialogContent({
  className,
  ...props
}: Primitive.Popup.Props) {
  return (
    <Primitive.Portal>
      <Primitive.Backdrop
        forceRender
        className="fixed inset-0 z-50 bg-(--message-overlay) motion-safe:duration-100 motion-safe:data-open:animate-in motion-safe:data-open:fade-in-0"
      />
      <Primitive.Popup
        data-slot="alert-dialog-content"
        className={cn(
          "fixed top-1/2 left-1/2 z-50 flex max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] -translate-x-1/2 -translate-y-1/2 flex-col gap-6 overflow-y-auto rounded-md bg-popover p-5 text-popover-foreground shadow-lg ring-1 ring-foreground/10 outline-none motion-safe:duration-100 sm:p-6 motion-safe:data-open:animate-in motion-safe:data-open:fade-in-0 motion-safe:data-open:zoom-in-95",
          className
        )}
        {...props}
      />
    </Primitive.Portal>
  )
}
