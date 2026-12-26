// Fontsource packages are bundled locally. Licenses are in ./licenses.
import "@fontsource/noto-serif-sc/400.css"
import "@fontsource/noto-sans-sc/400.css"
import "@fontsource/ma-shan-zheng/400.css"
import { dimensions, content, themes, type Sheet, type Item } from "./layout"
import type { Issue } from "./types"
type Brush = CanvasRenderingContext2D

function border(c: Brush, p: Sheet) {
  const [, ink, a] = themes[p.frame]
  const [w, h] = dimensions(p)
  c.fillStyle = p.paper
  c.fillRect(0, 0, w, h)
  if (p.frame === "plain" || p.background) return
  c.save()
  c.scale(w / 1684, h / 1190)
  const frame = (inset: number, width: number, color: string) => {
    c.strokeStyle = color
    c.lineWidth = width
    c.strokeRect(inset, inset, 1684 - inset * 2, 1190 - inset * 2)
  }
  function polygon(color: string, ...coords: number[]) {
    c.fillStyle = color
    c.beginPath()
    for (let i = 0; i < coords.length; i += 2)
      c.lineTo(coords[i], coords[i + 1])
    c.closePath()
    c.fill()
  }
  if (p.frame === "navy") {
    polygon(ink, 0, 0, 610, 0, 48, 550, 0, 1190)
    polygon(ink, 1684, 1190, 980, 1190, 1684, 1030)
    polygon(a, 0, 460, 640, 0, 575, 0)
    polygon(a, 1060, 1190, 1684, 1048, 1684, 1024)
    frame(54, 3, a)
  } else if (p.frame === "tech") {
    for (let i = 0; i < 20; i++) {
      c.globalAlpha = 0.1 + i * 0.035
      polygon(
        i % 2 ? a : ink,
        1684 - 670 + i * 32,
        0,
        1684,
        600 - i * 28,
        1684,
        520 - i * 26
      )
    }
    c.globalAlpha = 1
    polygon(ink, 0, 0, 40, 0, 40, 1190, 0, 1190)
    polygon(a, 0, 1000, 530, 1190, 0, 1190)
    frame(63, 2, a)
  } else if (p.frame === "ink") {
    polygon(ink, 182, 120, 358, 120, 358, 134, 182, 134)
    frame(63, 2, ink)
  } else if (p.frame === "jade") {
    for (let j = 0; j < 2; j++) {
      for (let i = 0; i < 30; i++) {
        c.beginPath()
        c.strokeStyle = a
        c.lineWidth = 2
        c.globalAlpha = 0.38
        c.moveTo(0, 300 - i * 7)
        c.bezierCurveTo(375, -110, 1110, 210 - i * 5, 1684, 20 + i * 2)
        c.stroke()
      }
      c.translate(1684, 1190)
      c.rotate(Math.PI)
    }
  } else {
    frame(39, 9, ink)
    frame(56, 2, a)
    frame(76, 3, a)
    for (const x of [0, 1684])
      for (const y of [0, 1190]) {
        c.save()
        c.translate(x, y)
        c.scale(x ? -1 : 1, y ? -1 : 1)
        if (p.frame === "classic") {
          c.strokeStyle = ink
          c.lineWidth = 4
          for (let i = 0; i < 5; i++) {
            c.strokeRect(65 + i * 42, 65, 32, 32)
            c.strokeRect(65, 65 + i * 42, 32, 32)
          }
        } else if (p.frame === "red") {
          polygon(ink, 0, 0, 340, 0, 0, 230)
          polygon(a, 0, 262, 375, 0, 335, 0)
        } else {
          c.strokeStyle = a
          c.lineWidth = 2
          for (let i = 0; i < 29; i++) {
            c.beginPath()
            c.moveTo(55, 310 - i * 7)
            c.quadraticCurveTo(70 + i * 3, 75, 102 + i * 7, 55)
            c.stroke()
          }
        }
        c.restore()
      }
    if (p.frame === "gold") {
      for (let i = 0; i < 18; i++) {
        c.lineWidth = 1
        c.strokeStyle = a
        c.beginPath()
        c.ellipse(842, 139, 14, 53, (i * Math.PI) / 18, 0, Math.PI * 2)
        c.stroke()
      }
    } else {
      polygon(a, 820, 144, 842, 122, 864, 144, 842, 166)
    }
    c.fillStyle = a
    c.fillRect(545, 143, 225, 2)
    c.fillRect(914, 143, 225, 2)
  }
  c.restore()
}
export async function imageFile(url: string) {
  const image = new Image()
  image.src = url
  await image.decode()
  return image
}
const fonts: Record<string, string> = {
  serif: '"Noto Serif SC","Songti SC","Noto Serif CJK SC",SimSun,serif',
  sans: '"Noto Sans SC","PingFang SC","Microsoft Yahei",sans-serif',
  kai: '"Ma Shan Zheng","Kaiti SC",KaiTi,STKaiti,cursive',
}
function lettering(c: Brush, e: Item, row: Issue) {
  const value = content(e, row)
  let size = e.size || 40
  const leading = e.leading || 1.4
  c.textAlign = e.align || "center"
  c.textBaseline = "middle"
  c.fillStyle = e.color || "#172737"
  c.letterSpacing = (e.spacing || 0) + "px"
  let lines: string[] = []
  for (;;) {
    c.font =
      (e.italic ? "italic " : "") +
      (e.bold ? "bold " : "") +
      size +
      "px " +
      (fonts[e.font || "serif"] || fonts.serif)
    lines = [""]
    for (const char of value) {
      const last = lines.length - 1
      if (char === "\n") lines.push("")
      else if (lines[last] && c.measureText(lines[last] + char).width > e.w)
        lines.push(char)
      else lines[last] += char
      if (lines.length * size * leading > e.h && size > 12) break
    }
    if (size <= 12 || lines.length * size * leading <= e.h) break
    size = Math.max(12, Math.floor(size * 0.94))
  }
  const x = e.align === "left" ? 0 : e.align === "right" ? e.w : e.w / 2
  const step = Math.min(size * leading, e.h / lines.length)
  lines.forEach((line, i) => {
    const y = e.h / 2 + (i - (lines.length - 1) / 2) * step
    c.fillText(line, x, y, e.w)
    if (e.underline) {
      const width = Math.min(e.w, c.measureText(line).width)
      c.fillRect(
        e.align === "left"
          ? 0
          : e.align === "right"
            ? e.w - width
            : (e.w - width) / 2,
        y + size * 0.53,
        width,
        Math.max(1, size / 22)
      )
    }
  })
  return step < size
}
export async function paint(row: Issue, p: Sheet, scale: number) {
  const [w, h] = dimensions(p)
  const canvas = document.createElement("canvas")
  canvas.width = w * scale
  canvas.height = h * scale
  const c = canvas.getContext("2d")!
  c.scale(scale, scale)
  await Promise.all(
    p.elements
      .filter((e) => e.kind === "text" && !e.hidden)
      .map((e) =>
        document.fonts.load(
          "16px " + (fonts[e.font || "serif"] || fonts.serif),
          content(e, row)
        )
      )
  )
  border(c, p)
  if (p.background) c.drawImage(await imageFile(p.background), 0, 0, w, h)
  for (const e of p.elements) {
    if (e.hidden) continue
    c.save()
    c.translate(e.x, e.y)
    c.globalAlpha = e.opacity
    if (e.kind === "text") {
      if (lettering(c, e, row)) canvas.dataset.overflow = "true"
    } else {
      let src = e.value
      if (e.kind === "qr") {
        const qr = await import("qrcode")
        src = await qr.toDataURL(
          row.token ? location.origin + "/verify/" + row.token : "SAMPLE",
          { margin: 3, width: 520 }
        )
      }
      const img = await imageFile(src)
      const k = Math.min(e.w / img.width, e.h / img.height)
      c.drawImage(
        img,
        (e.w - img.width * k) / 2,
        (e.h - img.height * k) / 2,
        img.width * k,
        img.height * k
      )
    }
    c.restore()
  }
  return canvas
}
export async function compress(source: File | string, background: boolean) {
  if (
    typeof source !== "string" &&
    (!["image/png", "image/jpeg", "image/webp"].includes(source.type) ||
      source.size > 10 * 1024 * 1024)
  )
    throw Error("请选择 10 MB 以内的 PNG、JPG 或 WebP")
  const url = typeof source === "string" ? source : URL.createObjectURL(source)
  try {
    const img = await imageFile(url)
    const canvas = document.createElement("canvas")
    const k = Math.min(
      1,
      (background ? 2200 : 820) / Math.max(img.width, img.height)
    )
    canvas.width = Math.max(1, img.width * k)
    canvas.height = Math.max(1, img.height * k)
    const ctx = canvas.getContext("2d")!
    if (background) {
      ctx.fillStyle = "#fff"
      ctx.fillRect(0, 0, canvas.width, canvas.height)
    }
    ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
    const value = background
      ? canvas.toDataURL("image/jpeg", 0.9)
      : canvas.toDataURL()
    if (value.length > 2 * 1024 * 1024) throw Error("图片过大，请压缩后重试")
    return value
  } finally {
    if (typeof source !== "string") URL.revokeObjectURL(url)
  }
}
