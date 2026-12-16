import DOMPurify from "dompurify"
import { useEffect, useRef, useState, type ChangeEvent } from "react"
import { EditorContent, useEditor } from "@tiptap/react"
import Highlight from "@tiptap/extension-highlight"
import Subscript from "@tiptap/extension-subscript"
import Superscript from "@tiptap/extension-superscript"
import TextAlign from "@tiptap/extension-text-align"
import { ResizableImage } from "./resizable-image"
import { imageFiles, ImageUploads, uploads, uploadImages } from "./image-upload"
import Link from "@tiptap/extension-link"
import Placeholder from "@tiptap/extension-placeholder"
import { TableKit } from "@tiptap/extension-table"
import StarterKit from "@tiptap/starter-kit"
import Underline from "@tiptap/extension-underline"
import type { ContentEditorProps } from "./index"
import { EditorToolbar } from "./toolbar"
import type { UploadImageHandler } from "./types"

type HtmlEditorProps = {
  value: string
  onChange: (nextValue: string) => void
  fullscreen: boolean
  allowFullscreen: boolean
  allowPreview: boolean
  onToggleFullscreen: () => void
  placeholder?: string
  inputAria?: ContentEditorProps["inputAria"]
  disabled?: boolean
  onUploadImage?: UploadImageHandler
  height: string
  scrollMode: "editor" | "document"
}

export function HtmlEditor({
  value,
  onChange,
  fullscreen,
  allowFullscreen,
  allowPreview,
  onToggleFullscreen,
  placeholder = "",
  inputAria,
  disabled = false,
  onUploadImage,
  height,
  scrollMode,
}: HtmlEditorProps) {
  const imageInputRef = useRef<HTMLInputElement>(null)
  const [documentRevision, setDocumentRevision] = useState(0)
  const [preview, setPreview] = useState(false)
  const previewOnly = allowPreview && preview
  const editable = !disabled && !previewOnly
  const proseClassName = "content-editor-prose"

  const editor = useEditor({
    immediatelyRender: false,
    enableInputRules: false,
    enablePasteRules: ["link"],
    shouldRerenderOnTransaction: true,
    extensions: [
      StarterKit.configure({
        link: false,
        underline: false,
        bulletList: {
          keepMarks: true,
          keepAttributes: false,
        },
        orderedList: {
          keepMarks: true,
          keepAttributes: false,
        },
      }),
      Highlight,
      Subscript.extend({ excludes: "superscript" }),
      Superscript.extend({ excludes: "subscript" }),
      TextAlign.configure({ types: ["paragraph", "heading"] }),
      TableKit,
      ResizableImage,
      ImageUploads,
      Link.configure({
        openOnClick: false,
        autolink: true,
      }),
      Underline,
      Placeholder.configure({
        placeholder,
      }),
    ],
    content: DOMPurify.sanitize(value),
    editable,
    onUpdate: ({ editor: currentEditor }) => {
      onChange(currentEditor.getHTML())
    },
    editorProps: {
      attributes: {
        class: proseClassName,
        role: "textbox",
        "aria-label": inputAria?.["aria-label"] ?? "富文本正文",
        "aria-multiline": "true",
        ...(inputAria && {
          "aria-describedby": inputAria["aria-describedby"] ?? "",
          "aria-invalid": String(inputAria["aria-invalid"] ?? false),
        }),
      },
    },
  })

  useEffect(() => {
    if (editor && value !== editor.getHTML()) {
      setDocumentRevision((n) => n + 1)
      editor
        .chain()
        .setMeta(uploads, { reset: true })
        .setContent(DOMPurify.sanitize(value), { emitUpdate: false })
        .run()
    }
  }, [editor, value])

  useEffect(() => {
    if (editor) {
      if (disabled)
        editor.view.dispatch(editor.state.tr.setMeta(uploads, { reset: true }))
      editor.setEditable(editable, false)
    }
  }, [disabled, editable, editor])

  function handleSelectImage(event: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(event.target.files ?? []).filter((file) =>
      file.type.startsWith("image/")
    )
    event.target.value = ""
    if (editor && onUploadImage && editable && files.length) {
      editor.commands.focus()
      void uploadImages(editor, files, onUploadImage)
    }
  }

  if (!editor) {
    return null
  }

  return (
    <div
      className="content-editor-html"
      style={scrollMode === "document" ? undefined : { height }}
    >
      {onUploadImage && (
        <input
          className="content-editor-image-picker"
          ref={imageInputRef}
          type="file"
          accept="image/*"
          multiple
          hidden
          disabled={!editable}
          onChange={handleSelectImage}
        />
      )}
      <EditorToolbar
        key={documentRevision}
        editor={editor}
        disabled={disabled}
        preview={previewOnly}
        onPreview={allowPreview ? () => setPreview(!previewOnly) : undefined}
        fullscreen={fullscreen}
        onFullscreen={allowFullscreen ? onToggleFullscreen : undefined}
        onImage={
          onUploadImage ? () => imageInputRef.current?.click() : undefined
        }
      />
      <div
        className="content-editor-html-body"
        onPasteCapture={(event) => {
          if (!editable || !onUploadImage) return
          const files = imageFiles(event.clipboardData)
          if (!files.length) return
          event.preventDefault()
          event.stopPropagation()
          void uploadImages(editor, files, onUploadImage)
        }}
        onDragOverCapture={(event) => {
          if (
            !event.dataTransfer.types.includes("Files") ||
            editor.view.dragging
          )
            return
          event.preventDefault()
          event.dataTransfer.dropEffect =
            editable && onUploadImage ? "copy" : "none"
        }}
        onDropCapture={(event) => {
          if (
            editor.view.dragging ||
            !event.dataTransfer.types.includes("Files")
          )
            return
          event.preventDefault()
          event.stopPropagation()
          if (!editable || !onUploadImage) return
          const files = imageFiles(event.dataTransfer)
          if (!files.length) return
          const pos =
            editor.view.posAtCoords({ left: event.clientX, top: event.clientY })
              ?.pos ?? editor.state.doc.content.size
          void uploadImages(editor, files, onUploadImage, {
            from: pos,
            to: pos,
          })
        }}
        onClick={(event) => {
          if (
            event.target === event.currentTarget &&
            editable &&
            editor.isEmpty
          )
            editor.commands.focus()
        }}
      >
        {previewOnly ? (
          <div
            className={proseClassName}
            dangerouslySetInnerHTML={{ __html: DOMPurify.sanitize(value) }}
          />
        ) : (
          <EditorContent
            className="content-editor-html-input"
            editor={editor}
          />
        )}
      </div>
    </div>
  )
}
