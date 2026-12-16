import {
  useEffect,
  useEffectEvent,
  useRef,
  useState,
  type ReactNode,
} from "react"
import { errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"

export type TextAnswerFormProps = {
  formId: string
  exam: boolean
  readOnly: boolean
  busy: boolean
  dirty: boolean
  failed: boolean
  onSave: () => Promise<void>
}

export function TextAnswerForm({
  formId,
  exam,
  readOnly,
  busy,
  dirty,
  failed,
  onSave,
  value,
  hasAnswer,
  requiredMessage,
  progress,
  children,
}: TextAnswerFormProps & {
  value: string | Record<string, string>
  hasAnswer: boolean
  requiredMessage: string
  progress: string
  children: ReactNode
}) {
  const form = useRef<HTMLFormElement>(null)
  const saving = useRef(false)
  const [error, setError] = useState("")
  const [composing, setComposing] = useState(false)

  async function save() {
    if (busy || readOnly || composing || saving.current) return
    if (!exam && !hasAnswer) {
      setError(requiredMessage)
      form.current?.querySelector<HTMLElement>("textarea,input")?.focus()
      return
    }
    saving.current = true
    try {
      await onSave()
      setError("")
    } catch (e) {
      setError(errorMessage(e, "保存答案失败，请重试"))
    } finally {
      saving.current = false
    }
  }
  const autoSave = useEffectEvent(save)
  useEffect(() => {
    if (!exam || !dirty || failed || busy || readOnly || composing) return
    const timer = window.setTimeout(() => void autoSave(), 350)
    return () => window.clearTimeout(timer)
  }, [value, exam, dirty, failed, busy, readOnly, composing])
  return (
    <form
      ref={form}
      id={formId}
      onInput={() => setError("")}
      onCompositionStart={() => setComposing(true)}
      onCompositionEnd={() => setComposing(false)}
      onSubmit={(event) => {
        event.preventDefault()
        void save()
      }}
    >
      {children}
      {!readOnly && (
        <p className="mt-2 text-xs text-muted-foreground" role="status">
          {progress}
          {exam &&
            (failed
              ? " · 待重试"
              : busy
                ? " · 正在保存…"
                : dirty
                  ? " · 待保存"
                  : " · 已保存")}
        </p>
      )}
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
      {exam && failed && (
        <Button type="submit" variant="outline" disabled={busy || readOnly}>
          重试保存
        </Button>
      )}
    </form>
  )
}
