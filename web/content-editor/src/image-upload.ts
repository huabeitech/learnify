import { Extension, type Editor } from "@tiptap/react"
import { closeHistory } from "@tiptap/pm/history"
import { Fragment, Slice } from "@tiptap/pm/model"
import { Plugin, PluginKey } from "@tiptap/pm/state"
import { Decoration, DecorationSet } from "@tiptap/pm/view"
import type { UploadImageHandler } from "./types"

export const uploads = new PluginKey<DecorationSet>("contentEditorImageUploads")

// Widgets follow document edits without writing temporary URLs or progress text to HTML.
export const ImageUploads = Extension.create({
  name: "imageUploads",
  addProseMirrorPlugins() {
    return [
      new Plugin({
        key: uploads,
        state: {
          init: () => DecorationSet.empty,
          apply(tr, previous) {
            const change = tr.getMeta(uploads)
            if (change?.reset) return DecorationSet.empty
            const next = previous.map(tr.mapping, tr.doc)
            if (change?.add) return next.add(tr.doc, [change.add])
            if (change?.remove)
              return next.remove(
                next.find(
                  undefined,
                  undefined,
                  (spec) => spec.id === change.remove
                )
              )
            return next
          },
        },
        props: { decorations: (state) => uploads.getState(state) },
      }),
    ]
  },
})

export function imageFiles(data: DataTransfer | null) {
  if (!data) return []
  const files = Array.from(data.files)
  if (!files.length) {
    for (const item of Array.from(data.items)) {
      if (item.kind === "file") {
        const file = item.getAsFile()
        if (file) files.push(file)
      }
    }
  }
  return files.filter((file) => file.type.startsWith("image/"))
}

export async function uploadImages(
  editor: Editor,
  files: File[],
  upload: UploadImageHandler,
  range: { from: number; to: number } = editor.state.selection
) {
  if (!editor.isEditable || !files.length) return
  const id = {}
  const { from, to } = range
  const original = editor.state.doc.slice(from, to)
  const placeholder = Decoration.widget(
    from,
    () => {
      const el = document.createElement("span")
      el.className = "ce-uploading"
      el.setAttribute("role", "status")
      el.textContent =
        files.length === 1
          ? "正在上传图片…"
          : `正在上传 ${files.length} 张图片…`
      return el
    },
    { id, side: -1 }
  )
  editor.view.dispatch(editor.state.tr.setMeta(uploads, { add: placeholder }))
  try {
    const images = await Promise.all(
      files.map(async (file) => {
        const result = await upload(file)
        return result?.url
          ? editor.schema.nodes.image.create({
              src: result.url,
              alt: result.alt || file.name,
              title: result.title || "",
            })
          : null
      })
    )
    if (editor.isDestroyed) return
    const anchor = uploads
      .getState(editor.state)
      ?.find(undefined, undefined, (spec) => spec.id === id)[0]
    if (!anchor) return
    const nodes = images.filter((node) => node !== null)
    if (!nodes.length) return
    const start = anchor.from
    const end = start + (to - from)
    const tr = closeHistory(editor.state.tr)
    const replaceOriginal =
      end <= tr.doc.content.size && tr.doc.slice(start, end).eq(original)
    tr.replaceRange(
      start,
      replaceOriginal ? end : start,
      new Slice(Fragment.fromArray(nodes), 0, 0)
    )
    editor.view.dispatch(tr.setMeta(uploads, { remove: id }))
  } finally {
    if (
      !editor.isDestroyed &&
      uploads
        .getState(editor.state)
        ?.find(undefined, undefined, (spec) => spec.id === id).length
    )
      editor.view.dispatch(editor.state.tr.setMeta(uploads, { remove: id }))
  }
}
