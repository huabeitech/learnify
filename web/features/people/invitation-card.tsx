"use client"

import { useEffect, useState } from "react"
import { Eye } from "lucide-react"

async function loadImage(src: string) {
  const img = new Image()
  img.src = src
  await img.decode()
  return img
}

// 预览和下载使用同一张原图。未生成邀请前只绘制灰色示意码。
async function invitationCard(
  organization: string,
  department: string,
  until: string,
  link?: string
) {
  const [coast, brand, mark, qr] = await Promise.all([
    loadImage("/portal/coast.webp"),
    loadImage("/brand/wordmark.svg"),
    loadImage("/brand/logo.svg"),
    import("qrcode"),
  ])
  const canvas = document.createElement("canvas")
  canvas.width = 1200
  canvas.height = 1680
  const ctx = canvas.getContext("2d")
  if (!ctx) throw new Error("无法绘制二维码")
  ctx.scale(4, 4)
  ctx.fillStyle = "#fff"
  ctx.fillRect(0, 0, 300, 420)
  const width = (155 * coast.width) / coast.height
  ctx.drawImage(coast, 300 - width, 0, width, 155)
  const fade = ctx.createLinearGradient(0, 85, 0, 155)
  fade.addColorStop(0, "#ffffff00")
  fade.addColorStop(1, "white")
  ctx.fillStyle = fade
  ctx.fillRect(0, 85, 300, 71)
  ctx.drawImage(brand, 18, 17, 91, 22.75)
  function text(
    value: string,
    y: number,
    size: number,
    color: string,
    weight = 500
  ) {
    if (!ctx) return
    ctx.textAlign = "center"
    ctx.font = weight + " " + size + 'px -apple-system,"PingFang SC",sans-serif'
    ctx.fillStyle = color
    ctx.fillText(value, 150, y, 280)
  }
  text(organization, 154, 20, "#143337", 650)
  text(department || "邀请你加入组织", 179, 14, "#597077")
  const matrix = qr.create(link || "https://example.invalid/join/preview", {
    errorCorrectionLevel: "H",
  }).modules
  const n = matrix.size,
    unit = Math.floor(580 / n) / 4
  ctx.fillStyle = link ? "#102b31" : "#bbc9cd"
  for (let y = 0; y < n; y++)
    for (let x = 0; x < n; x++)
      if (matrix.get(y, x))
        ctx.fillRect(
          150 + (x - n / 2) * unit,
          268 + (y - n / 2) * unit,
          unit,
          unit
        )
  ctx.fillStyle = "white"
  ctx.fillRect(136, 254, 28, 28)
  ctx.drawImage(mark, 139, 257, 22, 22)
  text(link ? "扫码加入组织" : "生成后可扫码加入", 365, 15, "#006f56", 600)
  text(until, 393, 13, "#62717a")
  return canvas.toDataURL()
}

export function InvitationCard({
  organization,
  department,
  until,
  link,
  onReady,
}: {
  organization: string
  department: string
  until: string
  link?: string
  onReady?: (src: string) => void
}) {
  const [src, set] = useState<string>()
  useEffect(() => {
    let active = true
    invitationCard(organization, department, until, link)
      .then((value) => {
        if (active) {
          set(value)
          onReady?.(value)
        }
      })
      .catch(() => {
        if (active) set("")
      })
    return () => {
      active = false
    }
  }, [organization, department, until, link, onReady])
  return (
    <div
      className={
        "rounded-lg flex flex-col items-center justify-center gap-3 bg-muted p-4 " +
        (!link ? "max-md:hidden" : "max-md:order-first")
      }
    >
      {src ? (
        // eslint-disable-next-line @next/next/no-img-element -- 本地生成的 PNG 同时用于下载
        <img
          className="rounded-lg w-[232px] shadow-md max-md:w-[190px]"
          src={src}
          alt={link ? "扫码加入组织" : "邀请卡预览"}
        />
      ) : (
        <p role="status">
          {src === undefined ? "正在生成邀请卡…" : "邀请卡生成失败，请重新打开"}
        </p>
      )}
      {!link && (
        <span className="flex items-center gap-1 text-xs text-muted-foreground">
          <Eye className="size-4" />
          邀请卡预览
        </span>
      )}
    </div>
  )
}
