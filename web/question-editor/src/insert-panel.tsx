import { useState, useRef } from "react"
import type { Editor, JSONContent } from "@tiptap/core"
import { NodeSelection } from "@tiptap/pm/state"
import { type AssetKind } from "./document"

export type PanelKind = AssetKind | "link" | "columns"
export const panelLabels: Record<PanelKind, string> = {
  inlineImage: "行内图片",
  figure: "插图",
  audio: "音频",
  video: "视频",
  attachment: "附件",
  link: "链接",
  columns: "分栏",
}
export type PickAsset = (
  kind: AssetKind
) => Promise<{ assetId: string; label: string } | null>

export function InsertPanel({
  kind,
  editor,
  close,
  pickAsset,
}: {
  kind: PanelKind
  editor: Editor
  close: () => void
  pickAsset?: PickAsset
}) {
  const selection = editor.state.selection
  const existing =
    selection instanceof NodeSelection && selection.node.type.name === kind
      ? selection.node
      : undefined
  const initial = existing?.attrs ?? {}
  const asset = kind !== "link" && kind !== "columns"
  const image = kind === "inlineImage" || kind === "figure"
  const [source, setSource] = useState<string>(
    initial.assetId ??
      (kind === "link" ? editor.getAttributes("link").href : "") ??
      ""
  )
  const [label, setLabel] = useState<string>(initial.alt ?? initial.label ?? "")
  const [width, setWidth] = useState<number>(initial.widthPct ?? 100)
  const [instanceId, setInstanceId] = useState<string>(initial.instanceId ?? "")
  const [align, setAlign] = useState<string>(initial.align ?? "center")
  const [ratios, setRatios] = useState<string>(
    initial.ratios?.join(":") ?? "1:1"
  )
  const [error, setError] = useState("")
  const [picking, setPicking] = useState(false)
  async function choose() {
    if (!pickAsset || !asset) return
    setPicking(true)
    try {
      const picked = await pickAsset(kind)
      if (picked) {
        setSource(picked.assetId)
        setLabel(picked.label)
      }
    } catch {
      setError("资源选择失败，请重试")
    } finally {
      setPicking(false)
    }
  }
  const panel = useRef<HTMLDivElement>(null)
  function submit() {
    if (picking) return
    for (const field of panel.current?.querySelectorAll("input") ?? []) {
      if (!field.reportValidity()) return
    }
    let node: JSONContent
    let chain = editor.chain().focus()
    if (kind === "link") {
      try {
        if (new URL(source).protocol !== "https:") throw Error()
      } catch {
        setError("请输入完整的 HTTPS 地址")
        return
      }
      chain = chain.extendMarkRange("link")
      if (editor.state.selection.empty && !editor.isActive("link"))
        chain.insertContent({
          type: "text",
          text: source,
          marks: [{ type: "link", attrs: { href: source } }],
        })
      else chain.setLink({ href: source })
      chain.run()
      close()
      return
    }
    if (kind === "columns") {
      if (!/^\s*[1-9]\d*\s*:\s*[1-9]\d*(?:\s*:\s*[1-9]\d*)?\s*$/.test(ratios)) {
        setError("请输入两栏或三栏的比例，例如 2:1")
        return
      }
      const parts = ratios.split(":").map(Number)
      if (existing && existing.childCount !== parts.length) {
        setError("调整已有分栏时请保留栏数，以保留各栏内容")
        return
      }
      node = {
        type: kind,
        attrs: { ratios: parts },
        content:
          existing?.toJSON().content ??
          parts.map(() => ({
            type: "column",
            content: [{ type: "paragraph" }],
          })),
      }
    } else {
      if (!source.trim() || !label.trim()) {
        setError("请填写资源版本 ID 和说明")
        return
      }
      node = {
        type: kind,
        attrs: {
          ...initial,
          assetId: source.trim(),
          [image ? "alt" : "label"]: label.trim(),
        },
      }
      if (kind === "figure") {
        if (instanceId && !/^[a-z][a-z0-9_-]{0,63}$/.test(instanceId)) {
          setError(
            "实例 ID 须以小写字母开头，仅使用小写字母、数字、下划线或短横线，最多 64 位"
          )
          return
        }
        Object.assign(node.attrs!, {
          widthPct: width,
          align,
          instanceId: instanceId || null,
        })
        node.content = existing?.toJSON().content ?? [{ type: "caption" }]
      }
    }
    if (existing)
      chain.insertContentAt({ from: selection.from, to: selection.to }, node)
    else chain.insertContent(node)
    if (!chain.run()) {
      setError("当前位置不能插入此内容")
      return
    }
    close()
  }
  return (
    <div
      ref={panel}
      role="group"
      aria-label={panelLabels[kind]}
      className="qe-panel"
      onKeyDown={(e) => {
        if (
          e.key === "Enter" &&
          e.target instanceof HTMLInputElement &&
          !e.nativeEvent.isComposing
        ) {
          e.preventDefault()
          e.stopPropagation()
          submit()
        }
        if (e.key === "Escape") {
          e.preventDefault()
          e.stopPropagation()
          close()
          editor.commands.focus()
        }
      }}
    >
      <strong>{panelLabels[kind]}</strong>
      {kind === "columns" ? (
        <label>
          栏宽比例
          <input
            autoFocus
            required
            value={ratios}
            onChange={(e) => setRatios(e.target.value)}
          />
        </label>
      ) : (
        <label>
          {kind === "link" ? "HTTPS 地址" : "资源版本 ID"}
          <input
            autoFocus
            required
            value={source}
            onChange={(e) => setSource(e.target.value)}
          />
        </label>
      )}
      {asset && (
        <>
          <label>
            {image ? "替代文字" : "资源名称"}
            <input
              required
              value={label}
              onChange={(e) => setLabel(e.target.value)}
            />
          </label>
          {pickAsset && (
            <button type="button" disabled={picking} onClick={choose}>
              选择文件
            </button>
          )}
        </>
      )}
      {kind === "figure" && (
        <>
          <label>
            实例 ID（可选）
            <input
              value={instanceId}
              onChange={(e) => setInstanceId(e.target.value)}
            />
          </label>
          <label>
            宽度（%）
            <input
              type="number"
              required
              min="1"
              max="100"
              value={width}
              onChange={(e) => setWidth(e.target.valueAsNumber)}
            />
          </label>
          <label>
            图片对齐
            <select value={align} onChange={(e) => setAlign(e.target.value)}>
              <option value="left">左对齐</option>
              <option value="center">居中</option>
              <option value="right">右对齐</option>
            </select>
          </label>
        </>
      )}
      <button
        type="button"
        className="qe-primary"
        onClick={submit}
        disabled={picking}
      >
        确定
      </button>
      <button
        type="button"
        onClick={() => {
          close()
          editor.commands.focus()
        }}
      >
        取消
      </button>
      {error && <span role="alert">{error}</span>}
    </div>
  )
}
