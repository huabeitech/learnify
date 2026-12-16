import { Node, Extension, type JSONContent } from "@tiptap/core"
import StarterKit from "@tiptap/starter-kit"
import TextAlign from "@tiptap/extension-text-align"
import { TableKit } from "@tiptap/extension-table"
import Subscript from "@tiptap/extension-subscript"
import Superscript from "@tiptap/extension-superscript"
import Highlight from "@tiptap/extension-highlight"
import { Color, TextStyle } from "@tiptap/extension-text-style"
import { BlockMath, InlineMath } from "@tiptap/extension-mathematics"
import {
  Fragment,
  Slice,
  type Node as PMNode,
  type DOMOutputSpec,
} from "@tiptap/pm/model"
import { Plugin } from "@tiptap/pm/state"
import { Decoration, DecorationSet } from "@tiptap/pm/view"
import {
  contentError,
  serializeContent,
  blankWidth,
  safeAssetURL,
  type AssetKind,
  type ResolveAsset,
} from "./document"

export const newId = () =>
  "b_" +
  Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
    byte.toString(16).padStart(2, "0")
  ).join("")
export interface ExtensionOptions {
  allowBlanks: boolean
  resolveAsset?: ResolveAsset
  zoomImages?: boolean
  onCopyBlank?: (oldId: string, newId: string) => void
  onError?: (message: string) => void
  onBlank?: (position: number) => void
  onFormula?: (position: number) => void
  answering?: boolean
  readAnswer?: (id: string) => string
  answersReadOnly?: boolean
  onAnswer?: (id: string, value: string) => void
}
const attrs = (defaults: Record<string, unknown>) =>
  Object.fromEntries(
    Object.entries(defaults).map(([name, value]) => [name, { default: value }])
  )

// Keep versioned resource IDs on the clipboard. URLs only exist in the rendered view.
function htmlAttrs(name: string, data: Record<string, unknown>) {
  return { "data-q-node": name, "data-q-attrs": JSON.stringify(data) }
}
function parseRule(name: string) {
  return [
    {
      tag: `[data-q-node="${name}"]`,
      getAttrs: (el: HTMLElement) => {
        try {
          return JSON.parse(el.getAttribute("data-q-attrs") || "{}")
        } catch {
          return false
        }
      },
    },
  ]
}

function assetNode(name: AssetKind, options: ExtensionOptions) {
  const image = name === "figure" || name === "inlineImage"
  return Node.create({
    name,
    group: name === "inlineImage" ? "inline" : "block",
    inline: name === "inlineImage",
    atom: name !== "figure",
    content: name === "figure" ? "caption?" : undefined,
    addAttributes: () =>
      attrs({
        assetId: null,
        ...(image ? { alt: "" } : { label: "" }),
        ...(name === "figure"
          ? { widthPct: 100, align: "center", instanceId: null }
          : {}),
      }),
    parseHTML: () => parseRule(name),
    renderHTML({ node }) {
      const data = node.attrs
      const url = safeAssetURL(options.resolveAsset?.(data.assetId))
      const label = image ? data.alt : data.label
      let media: DOMOutputSpec = ["span", { class: "qe-missing" }, label]
      if (url && image) {
        media = ["img", { src: url, alt: label }]
        if (options.zoomImages)
          media = [
            "button",
            {
              type: "button",
              "data-q-image-zoom": "",
              "aria-label": label ? `放大查看：${label}` : "放大查看图片",
            },
            media,
          ]
      } else if (url && name === "attachment")
        media = [
          "a",
          { href: url, target: "_blank", rel: "noopener noreferrer" },
          label,
        ]
      else if (url)
        media = [
          name,
          { src: url, controls: "", preload: "metadata", "aria-label": label },
        ]
      const meta = htmlAttrs(name, data)
      if (name === "figure")
        return [
          "figure",
          {
            ...meta,
            "data-align": data.align,
            style: `width:${data.widthPct}%`,
          },
          media,
          ["div", 0],
        ]
      return [name === "inlineImage" ? "span" : "div", meta, media]
    },
  })
}

