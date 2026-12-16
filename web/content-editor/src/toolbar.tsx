import { posToDOMRect, type Editor } from "@tiptap/react"
import {
  Check,
  List,
  ListOrdered,
  Heading,
  ChevronDown,
  Ellipsis,
  Eye,
  Maximize2,
  Minimize2,
  PencilLine,
  Redo2,
  Undo2,
} from "lucide-react"
import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent as ReactKeyboardEvent,
} from "react"
import { editorCommands, slashRange, type Command } from "./editor-commands"
import { FloatingPanel } from "./floating-panel"
import { LinkPanel } from "./link-panel"

type Panel = "paragraph" | "list" | "format" | "link"
type Props = {
  editor: Editor
  disabled: boolean
  preview: boolean
  onPreview?: () => void
  fullscreen: boolean
  onFullscreen?: () => void
  onImage?: () => void
}

export function EditorToolbar({
  editor,
  disabled,
  preview,
  onPreview,
  fullscreen,
  onFullscreen,
  onImage,
}: Props) {
  const root = useRef<HTMLDivElement>(null)
  const anchor = useRef<HTMLElement | null>(null)
  const beforeLink = useRef<typeof editor.state.selection | null>(null)
  const [panel, setPanel] = useState<Panel | null>(null)
  const [index, setIndex] = useState(0)
  const [dismissed, setDismissed] = useState<number | null>(null)
  const [hiddenSelection, setHiddenSelection] = useState("")
  const editable = !disabled && !preview
  const selection = editor.state.selection
  const selectedKey = selection.from + "-" + selection.to
  const slash = editable && editor.isFocused ? slashRange(editor) : null
  const inlineInsert = !panel && !!slash && dismissed !== slash.from
  const bubble =
    editable &&
    !panel &&
    editor.isFocused &&
    !selection.empty &&
    !!editor.state.doc.textBetween(selection.from, selection.to) &&
    hiddenSelection !== selectedKey
  const shown = editable && (!!panel || inlineInsert || bubble)

  useEffect(() => {
    if (!slash) setDismissed(null)
  }, [slash?.from])
  useEffect(() => {
    setHiddenSelection("")
  }, [selectedKey])
  useEffect(() => {
    if (!editable) setPanel(null)
  }, [editable])
  function close(focus = true) {
    setPanel(null)
    if (slash) setDismissed(slash.from)
    setHiddenSelection(selectedKey)
    if (focus && editable) editor.commands.focus()
  }
  function cancel() {
    if (
      panel === "link" &&
      beforeLink.current?.$from.doc === editor.state.doc
    ) {
      editor.view.dispatch(editor.state.tr.setSelection(beforeLink.current))
    }
    close()
  }
  function openLink() {
    beforeLink.current = editor.state.selection
    if (editor.isActive("link") && editor.state.selection.empty)
      editor.commands.extendMarkRange("link")
    anchor.current = null
    setPanel("link")
  }
  const commands = editorCommands(editor, openLink, onImage)
  const query = slash?.query ?? ""
  const items = inlineInsert
    ? commands.slash.filter((item) => item.label.includes(query.trim()))
    : panel === "paragraph"
      ? commands.paragraphs
      : panel === "list"
        ? commands.lists
        : commands.more
  const selectedIndex = Math.min(index, Math.max(items.length - 1, 0))
  useEffect(() => {
    setIndex(0)
  }, [query, panel])
  function run(item: Command, fromSlash = false) {
    const chain = editor.chain().focus()
    if (fromSlash && slash)
      chain.deleteRange({ from: slash.from, to: slash.to })
    setPanel(null)
    item.run(chain)
  }
  function toggle(next: Panel, el: HTMLElement) {
    if (panel === next) {
      close()
      return
    }
    anchor.current = el
    setPanel(next)
  }
  const expanded = panel !== null && panel !== "link"
  useEffect(() => {
    if (!shown) return
    function outside(event: PointerEvent) {
      if (!root.current?.contains(event.target as Node)) {
        setPanel(null)
        if (slash) setDismissed(slash.from)
      }
    }
    document.addEventListener("pointerdown", outside, true)
    return () => document.removeEventListener("pointerdown", outside, true)
  }, [shown, slash?.from])
  function keys(event: KeyboardEvent) {
    if (!editable) return
    if (event.isComposing || event.keyCode === 229 || editor.view.composing) {
      // Let the IME confirm a candidate without dispatching a paragraph command.
      if (inlineInsert && event.key === "Enter")
        event.stopImmediatePropagation()
      return
    }
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
      event.preventDefault()
      openLink()
      return
    }
    if (shown && event.key === "Escape") {
      event.preventDefault()
      event.stopPropagation()
      cancel()
      return
    }
    if (
      inlineInsert &&
      (event.key === "ArrowDown" || event.key === "ArrowUp")
    ) {
      event.preventDefault()
      event.stopPropagation()
      if (items.length)
        setIndex(
          (selectedIndex +
            items.length +
            (event.key === "ArrowDown" ? 1 : -1)) %
            items.length
        )
    }
    if (inlineInsert && event.key === "Enter" && items[selectedIndex]) {
      event.preventDefault()
      event.stopPropagation()
      run(items[selectedIndex], true)
    }
  }
  // Capture editor keystrokes before ProseMirror handles Enter and the arrow keys.
  useLayoutEffect(() => {
    const dom = editor.view.dom
    dom.addEventListener("keydown", keys, true)
    return () => dom.removeEventListener("keydown", keys, true)
  })
  useEffect(() => {
    if (inlineInsert)
      root.current
        ?.querySelector(".ce-choice[data-current=true]")
        ?.scrollIntoView({ block: "nearest" })
  }, [inlineInsert, selectedIndex, query])
  function panelKeys(event: ReactKeyboardEvent<HTMLDivElement>) {
    if (event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229)
      return
    if (
      panel === "link" &&
      event.key === "Enter" &&
      event.target instanceof HTMLInputElement
    ) {
      event.preventDefault()
      root.current?.querySelector<HTMLButtonElement>(".ce-primary")?.click()
      return
    }
    if (
      (panel === "format" || panel === "paragraph" || panel === "list") &&
      ["ArrowDown", "ArrowUp"].includes(event.key)
    ) {
      const options = Array.from(
        root.current?.querySelectorAll<HTMLButtonElement>(
          ".ce-options button:not(:disabled)"
        ) ?? []
      ).filter((button) => button.getClientRects().length > 0)
      const current = options.indexOf(
        document.activeElement as HTMLButtonElement
      )
      options[
        (current + options.length + (event.key === "ArrowDown" ? 1 : -1)) %
          options.length
      ]?.focus()
      event.preventDefault()
      return
    }
    keys(event.nativeEvent)
  }
  const HeadingIcon =
    commands.paragraphs.slice(1).find((item) => item.active)?.icon ?? Heading
  const refEl =
    anchor.current && expanded
      ? anchor.current
      : {
          contextElement: editor.view.dom,
          getBoundingClientRect: () =>
            posToDOMRect(
              editor.view,
              editor.state.selection.from,
              editor.state.selection.to
            ),
        }
  const historyButtons = (
    <>
      <button
        type="button"
        aria-label="撤销"
        title="撤销"
        disabled={!editor.can().undo()}
        onClick={() => editor.chain().focus().undo().run()}
      >
        <Undo2 />
      </button>
      <button
        type="button"
        aria-label="重做"
        title="重做"
        disabled={!editor.can().redo()}
        onClick={() => editor.chain().focus().redo().run()}
      >
        <Redo2 />
      </button>
    </>
  )
  function toolButton(item: Command) {
    return (
      <button
        type="button"
        key={item.label}
        className={item.extended ? "ce-extended" : undefined}
        title={item.label}
        aria-label={item.label}
        aria-pressed={item.active}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => run(item)}
      >
        <item.icon />
      </button>
    )
  }
  function menuItem(item: Command, i: number) {
    return (
      <button
        className="ce-choice"
        type="button"
        key={item.label}
        data-current={inlineInsert && i === selectedIndex}
        aria-pressed={item.active}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => run(item, inlineInsert)}
      >
        <item.icon />
        <span>{item.label}</span>
        {item.active && <Check size={14} />}
      </button>
    )
  }
  function menuButton(name: Panel, label: string, content: React.ReactNode) {
    return (
      <button
        type="button"
        aria-label={label}
        title={label}
        aria-expanded={panel === name}
        onMouseDown={(e) => e.preventDefault()}
        onClick={(e) => toggle(name, e.currentTarget)}
      >
        {content}
      </button>
    )
  }
  return (
    <div
      ref={root}
      className="content-editor-toolbar"
      role="group"
      aria-label="编辑工具"
      onKeyDown={panelKeys}
      onBlur={(e) => {
        if (
          panel &&
          e.relatedTarget &&
          !e.currentTarget.contains(e.relatedTarget as Node) &&
          !editor.view.dom.contains(e.relatedTarget as Node)
        )
          close(false)
      }}
    >
      {editable && (
        <>
          <span className="ce-history">{historyButtons}</span>
          <span className="ce-tool-group" role="group" aria-label="段落格式">
            {menuButton(
              "paragraph",
              "段落样式",
              <>
                <HeadingIcon />
                <ChevronDown className="ce-chevron" />
              </>
            )}
            <span className="ce-block-tools">
              {menuButton(
                "list",
                "列表样式",
                <>
                  {editor.isActive("orderedList") ? <ListOrdered /> : <List />}
                  <ChevronDown className="ce-chevron" />
                </>
              )}
              {toolButton(commands.quote)}
              {toolButton(commands.codeBlock)}
            </span>
          </span>
          <span className="ce-tool-group" role="group" aria-label="文字格式">
            {commands.format.map(toolButton)}
          </span>
          <span
            className="ce-tool-group ce-extended"
            role="group"
            aria-label="上下标"
          >
            {commands.scripts.map(toolButton)}
          </span>
          <span
            className="ce-tool-group ce-extended"
            role="group"
            aria-label="段落对齐"
          >
            {commands.alignments.map(toolButton)}
          </span>
          {commands.image && (
            <span className="ce-tool-group ce-block-tools">
              {toolButton(commands.image)}
            </span>
          )}
          <span className="ce-more-trigger">
            {menuButton("format", "更多格式", <Ellipsis />)}
          </span>
        </>
      )}
      <span className="ce-spacer" />
      {!disabled && onPreview && (
        <button
          type="button"
          aria-label={preview ? "返回编辑" : "仅预览"}
          onClick={() => {
            setPanel(null)
            onPreview()
          }}
        >
          {preview ? <PencilLine /> : <Eye />}
          <span className="ce-view-name">{preview ? "返回编辑" : "预览"}</span>
        </button>
      )}
      {onFullscreen && (
        <button
          type="button"
          disabled={disabled}
          title={fullscreen ? "退出全屏" : "全屏"}
          aria-label={fullscreen ? "退出全屏" : "全屏"}
          onClick={onFullscreen}
        >
          {fullscreen ? <Minimize2 /> : <Maximize2 />}
        </button>
      )}
      {shown && (
        <FloatingPanel
          key={panel ?? (inlineInsert ? "slash" : "bubble")}
          focusOnOpen={!!panel}
          anchor={refEl}
          placement={bubble ? "top" : "bottom-start"}
          label={
            bubble ? "选区格式" : panel === "link" ? "链接设置" : "编辑菜单"
          }
          className={bubble ? "ce-bubble" : ""}
        >
          {bubble ? (
            commands.format.filter((item) => !item.extended).map(toolButton)
          ) : panel === "link" ? (
            <LinkPanel editor={editor} close={() => close()} cancel={cancel} />
          ) : (
            <div className="ce-options">
              {items.map(menuItem)}
              {panel === "format" && (
                <div className="ce-block-overflow">
                  {commands.blocks.map(menuItem)}
                </div>
              )}
              {!items.length && <span className="ce-empty">无匹配内容</span>}
              {panel === "format" && (
                <div className="ce-history-overflow">{historyButtons}</div>
              )}
            </div>
          )}
        </FloatingPanel>
      )}
    </div>
  )
}
