"use client"
import { useEffect, useRef, useState } from "react"
import { Button } from "@/components/ui/button"
import type { Issue } from "./types"

import { paint, imageFile } from "./paint"
import { dimensions } from "./layout"
const palettes: Record<string, string[]> = {
  blue: ["#183d68", "#bc9750", "#f8fbfe"],
  gold: ["#634521", "#bb8e40", "#fffaf0"],
  red: ["#862327", "#bc9141", "#fff9f4"],
  ink: ["#233446", "#6d8889", "#fff"],
}
async function render(row: Issue, scale: number, index = 0) {
  const sheet = row.proof.pages?.[index]
  if (sheet) return paint(row, sheet, scale)
  const p = row.proof
  const canvas = document.createElement("canvas")
  canvas.width = 1684 * scale
  canvas.height = 1190 * scale
  const ctx = canvas.getContext("2d")!
  ctx.scale(scale, scale)
  const [ink, gold, paper] = palettes[p.style] ?? palettes.blue
  ctx.fillStyle = paper
  ctx.fillRect(0, 0, 1684, 1190)
  function line(color: string, x: number, y: number, w: number, h: number) {
    ctx.fillStyle = color
    ctx.fillRect(x, y, w, h)
  }
  for (const [offset, width, color] of [
    [40, 10, ink],
    [57, 2, gold],
    [78, 2, gold],
  ] as const) {
    ctx.strokeStyle = color
    ctx.lineWidth = width
    ctx.strokeRect(offset, offset, 1684 - offset * 2, 1190 - offset * 2)
  }
  for (const x of [0, 1684])
    for (const y of [0, 1190]) {
      ctx.save()
      ctx.translate(x, y)
      ctx.scale(x ? -1 : 1, y ? -1 : 1)
      line(ink, 66, 66, 174, 6)
      line(ink, 66, 66, 6, 174)
      if (p.style !== "ink") {
        ctx.translate(102, 102)
        for (let i = 0; i < 16; i++) {
          ctx.rotate(Math.PI / 8)
          ctx.beginPath()
          ctx.ellipse(0, 18, 9, 28, 0, 0, 2 * Math.PI)
          ctx.stroke()
        }
      }
      ctx.restore()
    }
  function label(
    value: string,
    x: number,
    y: number,
    size: number,
    max: number,
    color = ink,
    bold = false
  ) {
    ctx.font =
      (bold ? "bold " : "") +
      size +
      'px "Songti SC","Noto Serif CJK SC","SimSun",serif'
    ctx.textAlign = "center"
    ctx.fillStyle = color
    ctx.fillText(value, x, y, max)
  }
  if (p.logo) {
    const img = await imageFile(p.logo)
    const k = Math.min(340 / img.width, 112 / img.height)
    ctx.drawImage(
      img,
      842 - (img.width * k) / 2,
      106,
      img.width * k,
      img.height * k
    )
  } else {
    label("✦", 842, 192, 72, 130, gold)
    line(gold, 635, 166, 135, 2)
    line(gold, 914, 166, 135, 2)
  }
  label(p.title, 842, 333, 90, 1430, ink, true)
  label("C E R T I F I C A T E", 842, 390, 26, 620, gold)
  label(row.holder, 842, 511, 62, 1160, ink, true)
  line(gold, 562, 540, 560, 2)
  const fields: Record<string, string> = {
    学员姓名: row.holder,
    所属部门: row.department,
    组织名称: p.organization,
    课程名称: p.course,
    考试名称: p.exam,
    考试成绩: String(p.score ?? ""),
    达标日期: row.achieved,
    颁发日期: row.date,
    有效期至: row.until,
  }
  const body = p.body
    .replace(/【([^】]+)】/g, (match, key: string) => fields[key] ?? match)
    .replace(/\s+/g, " ")
  let lines: string[] = []
  let size = 39
  for (; size >= 22; size--) {
    ctx.font = size + 'px "Songti SC","Noto Serif CJK SC","SimSun",serif'
    lines = [""]
    for (const char of body) {
      if (ctx.measureText(lines[lines.length - 1] + char).width > 1310)
        lines.push("")
      lines[lines.length - 1] += char
    }
    if (lines.length * size * 1.45 < 290) break
  }
  lines.forEach((v, i) =>
    label(
      v,
      842,
      620 + i * Math.min(size * 1.45, 268 / lines.length),
      size,
      1320
    )
  )
  if (row.token) {
    const qr = await import("qrcode")
    const img = await imageFile(
      await qr.toDataURL(location.origin + "/verify/" + row.token, {
        margin: 2,
        width: 420,
      })
    )
    ctx.drawImage(img, 132, 896, 164, 164)
  } else {
    ctx.strokeRect(144, 910, 136, 136)
    label("样例", 212, 990, 26, 125)
  }
  label("编号  " + row.number, 643, 967, 26, 650)
  label("有效期至  " + row.until, 643, 1023, 26, 650)
  label(p.issuer, 1275, 961, 36, 565, ink, true)
  label(row.date, 1275, 1025, 30, 450)
  if (p.seal) {
    const img = await imageFile(p.seal)
    ctx.globalAlpha = 0.76
    ctx.drawImage(img, 1338, 872, 204, 204)
    ctx.globalAlpha = 1
  }
  return canvas
}
export function Art({ row, small = false }: { row: Issue; small?: boolean }) {
  const pages = row.proof.pages
  if (!small && pages && pages.length > 1)
    return (
      <div className="grid gap-5">
        {pages.map((_, i) => (
          <div key={i}>
            <PageArt row={row} index={i} />
            <div className="mt-2 text-center text-xs text-muted-foreground">
              第 {i + 1} / {pages.length} 页
            </div>
          </div>
        ))}
      </div>
    )
  return <PageArt row={row} small={small} />
}
export function PageArt({
  row,
  small = false,
  index = 0,
  report,
}: {
  row: Issue
  small?: boolean
  index?: number
  report?: (overflow: boolean) => void
}) {
  const page = row.proof.pages?.[index]
  const ref = useRef<HTMLCanvasElement>(null)
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    let active = true
    render(row, small ? 0.32 : 1, index)
      .then((img) => {
        const target = ref.current
        if (active && target) {
          target.width = img.width
          target.height = img.height
          target.getContext("2d")!.drawImage(img, 0, 0)
          report?.(!!img.dataset.overflow)
          setFailed(false)
        }
      })
      .catch(() => {
        if (active) setFailed(true)
      })
    return () => {
      active = false
    }
  }, [row, small, index, report])
  return (
    <>
      <canvas
        ref={ref}
        role="img"
        aria-label={row.name + "证书预览"}
        style={{ aspectRatio: page ? dimensions(page).join("/") : "1684/1190" }}
        className="block w-full rounded-sm shadow-sm"
      />
      {failed && <p role="alert">预览失败，请重新打开</p>}
    </>
  )
}
export async function pdf(row: Issue) {
  const { PDFDocument } = await import("pdf-lib")

  const doc = await PDFDocument.create()
  for (let i = 0; i < (row.proof.pages?.length || 1); i++) {
    const canvas = await render(row, 2, i)
    const page = doc.addPage(
      canvas.width > canvas.height ? [841.89, 595.28] : [595.28, 841.89]
    )
    const art = await doc.embedJpg(canvas.toDataURL("image/jpeg", 0.97))
    page.drawImage(art, {
      x: 0,
      y: 0,
      width: page.getWidth(),
      height: page.getHeight(),
    })
    canvas.width = 0
  }
  return doc.save()
}
export function save(bytes: Uint8Array, name: string) {
  const link = document.createElement("a")
  link.href = URL.createObjectURL(new Blob([new Uint8Array(bytes)]))
  link.download = name
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 30000)
}
export function Download({ row }: { row: Issue }) {
  const [state, set] = useState("")
  if (["已撤销", "待核查"].includes(row.status)) return null
  return (
    <Button
      type="button"
      variant="outline"
      disabled={state === "生成中…"}
      onClick={async () => {
        set("生成中…")
        try {
          save(await pdf(row), row.number + ".pdf")
          set("")
        } catch {
          set("生成失败，重试")
        }
      }}
    >
      {state || (row.token ? "下载 PDF" : "下载样例 PDF")}
    </Button>
  )
}
