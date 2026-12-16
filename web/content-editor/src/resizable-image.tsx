import { closeHistory } from "@tiptap/pm/history"
import Image from "@tiptap/extension-image"
import {
  NodeViewWrapper,
  ReactNodeViewRenderer,
  type NodeViewProps,
} from "@tiptap/react"
import { useRef, useState, type PointerEvent } from "react"

const corners = [
  { name: "左上", side: "nw", x: -1, y: -1 },
  { name: "右上", side: "ne", x: 1, y: -1 },
  { name: "左下", side: "sw", x: -1, y: 1 },
  { name: "右下", side: "se", x: 1, y: 1 },
] as const

function ImageView({ node, selected, editor, getPos }: NodeViewProps) {
  const image = useRef<HTMLImageElement>(null)
  const drag = useRef<{
    pointer: number
    x: number
    y: number
    width: number
    height: number
    max: number
  } | null>(null)
  const [liveWidth, setLiveWidth] = useState<number>()
  function start(event: PointerEvent<HTMLButtonElement>) {
    if (
      !editor.isEditable ||
      event.button !== 0 ||
      !image.current?.naturalWidth
    )
      return
    event.preventDefault()
    event.stopPropagation()
    const rect = image.current.getBoundingClientRect()
    const max = event.currentTarget.closest(".ce-image-block")!.clientWidth
    drag.current = {
      pointer: event.pointerId,
      x: event.clientX,
      y: event.clientY,
      width: rect.width,
      height: rect.height,
      max,
    }
    event.currentTarget.setPointerCapture(event.pointerId)
  }
  function widthAt(
    event: PointerEvent<HTMLButtonElement>,
    corner: (typeof corners)[number]
  ) {
    const state = drag.current
    if (
      !state ||
      state.pointer !== event.pointerId ||
      !state.width ||
      !state.height
    )
      return
    const slope = state.height / state.width
    const dx = (event.clientX - state.x) * corner.x
    const dy = (event.clientY - state.y) * corner.y
    const width = state.width + (dx + slope * dy) / (1 + slope * slope)
    return Math.round(
      Math.min(state.max, Math.max(Math.min(32, state.width), width))
    )
  }
  function cancel() {
    drag.current = null
    setLiveWidth(undefined)
  }
  return (
    <NodeViewWrapper className="ce-image-block" contentEditable={false}>
      <span className="ce-image-frame" data-selected={selected || undefined}>
        <img
          ref={image}
          data-drag-handle
          src={node.attrs.src}
          alt={node.attrs.alt || ""}
          title={node.attrs.title || undefined}
          width={liveWidth ?? node.attrs.width ?? undefined}
          height={node.attrs.height ?? undefined}
        />
        {selected &&
          corners.map((corner) => (
            <button
              type="button"
              key={corner.side}
              tabIndex={-1}
              className="ce-resize-handle"
              data-corner={corner.side}
              aria-label={`从${corner.name}角缩放图片`}
              onPointerDown={start}
              onPointerMove={(event) => {
                const width = widthAt(event, corner)
                if (width !== undefined) setLiveWidth(width)
              }}
              onPointerUp={(event) => {
                const width = widthAt(event, corner)
                const state = drag.current
                if (
                  width !== undefined &&
                  state &&
                  editor.isEditable &&
                  width !== Math.round(state.width)
                ) {
                  const pos = getPos()
                  if (pos !== undefined) {
                    const height = Math.max(
                      1,
                      Math.round((width * state.height) / state.width)
                    )
                    editor.view.dispatch(
                      closeHistory(editor.state.tr)
                        .setNodeAttribute(pos, "width", width)
                        .setNodeAttribute(pos, "height", height)
                    )
                  }
                }
                cancel()
              }}
              onLostPointerCapture={cancel}
              onPointerCancel={cancel}
            />
          ))}
      </span>
    </NodeViewWrapper>
  )
}

export const ResizableImage = Image.extend({
  addNodeView() {
    return ReactNodeViewRenderer(ImageView)
  },
}).configure({ allowBase64: true })
