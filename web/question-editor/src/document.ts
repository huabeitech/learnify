import type { JSONContent } from "@tiptap/core"
import Ajv2020 from "ajv/dist/2020"
import katex from "katex"
import schema from "./question-content.schema.json"

export interface QuestionContent {
  schemaVersion: 1 | 2
  doc: JSONContent
}
export type BlankSettings = Record<
  string,
  { answer: string; alternatives: string[] }
>
export type BlankResponses = Record<string, string>
export type ContentRole =
  "stem" | "option" | "material" | "explanation" | "answer"
export type AssetKind =
  "inlineImage" | "figure" | "audio" | "video" | "attachment"
export type ResolveAsset = (assetId: string) => string | undefined
export const emptyContent = (): QuestionContent => ({
  schemaVersion: 1,
  doc: { type: "doc", content: [{ type: "paragraph" }] },
})
const validate = new Ajv2020({ strictTuples: false }).compile<QuestionContent>(
  schema
)

export const blankWidth = schema.$defs.blank.properties.attrs.properties.widthCh

// Tiptap supplies default attributes even when reading v1. Keep default-width documents portable.
export function serializeContent(
  doc: JSONContent,
  version: QuestionContent["schemaVersion"] = 1
): QuestionContent {
  function visit(node: JSONContent) {
    if (node.type === "blank") {
      if (node.attrs?.widthCh === blankWidth.default)
        node.attrs = { id: node.attrs.id }
      else if (node.attrs?.widthCh !== undefined) version = 2
    }
    node.content?.forEach(visit)
  }
  visit(doc)
  return { schemaVersion: version, doc }
}

export function blankIds(doc: JSONContent): string[] {
  const ids: string[] = []
  function walk(node: JSONContent) {
    if (node.type === "blank") ids.push(node.attrs!.id)
    node.content?.forEach(walk)
  }
  walk(doc)
  return ids
}

export function formulaError(
  latex: string,
  displayMode = false
): string | undefined {
  try {
    katex.renderToString(latex, {
      throwOnError: true,
      trust: false,
      displayMode,
    })
  } catch {
    return "公式无法解析，请检查 LaTeX 源码"
  }
}

function tableError(table: JSONContent): string | undefined {
  const rows = table.content ?? []
  let width: number | undefined
  // Track intervals rather than allocating an array proportional to an imported colspan.
  let carried: { from: number; to: number; endRow: number }[] = []
  for (const [rowIndex, row] of rows.entries()) {
    const occupied = carried
      .filter((span) => span.endRow > rowIndex)
      .sort((a, b) => a.from - b.from)
    carried = [...occupied]
    let column = 0
    let index = 0
    for (const cell of row.content ?? []) {
      while (occupied[index]?.from === column) column = occupied[index++].to
      const { colspan = 1, rowspan = 1, colwidth } = cell.attrs ?? {}
      const to = column + colspan
      if (
        !Number.isSafeInteger(to) ||
        rowIndex + rowspan > rows.length ||
        (occupied[index] && to > occupied[index].from) ||
        (colwidth && colwidth.length !== colspan)
      )
        return "表格单元格的跨度或列宽无效"
      if (rowspan > 1)
        carried.push({ from: column, to, endRow: rowIndex + rowspan })
      column = to
    }
    while (occupied[index]?.from === column) column = occupied[index++].to
    if (index !== occupied.length || (width !== undefined && width !== column))
      return "表格各行必须构成完整网格"
    width = column
  }
}

export function contentError(
  value: unknown,
  allowBlanks = true
): string | undefined {
  if (!validate(value)) return "内容版本、字段或节点结构不符合试题格式规范"
  const blanks = new Set<string>()
  const figures = new Set<string>()
  function check(node: JSONContent, parent?: string): string | undefined {
    const attrs = node.attrs
    if (node.type === "blank") {
      if (!allowBlanks) return "当前内容用途不允许作答空位"
      if (blanks.has(attrs!.id)) return "题内空位 ID 重复"
      blanks.add(attrs!.id)
    }
    if (node.type === "figure" && attrs?.instanceId) {
      if (figures.has(attrs.instanceId)) return "插图实例 ID 重复"
      figures.add(attrs.instanceId)
    }
    if (node.type === "table") {
      const error = tableError(node)
      if (error) return error
    }
    if (
      node.type === "columns" &&
      attrs?.ratios.length !== node.content?.length
    )
      return "分栏比例的数量必须与栏数一致"
    if (
      node.type === "text" &&
      parent !== "codeBlock" &&
      /[\r\n]/.test(node.text!)
    )
      return "段落中的换行应使用换行节点"
    const marks = node.marks ?? []
    const types = new Set(marks.map((mark) => mark.type))
    if (
      marks.length !== types.size ||
      (types.has("code") && types.size > 1) ||
      (types.has("subscript") && types.has("superscript"))
    )
      return "文字标记重复或互斥"
    for (const mark of marks) {
      if (mark.type === "link") {
        try {
          if (new URL(mark.attrs!.href).protocol !== "https:")
            return "链接须使用 HTTPS"
        } catch {
          return "链接地址无效"
        }
      }
    }
    if (node.type === "inlineMath" || node.type === "blockMath")
      return formulaError(attrs!.latex, node.type === "blockMath")
    for (const child of node.content ?? []) {
      const error = check(child, node.type)
      if (error) return error
    }
  }
  return check(value.doc)
}

export function safeAssetURL(url?: string) {
  if (!url) return undefined
  if (/^data:image\/png;base64,iVBORw0KGgo[A-Za-z0-9+/]*={0,2}$/.test(url))
    return url
  try {
    const parsed = new URL(url, "https://learnify.invalid/")
    if (["https:", "http:", "blob:"].includes(parsed.protocol)) return url
  } catch {
    /* An unresolved asset uses its text label. */
  }
}

export function fromText(text: string): QuestionContent {
  return {
    schemaVersion: 1,
    doc: {
      type: "doc",
      content: text
        .replace(/\r\n?/g, "\n")
        .split("\n")
        .map((line) =>
          line
            ? { type: "paragraph", content: [{ type: "text", text: line }] }
            : { type: "paragraph" }
        ),
    },
  }
}
export function contentText(content: QuestionContent): string {
  function visit(node: JSONContent): string {
    if (node.type === "text") return node.text ?? ""
    if (node.type === "hardBreak") return "\n"
    if (node.type === "blank") return "____"
    if (node.attrs?.latex || node.attrs?.alt || node.attrs?.label)
      return node.attrs.latex || node.attrs.alt || node.attrs.label
    const separator = ["paragraph", "heading", "codeBlock"].includes(
      node.type ?? ""
    )
      ? ""
      : node.type === "tableRow"
        ? "\t"
        : "\n"
    return (node.content ?? []).map(visit).join(separator)
  }
  return visit(content.doc)
}
