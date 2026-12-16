import { useLayoutEffect, useRef } from "react"
import { useImageViewer } from "@/components/image-viewer"
import { TextAnswerForm, type TextAnswerFormProps } from "./text-answer-form"
import type { BlankResponses } from "@learnify/question-editor"

// The Go renderer owns the rich question markup. Only its numbered blank slots
// become inputs. Both slots and IDs follow the snapshot's document order.
export function BlankQuestion({
  html,
  ids,
  value,
  onChange,
  ...form
}: TextAnswerFormProps & {
  html: string
  ids: string[]
  value: BlankResponses
  onChange: (value: BlankResponses) => void
}) {
  const region = useRef<HTMLDivElement>(null)
  const { bindImages, viewer } = useImageViewer()
  const { readOnly } = form
  useLayoutEffect(() => {
    const root = region.current!
    root.innerHTML = html
    root.querySelectorAll<HTMLElement>(".qv-blank").forEach((slot, index) => {
      const input = document.createElement("input")
      input.type = "text"
      input.className =
        "w-full min-w-0 bg-transparent px-1 text-center font-normal outline-offset-2"
      input.dataset.blankId = ids[index]
      input.setAttribute("aria-label", `第 ${index + 1} 空`)
      input.autocomplete = "off"
      slot.replaceChildren(input)
    })
    return bindImages(root)
  }, [html, ids, bindImages])
  useLayoutEffect(() => {
    region.current
      ?.querySelectorAll<HTMLInputElement>("input")
      .forEach((input) => {
        const id = input.dataset.blankId!
        const text = Object.hasOwn(value, id) ? value[id] : ""
        if (input.value !== text) input.value = text
        input.readOnly = readOnly
      })
  }, [html, ids, value, readOnly])
  return (
    <TextAnswerForm
      {...form}
      value={value}
      hasAnswer={Object.values(value).some((v) => v.trim())}
      requiredMessage="请至少填写一个空位后提交"
      progress={`已填写 ${ids.filter((id) => Object.hasOwn(value, id) && value[id].trim()).length} / ${ids.length} 空`}
    >
      <div
        ref={region}
        className="text-base leading-8 wrap-anywhere"
        onInput={(e) => {
          const input = e.target
          if (
            !(input instanceof HTMLInputElement) ||
            !input.dataset.blankId ||
            readOnly
          )
            return
          const next = { ...value }
          if (input.value) next[input.dataset.blankId] = input.value
          else delete next[input.dataset.blankId]
          onChange(next)
        }}
      />
      {viewer}
    </TextAnswerForm>
  )
}
