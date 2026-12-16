import { useEffect, useState } from "react"
import type { QuestionContent } from "@learnify/question-editor"
import { request, errorMessage } from "@/api/client"
import { QuestionHTML } from "@/components/question-html"

export function DraftPreview({ value }: { value: QuestionContent }) {
  const [result, setResult] = useState<{
    value: QuestionContent
    html?: string
    error?: string
  }>()
  useEffect(() => {
    const controller = new AbortController()
    request<string>("/training/questions/preview", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(value),
      signal: controller.signal,
    })
      .then((html) => {
        if (!controller.signal.aborted) setResult({ value, html })
      })
      .catch((error) => {
        if (!controller.signal.aborted)
          setResult({ value, error: errorMessage(error, "试题预览失败") })
      })
    return () => controller.abort()
  }, [value])
  if (result?.value !== value) return <p role="status">正在生成预览…</p>
  if (result.error) return <p role="alert">{result.error}</p>
  return <QuestionHTML html={result.html ?? ""} />
}
