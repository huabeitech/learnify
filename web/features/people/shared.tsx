"use client"

import {
  ValidatedForm,
  ValidatedField,
  type TextFormSchema,
} from "@/components/validated-form"

import { toast } from "@/components/ui/toast"
import { useState, type FormEvent, type ReactNode } from "react"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { cn } from "@/lib/utils"
import { ScrollArea } from "@/components/ui/scroll-area"
import { SplitPanel } from "@/components/split-panel"
import { Skeleton } from "@/components/ui/skeleton"

export {
  useResource,
  useDashboardPagedList as usePaged,
} from "@/hooks/use-dashboard-paged-list"
export { Pager, ReadError } from "@/components/dashboard/list/list-feedback"

export function Loading() {
  return <Skeleton className="h-16 w-full" aria-label="正在加载" />
}

export function Workspace({
  side,
  children,
  label,
}: {
  side: ReactNode
  children?: ReactNode
  label: string
}) {
  if (!children)
    return (
      <div className="dashboard-list-side h-full min-h-0 w-full max-w-sm">
        {side}
      </div>
    )
  return (
    <SplitPanel
      left={<div className="dashboard-list-side min-h-0 min-w-0">{side}</div>}
      className="max-[850px]:grid-rows-[minmax(0,min(28%,180px))_minmax(0,1fr)]"
      resizeLabel={label}
      minWidth={176}
    >
      <ScrollArea
        horizontal
        className="h-full min-h-0 min-w-0 [&_[data-slot=scroll-area-viewport]]:overscroll-contain"
      >
        {children}
      </ScrollArea>
    </SplitPanel>
  )
}

export function TextField({
  label,
  name,
  revalidate,
  ...props
}: React.ComponentProps<typeof Input> & {
  label: string
  name: string
  revalidate?: string[]
}) {
  return (
    <ValidatedField name={name} revalidate={revalidate}>
      {(input) => (
        <>
          <FieldLabel htmlFor={name}>{label}</FieldLabel>
          <Input id={name} {...props} {...input} />
        </>
      )}
    </ValidatedField>
  )
}

export const formText = (form: FormData, name: string) =>
  String(form.get(name) ?? "")

export function PasswordFields({ label }: { label: string }) {
  return (
    <>
      <TextField
        label={label}
        name="password"
        revalidate={["confirmPassword"]}
        type="password"
        minLength={8}
        pattern="(?=.*[A-Za-z])(?=.*[0-9]).+"
        autoComplete="new-password"
        required
      />
      <TextField
        label={`确认${label}`}
        name="confirmPassword"
        type="password"
        autoComplete="new-password"
        required
      />
    </>
  )
}

export function ActionDialog({
  title,
  description,
  close,
  children,
  submit,
  action,
  schema,
}: {
  title: string
  description?: string
  close: () => void
  children?: ReactNode
  submit?: string
  schema?: TextFormSchema
  action: (form: FormData) => Promise<void>
}) {
  const [busy, setBusy] = useState(false)
  async function save(form: FormData) {
    if (busy) return
    setBusy(true)
    try {
      await action(form)
      close()
    } catch (error) {
      if (schema) throw error
      toast.add({
        type: "error",
        title: error instanceof Error ? error.message : "操作失败，请重试",
      })
    } finally {
      setBusy(false)
    }
  }
  const content = (
    <>
      <div data-slot="dialog-body" className="min-h-0 overflow-auto p-1">
        <fieldset className="min-w-0" disabled={busy}>
          <FieldGroup>{children}</FieldGroup>
        </fieldset>
      </div>
      <DialogFooter>
        <Button type="button" variant="outline" disabled={busy} onClick={close}>
          取消
        </Button>
        <Button type="submit" disabled={busy}>
          {busy ? "正在提交…" : (submit ?? "保存")}
        </Button>
      </DialogFooter>
    </>
  )
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !busy) close()
      }}
    >
      <DialogContent
        data-dialog-layout="standard"
        showCloseButton={!busy}
        className="max-h-[calc(100dvh-2rem)] sm:max-w-lg"
      >
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description && <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        {schema ? (
          <ValidatedForm
            schema={schema}
            save={save}
            method="post"
            className="flex min-h-0 flex-col gap-4"
          >
            {content}
          </ValidatedForm>
        ) : (
          <form
            method="post"
            onSubmit={(event: FormEvent<HTMLFormElement>) => {
              event.preventDefault()
              void save(new FormData(event.currentTarget))
            }}
            className="flex min-h-0 flex-col gap-4"
          >
            {content}
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}

export function ReadDialog({
  title,
  close,
  children,
  onOpenChange,
  fillHeight = false,
}: {
  title: string
  close: () => void
  children: ReactNode
  fillHeight?: boolean
  onOpenChange?: (open: boolean) => void
}) {
  return (
    <Dialog
      open
      onOpenChange={
        onOpenChange ??
        ((open) => {
          if (!open) close()
        })
      }
    >
      <DialogContent
        data-dialog-layout="standard"
        className={cn(
          "grid max-h-[calc(100dvh-2rem)] grid-rows-[auto_minmax(0,1fr)] sm:max-w-2xl",
          fillHeight && "h-[calc(100dvh-2rem)]"
        )}
      >
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>
        <div data-slot="dialog-body" className="min-h-0 overflow-auto p-1">
          {children}
        </div>
      </DialogContent>
    </Dialog>
  )
}
