"use client"

import type * as React from "react"
import { useState } from "react"

import { cn } from "@/lib/utils"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"
import { MaximizeIcon, MinimizeIcon, XIcon } from "lucide-react"

export const nestedDialogBackdrop = {
  forceRender: true,
  className: "bg-black/35 supports-backdrop-filter:backdrop-blur-none",
}

const dialogSizeClassName = {
  sm: "max-w-md sm:max-w-md",
  md: "max-w-xl sm:max-w-xl",
  lg: "max-w-2xl sm:max-w-2xl",
  xl: "max-w-4xl sm:max-w-4xl",
  xxl: "max-w-5xl sm:max-w-5xl",
} as const

type ProjectDialogSize = keyof typeof dialogSizeClassName

type ProjectDialogProps = React.ComponentProps<typeof Dialog> & {
  title: React.ReactNode
  description?: React.ReactNode
  size?: ProjectDialogSize
  children: React.ReactNode
  footer?: React.ReactNode
  contentClassName?: string
  headerCenter?: React.ReactNode
  headerActions?: React.ReactNode
  headerClassName?: string
  bodyClassName?: string
  footerClassName?: string
  showCloseButton?: boolean
  closeOnEsc?: boolean
  allowFullscreen?: boolean
  defaultFullscreen?: boolean
  bodyScrollable?: boolean
  backdropProps?: React.ComponentProps<typeof DialogContent>["backdropProps"]
}

function ProjectDialog({
  onOpenChange,
  onOpenChangeComplete,
  title,
  description,
  size = "md",
  children,
  footer,
  contentClassName,
  headerCenter,
  headerActions,
  headerClassName,
  bodyClassName,
  footerClassName,
  showCloseButton = true,
  closeOnEsc = true,
  allowFullscreen = false,
  defaultFullscreen = false,
  bodyScrollable = true,
  backdropProps,
  ...dialogProps
}: ProjectDialogProps) {
  const [fullscreen, setFullscreen] = useState(defaultFullscreen)
  const hasHeaderCenter = headerCenter != null
  const descriptionContent = description ? (
    <DialogDescription>{description}</DialogDescription>
  ) : null

  const handleOpenChange: NonNullable<ProjectDialogProps["onOpenChange"]> = (
    nextOpen,
    details
  ) => {
    if (!nextOpen && !closeOnEsc && details.reason === "escape-key") {
      details.cancel()
      return
    }

    onOpenChange?.(nextOpen, details)
  }

  return (
    <Dialog
      {...dialogProps}
      onOpenChange={handleOpenChange}
      onOpenChangeComplete={(nextOpen) => {
        if (!nextOpen) setFullscreen(defaultFullscreen)
        onOpenChangeComplete?.(nextOpen)
      }}
    >
      <DialogContent
        data-dialog-layout={
          bodyScrollable && !hasHeaderCenter ? "standard" : "custom"
        }
        backdropProps={backdropProps}
        className={cn(
          "flex max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] flex-col gap-0 overflow-hidden p-0",
          !fullscreen && dialogSizeClassName[size],
          hasHeaderCenter && "workspace-editor @container/dialog",
          contentClassName,
          fullscreen &&
            "top-2 left-2 h-[calc(100dvh-16px)] max-h-[calc(100dvh-16px)] w-[calc(100dvw-16px)] max-w-[calc(100dvw-16px)] translate-x-0 translate-y-0 sm:max-w-[calc(100dvw-16px)]"
        )}
        showCloseButton={false}
      >
        {(allowFullscreen || showCloseButton) && (
          <div
            data-slot="project-dialog-controls"
            className={cn(
              "absolute top-2 right-2 z-10 flex items-center gap-1",
              hasHeaderCenter && "top-4 right-4"
            )}
          >
            {allowFullscreen ? (
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                onClick={() => setFullscreen((value) => !value)}
              >
                {fullscreen ? <MinimizeIcon /> : <MaximizeIcon />}
                <span className="sr-only">
                  {fullscreen ? "退出全屏" : "全屏"}
                </span>
              </Button>
            ) : null}
            {showCloseButton ? (
              <DialogClose
                render={<Button type="button" variant="ghost" size="icon-sm" />}
              >
                <XIcon />
                <span className="sr-only">关闭</span>
              </DialogClose>
            ) : null}
          </div>
        )}
        <DialogHeader
          className={cn(
            "shrink-0 px-6 py-3",
            hasHeaderCenter
              ? "grid gap-2 @min-[50rem]/dialog:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] @min-[50rem]/dialog:items-center"
              : [
                  allowFullscreen && showCloseButton && "pr-20",
                  allowFullscreen !== showCloseButton && "pr-12",
                ],
            headerClassName
          )}
        >
          {hasHeaderCenter ? (
            <>
              <div
                className={cn(
                  "flex min-h-9 min-w-0 flex-wrap items-center gap-x-3 gap-y-1 @min-[50rem]/dialog:min-h-0",
                  allowFullscreen && showCloseButton && "pr-24",
                  allowFullscreen !== showCloseButton && "pr-11",
                  "@min-[50rem]/dialog:pr-0"
                )}
              >
                <DialogTitle className="text-lg leading-6 font-semibold">
                  {title}
                </DialogTitle>
                {headerActions}
                {descriptionContent}
              </div>
              <div className="min-w-0 justify-self-center">{headerCenter}</div>
            </>
          ) : (
            <>
              <DialogTitle>{title}</DialogTitle>
              {headerActions}
              {descriptionContent}
            </>
          )}
        </DialogHeader>
        {bodyScrollable ? (
          <div
            className={cn(
              "min-h-0 flex-1 [scrollbar-width:thin] [scrollbar-color:var(--border)_transparent] overflow-y-auto",
              bodyClassName
            )}
          >
            <div data-slot="dialog-body" className="w-full space-y-4 p-6">
              {children}
            </div>
          </div>
        ) : (
          <div className={cn("min-h-0 flex-1", bodyClassName)}>{children}</div>
        )}
        {footer ? (
          <DialogFooter
            className={cn("mx-0 mb-0 shrink-0 px-6 py-4", footerClassName)}
          >
            {footer}
          </DialogFooter>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}

export { ProjectDialog, type ProjectDialogProps, type ProjectDialogSize }
