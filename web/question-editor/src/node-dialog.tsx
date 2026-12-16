import { useCallback, useId, useMemo, useRef, useState } from "react"
import type { Editor } from "@tiptap/core"
import { NodeSelection, Selection } from "@tiptap/pm/state"
import type { Node as DocumentNode } from "@tiptap/pm/model"
import katex from "katex"
import { Sigma } from "lucide-react"
import { blankWidth, type BlankSettings } from "./document"

import { VisualFormula, type VisualFormulaHandle } from "./visual-formula"
import { EditorDialog } from "./editor-dialog"

export type FormulaKind = "inlineMath" | "blockMath"
export type NodeDraft =
  | { kind: "blank"; widthCh: number; setting: BlankSettings[string] }
  | { kind: FormulaKind; latex: string }
export interface NodeTarget {
  doc: DocumentNode
  selection: Selection
  existing: boolean
  draft: NodeDraft
  number?: number
}

export function formulaTarget(editor: Editor): NodeTarget {
  const { doc, selection } = editor.state
  const node = selection instanceof NodeSelection ? selection.node : undefined
  const existing =
    node?.type.name === "inlineMath" || node?.type.name === "blockMath"
  return {
    doc,
    selection,
    existing,
    draft: {
      kind: existing ? (node.type.name as FormulaKind) : "inlineMath",
      latex: existing
        ? node.attrs.latex
        : doc.textBetween(selection.from, selection.to, " "),
    },
  }
}

function BlankPreview({
  selection,
  width,
  number,
}: {
  selection: Selection
  width: number
  number?: number
}) {
  const { $from, $to } = selection
  const parent = $from.parent
  const start = Math.max(0, $from.parentOffset - 36)
  const end = Math.min(parent.content.size, $to.parentOffset + 36)
  const leafText = (node: DocumentNode) => {
    if (node.type.name === "blank") return "＿＿"
    if (node.type.name === "hardBreak") return " "
    return node.attrs.alt || node.attrs.latex || "…"
  }
  return (
    <figure className="qe-blank-sample">
      <figcaption>空位预览</figcaption>
      <p>
        {start > 0 && "…"}
        {parent.textBetween(start, $from.parentOffset, "", leafText)}
        <span
          className="qe-blank"
          aria-label={`第 ${number} 空`}
          style={{ width: width + "ch" }}
        />
        {parent.textBetween($to.parentOffset, end, "", leafText)}
        {end < parent.content.size && "…"}
      </p>
    </figure>
  )
}

interface NodeDialogProps {
  target: NodeTarget
  commit: (draft: NodeDraft) => string | undefined
  finish: (saved: boolean) => void
}

export function NodeDialog(props: NodeDialogProps) {
  const initial = props.target.draft
  return initial.kind === "blank" ? (
    <BlankDialog {...props} initial={initial} />
  ) : (
    <FormulaDialog {...props} initial={initial} />
  )
}

function renderFormula(latex: string, kind: FormulaKind) {
  if (!latex.trim()) return {}
  try {
    return {
      html: katex.renderToString(latex, {
        displayMode: kind === "blockMath",
        trust: false,
        throwOnError: true,
      }),
    }
  } catch {
    return { error: "公式无法解析，请检查 LaTeX 源码" }
  }
}

function FormulaDialog({
  target,
  commit,
  finish,
  initial,
}: NodeDialogProps & {
  initial: Extract<NodeDraft, { kind: FormulaKind }>
}) {
  const input = useRef<HTMLTextAreaElement>(null)
  const field = useRef<VisualFormulaHandle | null>(null)
  const [source, setSource] = useState(false)
  const radioName = useId()
  const errorId = useId()
  const [kind, setKind] = useState<FormulaKind>(initial.kind)
  const [latex, setLatex] = useState(initial.latex)
  const [error, setError] = useState("")
  const clearError = useCallback(() => setError(""), [])
  const preview = useMemo(
    () => (source ? renderFormula(latex, kind) : {}),
    [source, latex, kind]
  )
  function save() {
    const value = field.current?.readLatex() ?? latex
    if (!source && /\\placeholder\b/.test(value)) {
      setError("请填完公式中的占位框")
      field.current?.focus()
      return false
    }
    const parsed = source ? preview : renderFormula(value, kind)
    if (!value.trim() || parsed.error) {
      setError(parsed.error ?? "请输入公式")
      if (source) input.current?.focus()
      else field.current?.focus()
      return false
    }
    const message = commit({ kind, latex: value })
    if (message) setError(message)
    return !message
  }
  return (
    <EditorDialog
      title={target.existing ? "编辑公式" : "插入公式"}
      icon={<Sigma size={18} />}
      initialFocus={input}
      confirmLabel="确定"
      onConfirm={save}
      onClose={finish}
    >
      <fieldset>
        <legend>显示方式</legend>
        <div className="qe-modes">
          {(["inlineMath", "blockMath"] as const).map((v) => (
            <label key={v}>
              <input
                type="radio"
                name={radioName}
                checked={kind === v}
                onChange={() => setKind(v)}
              />
              {v === "inlineMath" ? "行内公式" : "独立公式"}
            </label>
          ))}
        </div>
      </fieldset>
      <div className="qe-formula-entry">
        <div className="qe-formula-entry-heading">
          <span>{source ? "LaTeX 源码" : "编辑公式"}</span>
          <button
            type="button"
            onClick={() => {
              if (field.current) setLatex(field.current.readLatex())
              setSource(!source)
              setError("")
            }}
          >
            {source ? "切换到可视化编辑" : "切换到 LaTeX 源码"}
          </button>
        </div>
        {source ? (
          <textarea
            ref={input}
            autoFocus
            aria-label="LaTeX 源码"
            className="qe-latex-input"
            spellCheck={false}
            rows={2}
            placeholder={"例如 \\frac{a}{b}"}
            value={latex}
            aria-invalid={!!(preview.error || error)}
            aria-describedby={preview.error || error ? errorId : undefined}
            onChange={(e) => {
              setLatex(e.target.value)
              clearError()
            }}
          />
        ) : (
          <VisualFormula
            initialValue={latex}
            fieldRef={field}
            onEdit={clearError}
          />
        )}
      </div>
      {source && (
        <div className="qe-math-preview">
          <span>公式预览</span>
          {preview.html ? (
            <div dangerouslySetInnerHTML={{ __html: preview.html }} />
          ) : (
            <div>{latex.trim() ? "请检查公式" : "输入公式后显示预览"}</div>
          )}
        </div>
      )}
      {(error || (source && preview.error)) && (
        <p id={errorId} role="alert">
          {error || preview.error}
        </p>
      )}
    </EditorDialog>
  )
}

