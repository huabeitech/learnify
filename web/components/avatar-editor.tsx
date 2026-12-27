"use client"

import { useEffect, useRef, useState } from "react"
import { UserRound } from "lucide-react"
import ReactCrop, {
  convertToPixelCrop,
  type PercentCrop,
} from "react-image-crop"
import "react-image-crop/dist/ReactCrop.css"

import { nestedDialogBackdrop } from "@/components/project-dialog"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

const avatarSize = 256
const imageTypes = "image/jpeg,image/png,image/webp"
const cropLabels = {
  cropArea: "裁剪区域，使用方向键移动",
  nwDragHandle: "左上角",
  nDragHandle: "上边",
  neDragHandle: "右上角",
  eDragHandle: "右边",
  seDragHandle: "右下角",
  sDragHandle: "下边",
  swDragHandle: "左下角",
  wDragHandle: "左边",
}

function initialCrop({ width, height }: ImageBitmap): PercentCrop {
  const side = Math.min(width, height)
  const w = (side / width) * 100
  const h = (side / height) * 100
  return { unit: "%", x: (100 - w) / 2, y: (100 - h) / 2, width: w, height: h }
}

function drawCrop(
  canvas: HTMLCanvasElement,
  bitmap: ImageBitmap,
  crop: PercentCrop
) {
  const ctx = canvas.getContext("2d")
  if (!ctx) return false
  const { x, y, width } = convertToPixelCrop(crop, bitmap.width, bitmap.height)
  ctx.clearRect(0, 0, avatarSize, avatarSize)
  ctx.drawImage(bitmap, x, y, width, width, 0, 0, avatarSize, avatarSize)
  return true
}

