"use client"

import {
  type Ref,
  useImperativeHandle,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react"
import { ChevronsUpDown } from "lucide-react"
import { EditorContent, useEditor, type Editor } from "@tiptap/react"
import { EditorState, TextSelection, NodeSelection } from "@tiptap/pm/state"
import { closeHistory } from "@tiptap/pm/history"
import {
  blankIds,
  blankWidth,
  contentText,
  fromText,
  serializeContent,
  contentError,
  type BlankResponses,
  type BlankSettings,
  type ContentRole,
  type QuestionContent,
  type ResolveAsset,
} from "./document"
import { questionExtensions, newId } from "./extensions"
import {
  NodeDialog,
  formulaTarget,
  type NodeDraft,
  type NodeTarget,
} from "./node-dialog"
import { Toolbar } from "./toolbar"
import {
  InsertPanel,
  panelLabels,
  type PanelKind,
  type PickAsset,
} from "./insert-panel"
import { QuestionPreview } from "./preview"
import "katex/dist/katex.min.css"
import "./styles.css"

export { QuestionPreview, type QuestionPreviewProps } from "./preview"
export {
  contentError,
  emptyContent,
  blankIds,
  fromText,
  contentText,
} from "./document"
export type {
  QuestionContent,
  BlankSettings,
  BlankResponses,
  AssetKind,
  ContentRole,
  ResolveAsset,
} from "./document"
export type { PickAsset } from "./insert-panel"

export type QuestionEditorHandle = { editBlank: (id: string) => void }

export interface QuestionEditorProps {
  actionsRef?: Ref<QuestionEditorHandle>
  value: QuestionContent
  onChange: (value: QuestionContent, settings: BlankSettings) => void
  blankSettings?: BlankSettings
  role?: ContentRole
  allowBlanks?: boolean
  defaultMode?: "simple" | "normal"
  readOnly?: boolean
  resolveAsset?: ResolveAsset
  hidePreviewButton?: boolean
  renderPreview?: (value: QuestionContent) => React.ReactNode
  pickAsset?: PickAsset
  ariaLabel?: string
  ariaInvalid?: boolean
  ariaDescribedBy?: string
}

export function QuestionEditor(props: QuestionEditorProps) {
  const allowBlanks =
    (props.role ?? "stem") === "stem" && (props.allowBlanks ?? true)
  const error = useMemo(
    () => contentError(props.value, allowBlanks),
    [props.value, allowBlanks]
  )
  if (error)
    return (
      <div role="alert" className="qe-error">
        无法加载试题内容。{error}
      </div>
    )
  if (props.readOnly && props.renderPreview)
    return props.renderPreview(props.value)
  if (props.readOnly)
    return (
      <QuestionPreview value={props.value} resolveAsset={props.resolveAsset} />
    )
  if (props.defaultMode === "simple")
    return <SwitchableEditor {...props} allowBlanks={allowBlanks} />
  return <Author {...props} allowBlanks={allowBlanks} />
}

function SwitchableEditor(props: QuestionEditorProps) {
  const plain = props.value.doc.content?.every(
    (block) =>
      block.type === "paragraph" &&
      !Object.values(block.attrs ?? {}).some((value) => value != null) &&
      (block.content ?? []).every(
        (node) => node.type === "text" && !node.marks?.length
      )
  )
  const [expanded, setExpanded] = useState(!plain)
  const [focusAfterSwitch, setFocusAfterSwitch] = useState(false)
  const textarea = useRef<HTMLTextAreaElement>(null)
  useLayoutEffect(() => {
    if (!expanded && focusAfterSwitch) textarea.current?.focus()
  }, [expanded, focusAfterSwitch])
  function switchMode(next: boolean) {
    setFocusAfterSwitch(true)
    setExpanded(next)
  }
  if (!expanded && plain)
    return (
      <div className="qe-simple">
        <textarea
          ref={textarea}
          rows={1}
          aria-label={props.ariaLabel ?? "试题正文"}
          aria-invalid={props.ariaInvalid || undefined}
          aria-describedby={props.ariaDescribedBy}
          value={contentText(props.value)}
          onChange={(event) =>
            props.onChange(
              {
                ...fromText(event.target.value),
                schemaVersion: props.value.schemaVersion,
              },
              {}
            )
          }
        />
        <div role="toolbar" aria-label="题目编辑工具">
          <button
            className="qe-mode-toggle"
            type="button"
            aria-label="展开编辑"
            title="展开编辑"
            aria-expanded={false}
            onClick={() => switchMode(true)}
          >
            <ChevronsUpDown size={16} aria-hidden="true" />
          </button>
        </div>
      </div>
    )
  return (
    <div className="qe-normal">
      <Author
        {...props}
        focusOnMount={focusAfterSwitch}
        onCollapse={plain ? () => switchMode(false) : undefined}
      />
      {!plain && (
        <div className="qe-mode-footer">
          <small>当前内容含富文本格式，需在完整编辑器中编辑</small>
        </div>
      )}
    </div>
  )
}

const emptySettings: BlankSettings = {}
const freshSetting = () => ({ answer: "", alternatives: [] as string[] })
function Author({
  actionsRef,
  value,
  onChange,
  blankSettings,
  allowBlanks = true,
  resolveAsset,
  pickAsset,
  hidePreviewButton = false,
  renderPreview,
  onCollapse,
  focusOnMount = false,
  ariaLabel = "试题正文",
  ariaInvalid,
  ariaDescribedBy,
}: QuestionEditorProps & { focusOnMount?: boolean; onCollapse?: () => void }) {
  const [panel, setPanel] = useState<PanelKind | null>(null)
  const [error, setError] = useState("")
  const [preview, setPreview] = useState(false)
  const [fullscreen, setFullscreen] = useState(false)
  const shell = useRef<HTMLDivElement>(null)
  useLayoutEffect(() => {
    if (!fullscreen || !shell.current) return
    const el = shell.current
    const overflow = document.body.style.overflow
    document.body.style.overflow = "hidden"
    // Use the top layer inside transformed or clipped host layouts, without remounting the editor.
    if (el.showPopover) {
      el.popover = "manual"
      el.showPopover()
    }
    // Nested modal dialogs handle Escape first. The editor can consume it inside the prose.
    const exitOnEscape = (event: KeyboardEvent) => {
      if (
        event.key !== "Escape" ||
        event.isComposing ||
        Array.from(document.querySelectorAll("dialog:modal")).some(
          (modal) => !modal.contains(el)
        )
      )
        return
      event.preventDefault()
      event.stopPropagation()
      setFullscreen(false)
    }
    document.addEventListener("keydown", exitOnEscape, true)
    return () => {
      document.removeEventListener("keydown", exitOnEscape, true)
      if (el.popover) {
        el.hidePopover()
        el.removeAttribute("popover")
      }
      document.body.style.overflow = overflow
    }
  }, [fullscreen])
  const [responses, setResponses] = useState<BlankResponses>({})
  const [target, setTarget] = useState<NodeTarget | null>(null)
  const cache = useRef(new Map(Object.entries(blankSettings ?? emptySettings)))
  const latest = useRef({ onChange, value })
  useLayoutEffect(() => {
    latest.current = { onChange, value }
    if (blankSettings) {
      for (const id of blankIds(value.doc))
        cache.current.set(
          id,
          Object.hasOwn(blankSettings, id) ? blankSettings[id] : freshSetting()
        )
    }
  }, [onChange, value, blankSettings])
  function emit(next: QuestionContent) {
    const settings = Object.fromEntries(
      blankIds(next.doc).map((id) => [
        id,
        cache.current.get(id) ?? freshSetting(),
      ])
    )
    latest.current.onChange(next, settings)
  }
  function openBlank(current: Editor) {
    const { selection, doc } = current.state
    setPanel(null)
    setError("")
    if (
      selection instanceof NodeSelection &&
      selection.node.type.name === "blank"
    ) {
      const id = selection.node.attrs.id
      setTarget({
        doc,
        selection,
        existing: true,
        number: blankIds(doc.toJSON()).indexOf(id) + 1,
        draft: {
          kind: "blank",
          widthCh: selection.node.attrs.widthCh,
          setting: cache.current.get(id) ?? freshSetting(),
        },
      })
      return
    }
    if (
      !(selection instanceof TextSelection) ||
      !selection.$from.sameParent(selection.$to) ||
      !selection.$from.parent.isTextblock ||
      selection.$from.parent.type.name === "codeBlock"
    ) {
      setError("请选择同一段中的文字或插入位置")
      return
    }
    let hasNode = false
    doc.nodesBetween(selection.from, selection.to, (node) => {
      if (node.isInline && !node.isText) hasNode = true
    })
    if (hasNode) {
      setError("选区内含公式、空位或图片，请只选择文字")
      return
    }
    if (
      !selection.$from.parent.canReplaceWith(
        selection.$from.index(),
        selection.$from.index(),
        current.schema.nodes.blank
      )
    ) {
      setError("当前位置不能插入空位")
      return
    }
    let number = 1
    doc.nodesBetween(0, selection.from, (n) => {
      if (n.type.name === "blank") number++
    })
    setTarget({
      doc,
      selection,
      existing: false,
      number,
      draft: {
        kind: "blank",
        widthCh: blankWidth.default,
        setting: {
          answer: doc.textBetween(selection.from, selection.to),
          alternatives: [],
        },
      },
    })
  }

  const activeEditor = useRef<Editor | null>(null)
  // The extension invokes these callbacks on editor events after mount.
  const extensions = useMemo(
    () =>
      // eslint-disable-next-line react-hooks/refs -- callbacks read the live editor only on user events.
      questionExtensions({
        allowBlanks,
        resolveAsset,
        onError: setError,
        onCopyBlank(source, id) {
          const item = cache.current.get(source)
          if (item)
            cache.current.set(id, {
              answer: item.answer,
              alternatives: [...item.alternatives],
            })
        },
        onBlank(pos) {
          const editor = activeEditor.current
          if (!editor) return
          editor.commands.setNodeSelection(pos)
          openBlank(editor)
        },
        onFormula(pos) {
          const editor = activeEditor.current
          if (!editor) return
          editor.commands.setNodeSelection(pos)
          setPanel(null)
          setTarget(formulaTarget(editor))
        },
      }),
    [allowBlanks, resolveAsset]
  )
  const inputAttributes = useMemo(() => {
    const attributes: Record<string, string> = {
      class: "qe-prose",
      role: "textbox",
      "aria-label": ariaLabel,
      "aria-multiline": "true",
    }
    if (ariaInvalid) attributes["aria-invalid"] = "true"
    if (ariaDescribedBy) attributes["aria-describedby"] = ariaDescribedBy
    return attributes
  }, [ariaLabel, ariaInvalid, ariaDescribedBy])
  const editor = useEditor(
    {
      immediatelyRender: false,
      autofocus: focusOnMount ? "end" : false,
      enableInputRules: false,
      enablePasteRules: false,
      extensions,
      content: value.doc,
      editorProps: {
        attributes: inputAttributes,
        handleDoubleClickOn(view, _pos, node, nodePos) {
          if (
            !Object.hasOwn(panelLabels, node.type.name) ||
            node.type.name === "link"
          )
            return false
          const active = activeEditor.current
          if (!active) return false
          active.commands.setNodeSelection(nodePos)
          setPanel(node.type.name as PanelKind)
          view.focus()
          return true
        },
        handleKeyDown(view, event) {
          const selected = view.state.selection
          if (
            event.key !== "Enter" ||
            event.isComposing ||
            !(selected instanceof NodeSelection) ||
            !activeEditor.current
          )
            return false
          if (selected.node.type.name === "blank") {
            openBlank(activeEditor.current)
            return true
          }
          if (["inlineMath", "blockMath"].includes(selected.node.type.name)) {
            setPanel(null)
            setTarget(formulaTarget(activeEditor.current))
            return true
          }
          return false
        },
      },
      onUpdate({ editor: current }) {
        setError("")
        emit(
          serializeContent(
            current.getJSON(),
            latest.current.value.schemaVersion
          )
        )
      },
    },
    [allowBlanks, resolveAsset]
  )
  useLayoutEffect(() => {
    if (editor && editor.options.editorProps.attributes !== inputAttributes) {
      editor.setOptions({
        editorProps: {
          ...editor.options.editorProps,
          attributes: inputAttributes,
        },
      })
    }
  }, [editor, inputAttributes])
  useLayoutEffect(() => {
    activeEditor.current = editor
  }, [editor])
  useEffect(() => {
    if (!editor) return
    const next = editor.schema.nodeFromJSON(value.doc)
    if (editor.state.doc.eq(next)) return
    // An external document replacement starts its own undo and answer history.
    editor.view.updateState(
      EditorState.create({ doc: next, plugins: editor.state.plugins })
    )
    cache.current = new Map(Object.entries(blankSettings ?? emptySettings))
    // Reset preview and transient controls together with the external editor state.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setResponses({})
    setPanel(null)
    setError("")
    setTarget(null)
  }, [editor, value, blankSettings])
  useImperativeHandle(actionsRef, () => ({
    editBlank(id) {
      if (!editor) return
      editor.state.doc.descendants((node, position) => {
        if (node.type.name === "blank" && node.attrs.id === id) {
          setPreview(false)
          editor.commands.setNodeSelection(position)
          openBlank(editor)
        }
      })
    },
  }))
  if (!editor) return <div className="qe-shell" aria-busy="true" />
  function commit(draft: NodeDraft) {
    if (!target || !editor || target.doc !== editor.state.doc)
      return "正文已更新，请重新选择编辑位置"
    const { selection } = target
    if (
      draft.kind === "blank" &&
      target.existing &&
      selection instanceof NodeSelection
    ) {
      cache.current.set(selection.node.attrs.id, draft.setting)
      if (selection.node.attrs.widthCh === draft.widthCh) emit(value)
      else
        editor.view.dispatch(
          closeHistory(editor.state.tr).setNodeAttribute(
            selection.from,
            "widthCh",
            draft.widthCh
          )
        )
      return
    }
    const id = draft.kind === "blank" ? newId() : undefined
    const node = editor.schema.nodes[draft.kind].create(
      draft.kind === "blank"
        ? { id, widthCh: draft.widthCh }
        : { latex: draft.latex }
    )
    const tr = closeHistory(editor.state.tr)
      .setSelection(selection)
      .replaceSelectionWith(node, false)
    // Some parent schemas (for example code blocks) cannot fit this node.
    let inserted = false
    tr.doc.descendants((n) => {
      if (n === node) inserted = true
    })
    if (!inserted) return "当前位置不能插入此内容"
    if (draft.kind === "blank" && id) cache.current.set(id, draft.setting)
    editor.view.dispatch(tr.scrollIntoView())
    if (!editor.state.doc.eq(tr.doc)) return "当前位置不能保存此内容"
  }
  return (
    <div
      ref={shell}
      className="qe-shell"
      data-fullscreen={fullscreen || undefined}
    >
      <Toolbar
        onCollapse={onCollapse}
        allowAssets={!!pickAsset}
        editor={editor}
        allowBlanks={allowBlanks}
        insertBlank={() => openBlank(editor)}
        openFormula={() => {
          setPanel(null)
          setError("")
          setTarget(formulaTarget(editor))
        }}
        panel={(kind) => {
          setPanel(kind)
          setError("")
        }}
        fullscreen={fullscreen}
        toggleFullscreen={() => setFullscreen((s) => !s)}
        hidePreviewButton={hidePreviewButton}
        previewing={preview}
        preview={() => {
          setPanel(null)
          setPreview((p) => !p)
        }}
      />
      <div className="qe-body">
        <div hidden={preview}>
          {panel && (
            <InsertPanel
              key={panel}
              kind={panel}
              editor={editor}
              pickAsset={pickAsset}
              close={() => setPanel(null)}
            />
          )}
          {error && (
            <p className="qe-error" role="alert">
              {error}
            </p>
          )}
          <EditorContent editor={editor} />
          {target && (
            <NodeDialog
              target={target}
              commit={commit}
              finish={(saved) => {
                setTarget(null)
                if (!saved && editor.state.doc === target.doc)
                  editor.view.dispatch(
                    editor.state.tr.setSelection(target.selection)
                  )
                editor.view.focus()
              }}
            />
          )}
        </div>
        {preview &&
          (renderPreview ? (
            <div className="qe-custom-preview">{renderPreview(value)}</div>
          ) : (
            <QuestionPreview
              value={value}
              resolveAsset={resolveAsset}
              responses={responses}
              onResponsesChange={setResponses}
            />
          ))}
      </div>
    </div>
  )
}