function BlankDialog({
  target,
  commit,
  finish,
  initial,
}: NodeDialogProps & {
  initial: Extract<NodeDraft, { kind: "blank" }>
}) {
  const input = useRef<HTMLInputElement>(null)
  const [answer, setAnswer] = useState(initial.setting.answer)
  const [alternatives, setAlternatives] = useState(
    initial.setting.alternatives.join("\n")
  )
  const [width, setWidth] = useState(String(initial.widthCh))
  const alternativesInput = useRef<HTMLTextAreaElement>(null)
  const alternativesHintId = useId()
  const widthId = useId()
  const widthHintId = useId()
  const [widthTouched, setWidthTouched] = useState(false)
  const widthValue = Number(width)
  const validWidth =
    Number.isInteger(widthValue) &&
    widthValue >= blankWidth.minimum &&
    widthValue <= blankWidth.maximum
  const widthError = widthTouched && !validWidth
  const widthInput = useRef<HTMLInputElement>(null)
  const [error, setError] = useState("")
  function save() {
    if (!validWidth) {
      setWidthTouched(true)
      widthInput.current?.focus()
      return false
    }
    const message = commit({
      kind: "blank",
      widthCh: widthValue,
      setting: {
        answer,
        alternatives: alternatives
          .split("\n")
          .map((v) => v.trim())
          .filter(Boolean),
      },
    })
    if (message) setError(message)
    return !message
  }
  return (
    <EditorDialog
      title={`${target.existing ? "编辑" : "插入"}第 ${target.number} 空`}
      layout="split"
      initialFocus={input}
      confirmLabel={target.existing ? "保存空位" : "插入空位"}
      onConfirm={save}
      onClose={finish}
    >
      <div className="qe-blank-answers">
        <label>
          标准答案
          <input
            ref={input}
            onKeyDown={(event) => {
              if (
                event.key !== "Enter" ||
                event.ctrlKey ||
                event.metaKey ||
                event.nativeEvent.isComposing ||
                event.nativeEvent.keyCode === 229
              )
                return
              event.preventDefault()
              alternativesInput.current?.focus()
            }}
            type="text"
            placeholder="输入标准答案（选填）"
            value={answer}
            onChange={(e) => setAnswer(e.target.value)}
          />
        </label>
        <label>
          其他可接受答案
          <textarea
            ref={alternativesInput}
            rows={2}
            aria-describedby={alternativesHintId}
            value={alternatives}
            onChange={(e) => setAlternatives(e.target.value)}
          />
        </label>
        <p id={alternativesHintId} className="qe-field-hint">
          每行一种写法
        </p>
      </div>
      <div className="qe-blank-display">
        <BlankPreview
          selection={target.selection}
          number={target.number}
          width={validWidth ? widthValue : initial.widthCh}
        />
        <div className="qe-width-row">
          <label htmlFor={widthId}>填写宽度</label>
          <div className="qe-width-value">
            <input
              type="number"
              id={widthId}
              ref={widthInput}
              min={blankWidth.minimum}
              max={blankWidth.maximum}
              step={1}
              value={width}
              aria-invalid={widthError}
              aria-describedby={widthHintId}
              onBlur={() => setWidthTouched(true)}
              onChange={(e) => setWidth(e.target.value)}
            />
            <span>字符</span>
          </div>
        </div>
        <p
          id={widthHintId}
          className="qe-field-hint"
          role={widthError ? "alert" : undefined}
        >
          {widthError
            ? `请输入 ${blankWidth.minimum} 至 ${blankWidth.maximum} 之间的整数宽度`
            : `范围 ${blankWidth.minimum}–${blankWidth.maximum}，仅影响显示宽度。`}
        </p>
      </div>
      {error && <p role="alert">{error}</p>}
    </EditorDialog>
  )
}