export function AvatarEditor({
  src,
  disabled,
  deferred,
  onConfirm,
}: {
  src?: string
  disabled?: boolean
  deferred?: boolean
  onConfirm: (image: Blob) => void | Promise<void>
}) {
  const [bitmap, setBitmap] = useState<ImageBitmap>()
  const [crop, setCrop] = useState<PercentCrop>()
  const [error, setError] = useState("")
  const [reading, setReading] = useState(false)
  const [saving, setSaving] = useState(false)
  const trigger = useRef<HTMLButtonElement>(null)
  const picker = useRef<HTMLInputElement>(null)
  const selection = useRef<symbol | null>(null)

  useEffect(() => {
    return () => {
      selection.current = null
      bitmap?.close()
    }
  }, [bitmap])

  async function select(file: File) {
    setError("")
    if (
      !imageTypes.split(",").includes(file.type) ||
      file.size > 8 * 1024 * 1024
    ) {
      setError("请选择 8 MB 以内的 JPG、PNG 或 WebP 图片")
      return
    }
    const current = Symbol()
    selection.current = current
    setReading(true)
    try {
      const image = await createImageBitmap(file)
      if (selection.current !== current) {
        image.close()
        return
      }
      setCrop(initialCrop(image))
      setBitmap(image)
    } catch {
      if (current === selection.current)
        setError("无法读取这张图片，请重新选择")
    } finally {
      if (current === selection.current) setReading(false)
    }
  }

  function close() {
    selection.current = null
    setReading(false)
    setError("")
    setBitmap(undefined)
  }

  async function confirm() {
    if (!bitmap || !crop?.width || disabled || saving || reading) return
    setSaving(true)
    setError("")
    try {
      const canvas = document.createElement("canvas")
      canvas.width = canvas.height = avatarSize
      if (!drawCrop(canvas, bitmap, crop))
        throw new Error("无法生成头像，请重试")
      const image = await new Promise<Blob>((resolve, reject) => {
        canvas.toBlob((blob) => {
          if (blob) resolve(blob)
          else reject(new Error("无法生成头像，请重试"))
        }, "image/png")
      })
      await onConfirm(image)
      close()
    } catch (error) {
      setError(error instanceof Error ? error.message : "头像保存失败，请重试")
    } finally {
      setSaving(false)
    }
  }

  const message = error && (
    <p className="text-sm text-destructive" role="alert">
      {error}
    </p>
  )

  return (
    <>
      <div className="flex flex-wrap items-center gap-4">
        <Avatar className="size-16">
          <AvatarImage src={src} alt="当前头像" />
          <AvatarFallback>
            <UserRound className="size-7" aria-hidden="true" />
          </AvatarFallback>
        </Avatar>
        <Button
          ref={trigger}
          className="relative min-h-0! after:absolute after:inset-x-0 after:-inset-y-1.5"
          type="button"
          variant="outline"
          disabled={disabled || reading}
          onClick={() => picker.current?.click()}
        >
          {reading && !bitmap ? "正在读取…" : "更换头像"}
        </Button>
        <input
          ref={picker}
          type="file"
          aria-label="选择头像图片"
          accept={imageTypes}
          hidden
          onChange={(event) => {
            const file = event.currentTarget.files?.[0]
            event.currentTarget.value = ""
            if (file) void select(file)
          }}
        />
      </div>
      {!bitmap && message}
      <Dialog
        open={!!bitmap}
        onOpenChange={(open, details) => {
          if (saving) details.cancel()
          else if (!open) close()
        }}
      >
        <DialogContent
          finalFocus={trigger}
          className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg"
          showCloseButton={!saving}
          backdropProps={deferred ? nestedDialogBackdrop : undefined}
        >
          <DialogHeader>
            <DialogTitle>裁剪头像</DialogTitle>
            <DialogDescription>拖动选框定位，拖动四角缩放。</DialogDescription>
          </DialogHeader>
          {bitmap && (
            <div className="flex min-w-0 items-center justify-center overflow-hidden rounded-md bg-muted py-3">
              <ReactCrop
                aspect={1}
                crop={crop}
                ariaLabels={cropLabels}
                onChange={(_, percent) => setCrop(percent)}
                keepSelection
                ruleOfThirds
                minWidth={24}
                disabled={saving || reading}
              >
                <SourceImage bitmap={bitmap} />
              </ReactCrop>
            </div>
          )}
          <div className="flex items-center gap-3">
            <canvas
              ref={(canvas) => {
                if (canvas && bitmap && crop) drawCrop(canvas, bitmap, crop)
              }}
              width={avatarSize}
              height={avatarSize}
              className="size-12 rounded-md bg-muted ring-1 ring-border"
              aria-label="头像预览"
            />
            <span className="text-muted-foreground">头像预览</span>
            <Button
              type="button"
              variant="outline"
              className="ml-auto"
              disabled={saving || reading}
              onClick={() => picker.current?.click()}
            >
              {reading ? "正在读取…" : "重新选择"}
            </Button>
          </div>
          {bitmap && message}
          <DialogFooter className="flex-row justify-end">
            <Button
              type="button"
              variant="outline"
              disabled={saving}
              onClick={close}
            >
              取消
            </Button>
            <Button
              type="button"
              className="relative after:absolute after:inset-x-0 after:-inset-y-1.5"
              disabled={!crop?.width || saving || reading || disabled}
              onClick={confirm}
            >
              {saving ? "正在保存…" : deferred ? "应用裁剪" : "保存头像"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}

function SourceImage({ bitmap }: { bitmap: ImageBitmap }) {
  const source = useRef<HTMLCanvasElement>(null)
  const scale = 1024 / Math.max(bitmap.width, bitmap.height)
  useEffect(() => {
    const canvas = source.current
    if (!canvas) return
    canvas
      .getContext("2d")
      ?.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
  }, [bitmap])
  return (
    <canvas
      ref={source}
      width={Math.max(1, Math.round(bitmap.width * scale))}
      height={Math.max(1, Math.round(bitmap.height * scale))}
      className="block h-auto max-h-[min(44dvh,360px)] w-auto max-w-full"
      aria-label="原图"
    />
  )
}
