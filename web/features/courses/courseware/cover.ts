import type { Content } from "./data"

// Course covers can be public. Keep source excerpts and reference images private.
export async function makeCover({ title, theme }: Content) {
  const canvas = document.createElement("canvas")
  canvas.width = 1280
  canvas.height = 720
  const ctx = canvas.getContext("2d")
  if (!ctx) return
  const accent: Record<string, string> = {
    tech: "#265ade",
    business: "#52618b",
    green: "#087862",
    safety: "#bc491a",
  }
  const bg = ctx.createLinearGradient(0, 0, 1280, 550)
  bg.addColorStop(0, "#101c34")
  bg.addColorStop(1, accent[theme] ?? accent.tech)
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, 1280, 720)
  ctx.strokeStyle = "rgba(255,255,255,.23)"
  ctx.lineWidth = 2
  for (let i = 0; i < 22; i++) {
    ctx.beginPath()
    ctx.ellipse(1180, 350, 190 + i * 11, 450, i * 0.052, 0, Math.PI * 2)
    ctx.stroke()
  }
  ctx.fillStyle = "#fff"
  ctx.fillRect(90, 120, 76, 9)
  const chars = Array.from(title)
  const size = chars.length > 48 ? 40 : chars.length > 24 ? 59 : 80
  ctx.font = "bold " + size + "px sans-serif"
  const lines: string[] = []
  let text = ""
  for (const char of chars) {
    if (ctx.measureText(text + char).width > 930) {
      lines.push(text)
      text = ""
    }
    text += char
  }
  lines.push(text)
  lines.forEach((line, i) =>
    ctx.fillText(line, 90, 380 + (i - (lines.length - 1) / 2) * size * 1.32)
  )
  const blob = await new Promise<Blob | null>((resolve) =>
    canvas.toBlob(resolve, "image/jpeg", 0.9)
  )
  if (blob) return new File([blob], "cover.jpg", { type: "image/jpeg" })
}