function layoutNode(name: string, content: string) {
  return Node.create({
    name,
    content,
    isolating: name !== "caption",
    addAttributes: () => (name === "columns" ? attrs({ ratios: [1, 1] }) : {}),
    parseHTML: () => parseRule(name),
    renderHTML({ node }) {
      return [
        name === "caption" ? "figcaption" : "div",
        {
          ...htmlAttrs(name, node.attrs),
          ...(name === "columns"
            ? {
                style: `--qe-columns:${node.attrs.ratios.map((ratio: number) => `minmax(0,${ratio}fr)`).join(" ")}`,
              }
            : {}),
        },
        0,
      ]
    },
  })
}

export function questionExtensions(options: ExtensionOptions) {
  const clipboardOrigin = newId()
  const blank = Node.create({
    name: "blank",
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () => attrs({ id: null, widthCh: blankWidth.default }),
    parseHTML: () => parseRule("blank"),
    renderHTML: ({ node }) => [
      "span",
      { ...htmlAttrs("blank", node.attrs), "data-q-origin": clipboardOrigin },
      "____",
    ],
    addNodeView() {
      return ({ node, decorations, getPos }) => {
        const id = node.attrs.id
        const dom = document.createElement(
          options.answering ? "input" : "button"
        )
        dom.dataset.blankId = id
        dom.className = "qe-blank"
        dom.contentEditable = "false"
        if (dom instanceof HTMLButtonElement) {
          dom.type = "button"
          dom.addEventListener("click", () => {
            const pos = getPos()
            if (typeof pos === "number") options.onBlank?.(pos)
          })
        }
        if (dom instanceof HTMLInputElement) {
          dom.autocomplete = "off"
          dom.readOnly = !!options.answersReadOnly
          dom.value = options.readAnswer?.(id) ?? ""
          dom.addEventListener("input", () => options.onAnswer?.(id, dom.value))
        }
        function label(ds: typeof decorations) {
          const index = ds.find((d) => d.spec.blankIndex)?.spec.blankIndex
          const text = `空 ${index ?? ""}`
          dom.setAttribute("aria-label", text)
          if (dom instanceof HTMLButtonElement) dom.textContent = text
        }
        dom.style.setProperty("--qe-blank-width", node.attrs.widthCh + "ch")
        label(decorations)
        return {
          dom,
          stopEvent: () => true,
          ignoreMutation: () => true,
          update(next, ds) {
            if (next.type !== node.type || next.attrs.id !== id) return false
            dom.style.setProperty("--qe-blank-width", next.attrs.widthCh + "ch")
            label(ds)
            return true
          },
        }
      }
    },
  })
  const contract = Extension.create({
    name: "questionContract",
    addProseMirrorPlugins() {
      let cutIds = new Set<string>()
      const localClipboardIds = new Set<string>()
      let movingDrag = false
      return [
        new Plugin({
          filterTransaction(tr) {
            if (!tr.docChanged) return true
            const json: JSONContent = tr.doc.toJSON()
            // A text selection can cross an inline atom. Only text carries marks on the wire.
            function clearAtomMarks(node: JSONContent) {
              if (node.type !== "text") delete node.marks
              node.content?.forEach(clearAtomMarks)
            }
            clearAtomMarks(json)
            const error = contentError(
              serializeContent(json),
              options.allowBlanks
            )
            if (error) options.onError?.(error)
            return !error
          },
          appendTransaction(transactions, _previous, state) {
            if (!transactions.some((tr) => tr.docChanged)) return null
            const cleanup = state.tr
            state.doc.descendants((node, pos) => {
              if (!node.isText && node.marks.length) {
                for (const mark of node.marks) cleanup.removeNodeMark(pos, mark)
              }
            })
            return cleanup.docChanged ? cleanup : null
          },
          props: {
            decorations(state) {
              let index = 0
              const list: Decoration[] = []
              state.doc.descendants((n, pos) => {
                if (n.type.name === "blank")
                  list.push(
                    Decoration.node(
                      pos,
                      pos + n.nodeSize,
                      {},
                      { blankIndex: ++index }
                    )
                  )
              })
              return DecorationSet.create(state.doc, list)
            },
            handleDOMEvents: {
              cut(view) {
                cutIds = new Set()
                view.state.selection.content().content.descendants((n) => {
                  if (n.type.name === "blank") cutIds.add(n.attrs.id)
                })
                return false
              },
              copy() {
                cutIds.clear()
                return false
              },
              drop(view, event) {
                const copyKey = /Mac|iPhone|iPad/.test(navigator.platform)
                  ? event.altKey
                  : event.ctrlKey
                movingDrag = !!view.dragging && !copyKey
                return false
              },
            },
            transformPastedHTML(html) {
              localClipboardIds.clear()
              const template = document.createElement("template")
              template.innerHTML = html
              for (const el of template.content.querySelectorAll(
                `[data-q-origin="${clipboardOrigin}"]`
              )) {
                try {
                  localClipboardIds.add(
                    JSON.parse(el.getAttribute("data-q-attrs") || "{}").id
                  )
                } catch {
                  /* Invalid custom nodes are rejected by the schema. */
                }
              }
              return html
            },
            transformPasted(slice, view) {
              const localDrag = view.dragging?.slice === slice
              if (localDrag && movingDrag) {
                movingDrag = false
                return slice
              }
              const present = new Set<string>()
              view.state.doc.descendants((n) => {
                if (n.type.name === "blank") present.add(n.attrs.id)
              })
              function copy(f: Fragment): Fragment {
                const nodes: PMNode[] = []
                f.forEach((n) => {
                  if (
                    n.type.name === "blank" &&
                    !(
                      localClipboardIds.has(n.attrs.id) &&
                      cutIds.has(n.attrs.id) &&
                      !present.has(n.attrs.id)
                    )
                  ) {
                    const id = newId()
                    if (localDrag || localClipboardIds.has(n.attrs.id))
                      options.onCopyBlank?.(n.attrs.id, id)
                    nodes.push(n.type.create({ ...n.attrs, id }))
                  } else if (n.type.name === "figure" && n.attrs.instanceId) {
                    nodes.push(
                      n.type.create(
                        { ...n.attrs, instanceId: newId() },
                        copy(n.content)
                      )
                    )
                  } else nodes.push(n.isLeaf ? n : n.copy(copy(n.content)))
                })
                return Fragment.fromArray(nodes)
              }
              const result = new Slice(
                copy(slice.content),
                slice.openStart,
                slice.openEnd
              )
              cutIds.clear()
              localClipboardIds.clear()
              return result
            },
          },
        }),
      ]
    },
  })
  return [
    StarterKit.configure({
      document: false,
      horizontalRule: false,
      trailingNode: false,
      heading: { levels: [1, 2, 3] },
      link: {
        openOnClick: false,
        autolink: false,
        linkOnPaste: false,
        isAllowedUri: (url) => /^https:\/\//i.test(url),
      },
    }),
    Node.create({ name: "doc", topNode: true, content: "(block | columns)+" }),
    TextAlign.configure({ types: ["paragraph", "heading"] }),
    TableKit,
    TextStyle,
    Color,
    Highlight.configure({ multicolor: true }),
    Subscript.extend({ excludes: "superscript" }),
    Superscript.extend({ excludes: "subscript" }),
    InlineMath.configure({
      katexOptions: { trust: false, throwOnError: false, displayMode: false },
      onClick: (_node, pos) => options.onFormula?.(pos),
    }),
    BlockMath.configure({
      katexOptions: { trust: false, throwOnError: false, displayMode: true },
      onClick: (_node, pos) => options.onFormula?.(pos),
    }),
    blank,
    layoutNode("columns", "column{2,3}"),
    layoutNode("column", "block+"),
    layoutNode("caption", "(text | inlineMath)*"),
    ...(["figure", "inlineImage", "audio", "video", "attachment"] as const).map(
      (name) => assetNode(name, options)
    ),
    contract,
  ]
}
