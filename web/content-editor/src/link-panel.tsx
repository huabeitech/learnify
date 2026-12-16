import { useState } from "react"
import type { Editor } from "@tiptap/react"
import { Link2Off } from "lucide-react"

// Whole-document selections can include block boundaries and a trailing empty paragraph.
function linkTextRange(editor: Editor) {
  const { from, to, empty } = editor.state.selection
  if (empty) return { from, to }
  const blocks: { from: number; to: number }[] = []
  editor.state.doc.nodesBetween(from, to, (node, pos) => {
    if (node.isTextblock && node.content.size) {
      const start = Math.max(from, pos + 1)
      const end = Math.min(to, pos + 1 + node.content.size)
      if (start < end) blocks.push({ from: start, to: end })
      return false
    }
  })
  return blocks.length === 1 ? blocks[0] : null
}

export function LinkPanel({
  editor,
  close,
  cancel,
}: {
  editor: Editor
  cancel: () => void
  close: () => void
}) {
  const range = linkTextRange(editor)
  const { from, to } = range ?? editor.state.selection
  const original = editor.state.doc.textBetween(from, to, "\n")
  const existing = String(editor.getAttributes("link").href ?? "")
  const [text, setText] = useState(original)
  const [url, setUrl] = useState(existing)
  const [error, setError] = useState("")
  function apply() {
    const href = url.trim()
    if (!href || !editor.can().setLink({ href })) {
      setError("请输入有效的链接地址")
      return
    }
    const chain = editor.chain().focus()
    if (range && (!original || text !== original)) {
      const replacement = text.trim() || href
      const start = editor.state.doc.resolve(Math.min(from + 1, to))
      const marks = start
        .marks()
        .filter((mark) => mark.type.name !== "link")
        .map((mark) => mark.toJSON())
      chain
        .insertContentAt(
          { from, to },
          {
            type: "text",
            text: replacement,
            marks: [...marks, { type: "link", attrs: { href } }],
          }
        )
        .unsetMark("link")
        .run()
    } else {
      chain.setLink({ href }).setTextSelection(to).unsetMark("link").run()
    }
    close()
  }
  return (
    <div className="ce-link" role="dialog" aria-label="编辑链接">
      {range && (
        <label>
          显示文字
          <input
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder="使用链接地址"
          />
        </label>
      )}
      <label>
        链接地址
        <input
          data-initial-focus
          value={url}
          placeholder="https://"
          aria-invalid={!!error}
          onChange={(e) => {
            setUrl(e.target.value)
            setError("")
          }}
        />
      </label>
      {error && <span role="alert">{error}</span>}
      <div className="ce-link-actions">
        {existing && (
          <button
            type="button"
            aria-label="移除链接"
            onClick={() => {
              editor.chain().focus().unsetLink().run()
              close()
            }}
          >
            <Link2Off size={15} />
          </button>
        )}
        <button type="button" onClick={cancel}>
          取消
        </button>
        <button className="ce-primary" type="button" onClick={apply}>
          确定
        </button>
      </div>
    </div>
  )
}
