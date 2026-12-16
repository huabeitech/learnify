import { useEffect, useLayoutEffect, useRef, useMemo } from "react"
import { EditorContent, useEditor } from "@tiptap/react"
import {
  blankIds,
  contentError,
  type BlankResponses,
  type QuestionContent,
  type ResolveAsset,
} from "./document"
import { questionExtensions } from "./extensions"

export interface QuestionPreviewProps {
  value: QuestionContent
  resolveAsset?: ResolveAsset
  onImageOpen?: (image: { src: string; alt: string }) => void
  responses?: BlankResponses
  onResponsesChange?: (responses: BlankResponses) => void
}

export function QuestionPreview(props: QuestionPreviewProps) {
  const error = useMemo(() => contentError(props.value), [props.value])
  return error ? <p role="alert">{error}</p> : <PreviewBody {...props} />
}
function PreviewBody({
  value,
  resolveAsset,
  onImageOpen,
  responses = {},
  onResponsesChange,
}: QuestionPreviewProps) {
  const ids = useMemo(() => blankIds(value.doc), [value.doc])
  const region = useRef<HTMLDivElement>(null)
  const answers = useRef(responses)
  const callback = useRef(onResponsesChange)
  const zoomImages = !!onImageOpen
  const interactive = !!onResponsesChange
  useLayoutEffect(() => {
    answers.current = responses
    callback.current = onResponsesChange
  }, [responses, onResponsesChange])
  const extensions = useMemo(
    () =>
      // eslint-disable-next-line react-hooks/refs -- node views read answers when mounted or edited.
      questionExtensions({
        allowBlanks: true,
        resolveAsset,
        zoomImages,
        answering: true,
        answersReadOnly: !interactive,
        readAnswer: (id) =>
          Object.hasOwn(answers.current, id) ? answers.current[id] : "",
        onAnswer(id, text) {
          if (!callback.current) return
          const next = { ...answers.current }
          if (text) next[id] = text
          else delete next[id]
          answers.current = next
          callback.current(next)
        },
      }),
    [resolveAsset, interactive, zoomImages]
  )
  const editor = useEditor(
    {
      extensions,
      immediatelyRender: false,
      editable: false,
      content: value.doc,
      editorProps: {
        attributes: { class: "qe-prose", "aria-label": "试题预览" },
      },
    },
    [resolveAsset, interactive, zoomImages]
  )
  useEffect(() => {
    if (editor && !editor.state.doc.eq(editor.schema.nodeFromJSON(value.doc)))
      editor.commands.setContent(value.doc, {
        emitUpdate: false,
        errorOnInvalidContent: true,
      })
    region.current
      ?.querySelectorAll<HTMLInputElement>("input[data-blank-id]")
      .forEach((input) => {
        const id = input.dataset.blankId!
        const text = Object.hasOwn(responses, id) ? responses[id] : ""
        if (input.value !== text) input.value = text
        input.readOnly = !interactive
      })
  }, [editor, value, responses, interactive])
  return (
    <div
      className="qe-preview"
      ref={region}
      onClick={(event) => {
        if (!onImageOpen || !(event.target instanceof Element)) return
        const image = event.target
          .closest("button[data-q-image-zoom]")
          ?.querySelector("img")
        if (image) onImageOpen({ src: image.src, alt: image.alt })
      }}
    >
      <EditorContent editor={editor} />
      {interactive && ids.length > 0 && (
        <small>
          已填写{" "}
          {
            ids.filter(
              (id) => Object.hasOwn(responses, id) && responses[id].trim()
            ).length
          }{" "}
          / {ids.length} 空
        </small>
      )}
    </div>
  )
}
