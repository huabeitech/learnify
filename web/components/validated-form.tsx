"use client"

import { useRef, type ComponentProps, type ReactNode } from "react"
import {
  FormProvider,
  useForm,
  useFormContext,
  type UseFormRegisterReturn,
} from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import type { z } from "zod"
import { Field, FieldError } from "@/components/ui/field"

type TextValues = Record<string, string>
export type TextFormSchema = z.ZodType<TextValues, TextValues>

export function ValidatedForm({
  schema,
  save,
  children,
  ...props
}: Omit<ComponentProps<"form">, "onSubmit"> & {
  schema: TextFormSchema
  save: (data: FormData) => Promise<void>
}) {
  const form = useForm<TextValues>({ resolver: zodResolver(schema) })
  const pending = useRef(false)
  return (
    <FormProvider {...form}>
      <form
        {...props}
        noValidate
        onSubmit={(event) => {
          const element = event.currentTarget
          void form.handleSubmit(async () => {
            if (pending.current) return
            pending.current = true
            try {
              await save(new FormData(element))
            } catch (error) {
              form.setError("root.server", {
                message:
                  error instanceof Error ? error.message : "保存失败，请重试",
              })
            } finally {
              pending.current = false
            }
          })(event)
        }}
      >
        {children}
        {form.formState.errors.root?.server && (
          <FieldError>{form.formState.errors.root.server.message}</FieldError>
        )}
      </form>
    </FormProvider>
  )
}

export function ValidatedField({
  name,
  descriptionId,
  revalidate,
  children,
}: {
  name: string
  revalidate?: string[]
  descriptionId?: string
  children: (
    props: UseFormRegisterReturn & {
      "aria-invalid": boolean
      "aria-describedby"?: string
    }
  ) => ReactNode
}) {
  const {
    register,
    formState: { errors },
  } = useFormContext<TextValues>()
  const message = errors[name]?.message
  const errorId = name + "-error"
  return (
    <Field data-invalid={!!message || undefined}>
      {children({
        ...register(name, { deps: revalidate }),
        "aria-invalid": !!message,
        "aria-describedby":
          [descriptionId, message && errorId].filter(Boolean).join(" ") ||
          undefined,
      })}
      {message && <FieldError id={errorId}>{message}</FieldError>}
    </Field>
  )
}
