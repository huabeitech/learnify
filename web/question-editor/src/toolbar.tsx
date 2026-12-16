import type { CSSProperties } from "react"
import { useEditorState, type Editor } from "@tiptap/react"
import {
  ChevronsDownUp,
  Bold,
  Italic,
  Highlighter,
  Underline,
  Strikethrough,
  Undo2,
  Redo2,
  Brackets,
  Sigma,
  Eye,
  Pencil,
  Maximize2,
  Minimize2,
} from "lucide-react"
import { panelLabels, type PanelKind } from "./insert-panel"

export function Toolbar({
  onCollapse,
  allowAssets,
  editor,
  allowBlanks,
  insertBlank,
  openFormula,
  panel,
  hidePreviewButton,
  preview,
  previewing,
  fullscreen,
  toggleFullscreen,
}: {
  onCollapse?: () => void
  allowAssets: boolean
  editor: Editor
  allowBlanks: boolean
  insertBlank: () => void
  openFormula: () => void
  panel: (kind: PanelKind) => void
  hidePreviewButton: boolean
  preview: () => void
  previewing: boolean
  fullscreen: boolean
  toggleFullscreen: () => void
}) {
  useEditorState({
    editor,
    selector: ({ transactionNumber }) => transactionNumber,
  })
  const textColor = editor.getAttributes("textStyle").color ?? "#17468C"
  const highlightColor = editor.getAttributes("highlight").color ?? "#FFF2A8"
  const chain = () => editor.chain().focus()
  const formats: Record<string, () => unknown> = {
    正文: () => chain().setParagraph().run(),
    "标题 1": () => chain().toggleHeading({ level: 1 }).run(),
    "标题 2": () => chain().toggleHeading({ level: 2 }).run(),
    "标题 3": () => chain().toggleHeading({ level: 3 }).run(),
    无序列表: () => chain().toggleBulletList().run(),
    有序列表: () => chain().toggleOrderedList().run(),
    引用: () => chain().toggleBlockquote().run(),
    代码块: () => chain().toggleCodeBlock().run(),
    行内代码: () => chain().toggleCode().run(),
    上标: () => chain().toggleSuperscript().run(),
    下标: () => chain().toggleSubscript().run(),
    左对齐: () => chain().setTextAlign("left").run(),
    居中: () => chain().setTextAlign("center").run(),
    右对齐: () => chain().setTextAlign("right").run(),
    两端对齐: () => chain().setTextAlign("justify").run(),
    移除文字颜色: () => chain().unsetColor().run(),
    移除高亮: () => chain().unsetHighlight().run(),
    移除链接: () => chain().extendMarkRange("link").unsetLink().run(),
  }
  const table: Record<string, () => unknown> = {
    插入表格: () =>
      chain().insertTable({ rows: 2, cols: 2, withHeaderRow: true }).run(),
    增加一行: () => chain().addRowAfter().run(),
    增加一列: () => chain().addColumnAfter().run(),
    删除当前行: () => chain().deleteRow().run(),
    删除当前列: () => chain().deleteColumn().run(),
    合并单元格: () => chain().mergeCells().run(),
    拆分单元格: () => chain().splitCell().run(),
    删除表格: () => chain().deleteTable().run(),
  }
  return (
    <div className="qe-toolbar" role="toolbar" aria-label="题目编辑工具">
      <div
        className="qe-edit-tools"
        inert={previewing}
        data-preview={previewing || undefined}
      >
        <div className="qe-format-tools">
          <select
            value=""
            aria-label="格式"
            onChange={(e) => formats[e.target.value]?.()}
          >
            <option value="">格式</option>
            {Object.keys(formats).map((v) => (
              <option key={v}>{v}</option>
            ))}
          </select>
          {[
            { mark: "bold", label: "加粗", Icon: Bold },
            { mark: "italic", label: "斜体", Icon: Italic },
            { mark: "underline", label: "下划线", Icon: Underline },
            { mark: "strike", label: "删除线", Icon: Strikethrough },
          ].map(({ mark, label, Icon }) => (
            <button
              type="button"
              key={mark}
              className="qe-icon-tool"
              aria-label={label}
              title={label}
              aria-pressed={editor.isActive(mark)}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => chain().toggleMark(mark).run()}
            >
              <Icon size={16} />
            </button>
          ))}
          <label
            className="qe-icon-tool qe-color"
            title="文字颜色"
            style={{ "--qe-swatch": textColor } as CSSProperties}
          >
            A
            <input
              aria-label="文字颜色"
              type="color"
              value={textColor}
              onChange={(e) =>
                chain().setColor(e.target.value.toUpperCase()).run()
              }
            />
          </label>
          <label
            className="qe-icon-tool qe-color"
            title="文字高亮"
            style={{ "--qe-swatch": highlightColor } as CSSProperties}
          >
            <Highlighter size={14} aria-hidden="true" />
            <input
              aria-label="文字高亮"
              type="color"
              value={highlightColor}
              onChange={(e) =>
                chain()
                  .setHighlight({ color: e.target.value.toUpperCase() })
                  .run()
              }
            />
          </label>
          <select
            aria-label="插入内容"
            value=""
            onChange={(e) => panel(e.target.value as PanelKind)}
          >
            <option value="">插入</option>
            {Object.entries(panelLabels)
              .filter(
                ([kind]) => allowAssets || kind === "link" || kind === "columns"
              )
              .map(([v, label]) => (
                <option key={v} value={v}>
                  {label}
                </option>
              ))}
          </select>
          <select
            aria-label="表格"
            value=""
            onChange={(e) => table[e.target.value]?.()}
          >
            <option value="">表格</option>
            {Object.keys(table).map((v, i) => (
              <option key={v} disabled={i > 0 && !editor.isActive("table")}>
                {v}
              </option>
            ))}
          </select>
          <button
            type="button"
            onMouseDown={(e) => e.preventDefault()}
            onClick={openFormula}
          >
            <Sigma size={16} />
            公式
          </button>
        </div>
        <div className="qe-task-tools">
          {allowBlanks && (
            <button
              type="button"
              onMouseDown={(e) => e.preventDefault()}
              className="qe-blank-action"
              onClick={insertBlank}
            >
              <Brackets size={16} />
              {editor.state.selection.empty ? "插入空位" : "设为空位"}
            </button>
          )}

          <button
            type="button"
            className="qe-icon-tool"
            title="撤销"
            aria-label="撤销"
            disabled={!editor.can().undo()}
            onClick={() => chain().undo().run()}
          >
            <Undo2 size={16} />
          </button>
          <button
            type="button"
            className="qe-icon-tool"
            title="重做"
            aria-label="重做"
            disabled={!editor.can().redo()}
            onClick={() => chain().redo().run()}
          >
            <Redo2 size={16} />
          </button>
        </div>
      </div>
      <div className="qe-view-tools">
        {!hidePreviewButton && (
          <button
            type="button"
            className="qe-preview-action"
            aria-label={previewing ? "返回编辑" : "预览"}
            title={previewing ? "返回编辑" : "预览"}
            onClick={preview}
          >
            {previewing ? <Pencil size={14} /> : <Eye size={14} />}
            {previewing ? "编辑" : "预览"}
          </button>
        )}
        <button
          type="button"
          className="qe-icon-tool"
          title={fullscreen ? "退出全屏" : "全屏"}
          aria-label={fullscreen ? "退出全屏" : "全屏"}
          onClick={toggleFullscreen}
        >
          {fullscreen ? <Minimize2 size={16} /> : <Maximize2 size={16} />}
        </button>
        {onCollapse && (
          <button
            type="button"
            className="qe-icon-tool"
            aria-label="收起编辑"
            title="收起编辑"
            aria-expanded
            onClick={onCollapse}
          >
            <ChevronsDownUp size={16} aria-hidden="true" />
          </button>
        )}
      </div>
    </div>
  )
}
