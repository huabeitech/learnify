"use client"

import { Watermark } from "./watermark"
import { useCallback, useRef, useState } from "react"
import { Maximize, Minus, Plus, RotateCw, X } from "lucide-react"
import {
  TransformWrapper,
  TransformComponent,
  type ReactZoomPanPinchRef,
} from "react-zoom-pan-pinch"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogTitle,
} from "@/components/ui/dialog"

const minScale = 0.1
const maxScale = 8

export function ImageViewer({
  image,
  onClose,
}: {
  image: HTMLImageElement
  onClose: () => void
}) {
  const controls = useRef<ReactZoomPanPinchRef>(null)
  const [zoom, setZoom] = useState(100)
  const [rotation, setRotation] = useState(0)
  const [failed, setFailed] = useState(false)
  const [ratio, setRatio] = useState(
    image.naturalWidth / image.naturalHeight || 1
  )
  const sideways = rotation % 180 !== 0
  const aspect = sideways ? 1 / ratio : ratio

  function zoomIn() {
    void controls.current?.zoomIn(0.25, 120)
  }
  function zoomOut() {
    void controls.current?.zoomOut(0.25, 120)
  }
  function fit() {
    void controls.current?.centerView(1, 120)
  }
  function rotate() {
    setRotation((angle) => (angle + 90) % 360)
    setZoom(100)
  }

  return (
    <Dialog
      defaultOpen
      onOpenChangeComplete={(open) => {
        if (!open) onClose()
      }}
    >
      <DialogContent
        showCloseButton={false}
        finalFocus={() => image}
        aria-describedby={undefined}
        backdropProps={{ className: "bg-black/70" }}
        className="h-[92dvh] w-[94vw] max-w-none grid-rows-[minmax(0,1fr)_auto] gap-2 p-2 sm:max-w-none"
        onClick={(event) => event.stopPropagation()}
        onKeyDown={(event) => {
          if (failed || event.ctrlKey || event.metaKey || event.altKey) return
          const actions: Record<string, () => void> = {
            "+": zoomIn,
            "=": zoomIn,
            "-": zoomOut,
            "0": fit,
            r: rotate,
            ArrowLeft: () => controls.current?.panBy(60, 0, 0),
            ArrowRight: () => controls.current?.panBy(-60, 0, 0),
            ArrowUp: () => controls.current?.panBy(0, 60, 0),
            ArrowDown: () => controls.current?.panBy(0, -60, 0),
          }
          const action = actions[event.key === "R" ? "r" : event.key]
          if (!action) return
          event.preventDefault()
          event.stopPropagation()
          action()
        }}
      >
        <Watermark />
        <DialogTitle className="sr-only">图片查看器</DialogTitle>
        <div className="[container-type:size] min-h-0 min-w-0 overflow-hidden rounded-md bg-muted">
          {failed ? (
            <p role="status" className="grid h-full place-items-center">
              图片加载失败
            </p>
          ) : (
            <TransformWrapper
              key={rotation}
              ref={controls}
              minScale={minScale}
              maxScale={maxScale}
              centerOnInit
              centerZoomedOut
              disablePadding
              wheel={{ step: 0.0025 }}
              doubleClick={{ mode: "toggle", step: 1, animationTime: 150 }}
              onTransform={(_, state) => setZoom(Math.round(state.scale * 100))}
            >
              {/* Size the pan bounds to the visible image, excluding letterboxing. */}
              <TransformComponent
                wrapperStyle={{
                  width: "100%",
                  height: "100%",
                  touchAction: "none",
                }}
                wrapperClass={
                  zoom > 100
                    ? "cursor-grab active:cursor-grabbing"
                    : "cursor-zoom-in"
                }
                contentStyle={{
                  width: `min(100cqw, ${100 * aspect}cqh)`,
                  height: `min(100cqh, ${100 / aspect}cqw)`,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                {/* eslint-disable-next-line @next/next/no-img-element -- Reuse the original asset URL. */}
                <img
                  src={image.currentSrc || image.src}
                  alt={image.alt}
                  draggable={false}
                  className="max-w-none shrink-0 bg-white select-none"
                  style={{
                    width: sideways ? ratio * 100 + "%" : "100%",
                    transform: `rotate(${rotation}deg)`,
                  }}
                  onLoad={({ currentTarget }) =>
                    setRatio(
                      currentTarget.naturalWidth / currentTarget.naturalHeight
                    )
                  }
                  onError={() => setFailed(true)}
                />
              </TransformComponent>
            </TransformWrapper>
          )}
        </div>
        <div className="flex items-center justify-center gap-1 sm:gap-2">
          <Button
            type="button"
            variant="ghost"
            size="icon-lg"
            aria-label="缩小"
            title="缩小 (-)"
            focusableWhenDisabled
            className="aria-disabled:opacity-50"
            disabled={failed || zoom <= minScale * 100}
            onClick={zoomOut}
          >
            <Minus />
          </Button>
          <span className="w-12 text-center tabular-nums" aria-live="polite">
            {zoom}%
          </span>
          <Button
            type="button"
            variant="ghost"
            size="icon-lg"
            aria-label="放大"
            title="放大 (+)"
            focusableWhenDisabled
            className="aria-disabled:opacity-50"
            disabled={failed || zoom >= maxScale * 100}
            onClick={zoomIn}
          >
            <Plus />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-lg"
            aria-label="适应窗口"
            title="适应窗口 (0)"
            disabled={failed}
            onClick={fit}
          >
            <Maximize />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-lg"
            aria-label="顺时针旋转"
            title="顺时针旋转 (R)"
            disabled={failed}
            onClick={rotate}
          >
            <RotateCw />
          </Button>
          <DialogClose
            render={
              <Button
                type="button"
                variant="ghost"
                size="icon-lg"
                aria-label="关闭图片"
                title="关闭图片 (Esc)"
              />
            }
          >
            <X />
          </DialogClose>
        </div>
      </DialogContent>
    </Dialog>
  )
}

// Bind after inserting rendered HTML, including content outside React's DOM tree.
export function useImageViewer() {
  const [image, setImage] = useState<HTMLImageElement | null>(null)
  const bindImages = useCallback((root: HTMLElement) => {
    const controller = new AbortController()
    const options = { signal: controller.signal }
    root.querySelectorAll<HTMLImageElement>("img[src]").forEach((img) => {
      img.tabIndex = 0
      img.setAttribute("role", "button")
      img.setAttribute(
        "aria-label",
        img.alt ? "放大查看 " + img.alt : "放大查看图片"
      )
      img.classList.add(
        "cursor-zoom-in",
        "relative",
        "z-10",
        "pointer-events-auto"
      )
      function open(event: Event) {
        event.preventDefault()
        event.stopPropagation()
        setImage(img)
      }
      img.addEventListener("click", open, options)
      img.addEventListener(
        "keydown",
        (event) => {
          if (event.key === "Enter" || event.key === " ") open(event)
        },
        options
      )
    })
    return () => controller.abort()
  }, [])
  return {
    bindImages,
    viewer: image && (
      <ImageViewer image={image} onClose={() => setImage(null)} />
    ),
  }
}
