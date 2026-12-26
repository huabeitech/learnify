import type { Design, Issue } from "./types"

export const themes = {
  blue: ["经典蓝", "#193963", "#ba934e", "#fafcff"],
  gold: ["典雅金", "#775125", "#c39e57", "#fffaf0"],
  red: ["庄重红", "#892033", "#c2995b", "#fffbf7"],
  ink: ["极简白", "#202833", "#859699", "#ffffff"],
  navy: ["商务深蓝", "#102c51", "#c4a061", "#f7fafc"],
  jade: ["清新绿", "#166355", "#77ac91", "#f5fcf7"],
  classic: ["中式典雅", "#883a28", "#a36c3a", "#fff8eb"],
  tech: ["现代科技", "#164482", "#448deb", "#f5faff"],
  plain: ["空白证书", "#263343", "#92a0af", "#ffffff"],
}
export type Theme = keyof typeof themes
export type Item = {
  kind: "text" | "image" | "qr"
  value: string
  x: number
  y: number
  w: number
  h: number
  opacity: number
  font?: string
  size?: number
  color?: string
  bold?: boolean
  italic?: boolean
  underline?: boolean
  align?: "left" | "right" | "center"
  spacing?: number
  leading?: number
  locked?: boolean
  hidden?: boolean
  dateFormat?: string
}
export type Sheet = {
  frame: Theme
  paper: string
  background?: string
  portrait: boolean
  elements: Item[]
}
export function dimensions(p: Sheet) {
  return p.portrait ? [1190, 1684] : [1684, 1190]
}
export function textItem(
  value: string,
  x = 342,
  y = 535,
  w = 1000,
  h = 120,
  size = 44,
  color = "#213956",
  bold = false
): Item {
  return {
    kind: "text",
    value,
    x,
    y,
    w,
    h,
    size,
    color,
    bold,
    align: "center",
    font: "serif",
    leading: 1.4,
    opacity: 1,
  }
}
export function template(frame: Theme, legacy?: Design): Sheet {
  const [, ink, accent, paper] = themes[frame]
  const sheet: Sheet = { frame, paper, portrait: false, elements: [] }
  if (frame === "plain") return sheet
  const modern = ["ink", "tech", "navy"].includes(frame)
  const offset = frame === "navy" ? 55 : 0
  const title = textItem(
    legacy?.title || "【证书名称】",
    152 + offset,
    191,
    1380,
    142,
    86,
    ink,
    true
  )
  const sub = textItem(
    "CERTIFICATE  OF  ACHIEVEMENT",
    242 + offset,
    334,
    1200,
    52,
    24,
    accent
  )
  sub.spacing = 7
  const holder = textItem(
    "【学员姓名】",
    222 + offset,
    439,
    1240,
    100,
    62,
    ink,
    true
  )
  const body = textItem(
    legacy?.body || "已完成规定的培训内容，经考核合格，特发此证。",
    215 + offset,
    557,
    1254,
    242,
    40,
    ink
  )
  if (modern) {
    for (const el of [title, sub, holder, body]) {
      el.font = "sans"
      el.align = "left"
      el.x = 186 + offset
      el.w = 1260
    }
  }
  if (frame === "classic") {
    title.font = "kai"
    title.spacing = 12
    holder.font = "kai"
  }
  if (frame === "jade") {
    sub.y = 173
    title.y = 234
  }
  const qr: Item = {
    kind: "qr",
    value: "",
    x: 155 + offset,
    y: 870,
    w: 160,
    h: 160,
    opacity: 1,
  }
  sheet.elements = [
    title,
    sub,
    holder,
    body,
    qr,
    textItem("编号  【证书编号】", 320 + offset, 887, 620, 58, 26, ink),
    textItem("有效期至  【有效期至】", 320 + offset, 945, 620, 58, 26, ink),
    textItem("【颁发单位】", 982, 871, 558, 86, 37, ink, true),
    textItem("【颁发日期】", 982, 966, 558, 56, 30, ink),
  ]
  if (legacy?.logo)
    sheet.elements.push({
      kind: "image",
      value: legacy.logo,
      x: 712,
      y: 91,
      w: 260,
      h: 106,
      opacity: 1,
    })
  if (legacy?.seal)
    sheet.elements.push({
      kind: "image",
      value: legacy.seal,
      x: 1300,
      y: 842,
      w: 204,
      h: 204,
      opacity: 0.76,
    })
  return sheet
}
export function rotate(p: Sheet): Sheet {
  const [w, h] = dimensions(p)
  return {
    ...p,
    portrait: !p.portrait,
    elements: p.elements.map((e) => {
      const width =
        e.kind === "qr" ? Math.min(e.w, w, h) : Math.max(8, (e.w * h) / w)
      const height = e.kind === "qr" ? width : Math.max(8, (e.h * w) / h)
      return {
        ...e,
        x: Math.min(h - width, (e.x * h) / w),
        y: Math.min(w - height, (e.y * w) / h),
        w: width,
        h: height,
      }
    }),
  }
}
function formatDate(s: string, format?: string) {
  if (!/^\d{4}-\d\d-\d\d$/.test(s)) return s
  const [y, m, d] = s.split("-")
  if (format === "dot") return s.replaceAll("-", ".")
  if (format === "cn") return y + "年" + Number(m) + "月" + Number(d) + "日"
  if (format === "han") {
    const digits = "〇一二三四五六七八九"
    const han = (n: number): string =>
      n < 10
        ? digits[n]
        : (n >= 20 ? digits[Math.floor(n / 10)] : "") +
          "十" +
          (n % 10 ? digits[n % 10] : "")
    return (
      Array.from(y, (n) => digits[Number(n)]).join("") +
      "年" +
      han(+m) +
      "月" +
      han(+d) +
      "日"
    )
  }
  return s
}
export function content(e: Item, row: Issue) {
  const p = row.proof
  const fields: Record<string, string> = {
    证书名称: row.name || "培训合格证书",
    证书编号: row.number,
    颁发单位: p.issuer,
    学员姓名: row.holder,
    所属部门: row.department,
    组织名称: p.organization,
    课程名称: p.course,
    考试名称: p.exam,
    考试成绩: String(p.score ?? ""),
    达标日期: formatDate(row.achieved, e.dateFormat),
    颁发日期: formatDate(row.date, e.dateFormat),
    有效期至: formatDate(row.until, e.dateFormat),
  }
  return e.value.replace(
    /【([^】]+)】/g,
    (match, k: string) => fields[k] ?? match
  )
}
