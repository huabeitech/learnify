import { useState } from "react"
import { FieldText } from "./field-text"
import { ArrowDown, ArrowUp, Copy, Trash2 } from "lucide-react"

import type { Item } from "./layout"
import { clamp } from "./stage"
import { Upload } from "./upload"
function NumberField({
  label,
  value,
  min,
  max,
  step,
  apply,
}: {
  label: string
  value: number
  min: number
  max: number
  step: number
  apply: (v: number) => void
}) {
  const [draft, edit] = useState<string>()
  return (
    <label>
      {label}
      <input
        type="number"
        min={min}
        max={max}
        step={step}
        value={draft ?? Number(value.toFixed(1))}
        onFocus={(e) => e.target.select()}
        onChange={(e) => {
          edit(e.target.value)
          const v = e.target.valueAsNumber
          if (v >= min && v <= max) apply(step === 1 ? Math.round(v) : v)
        }}
        onKeyDown={(e) => {
          if (e.key === "Enter") e.currentTarget.blur()
        }}
        onBlur={() => {
          if (draft !== undefined && draft !== "") {
            const v = clamp(+draft, min, max)
            if (v !== value) apply(step === 1 ? Math.round(v) : v)
          }
          edit(undefined)
        }}
      />
    </label>
  )
}
type Props = {
  item: Item
  change: (v: Partial<Item>) => void
  remove: () => void
  copy: () => void
  order: (dir: number) => void
  fail: (s: string) => void
}
export function Properties({
  item: t,
  change,
  remove,
  copy,
  order,
  fail,
}: Props) {
  function num(
    k: "x" | "y" | "w" | "h" | "size" | "spacing" | "leading",
    label: string,
    min = 0,
    max = 2000,
    step = 1
  ) {
    return (
      <NumberField
        label={label}
        min={min}
        max={max}
        step={step}
        value={t[k] ?? 0}
        apply={(v) => change({ [k]: v })}
      />
    )
  }
  return (
    <>
      <div className="flex items-center justify-between">
        <strong>
          {t.kind === "text"
            ? "文字属性"
            : t.kind === "qr"
              ? "查验二维码"
              : "图片属性"}
        </strong>
        <div className="flex">
          <button title="上移一层" onClick={() => order(1)}>
            <ArrowUp />
          </button>
          <button title="下移一层" onClick={() => order(-1)}>
            <ArrowDown />
          </button>
          <button title="复制元素" onClick={copy}>
            <Copy />
          </button>
          <button title="删除元素" onClick={remove}>
            <Trash2 />
          </button>
        </div>
      </div>
      {t.kind === "text" ? (
        <>
          <FieldText item={t} change={change} />
          <div className="grid grid-cols-2 gap-2">
            <label>
              字体
              <select
                value={t.font}
                onChange={(e) => change({ font: e.target.value })}
              >
                <option value="serif">思源宋体</option>
                <option value="sans">思源黑体</option>
                <option value="kai">马善政楷书</option>
              </select>
            </label>
            {num("size", "字号", 12, 240)}
          </div>
          <div className="flex items-center gap-1">
            <input
              type="color"
              aria-label="文字颜色"
              value={t.color}
              onChange={(e) => change({ color: e.target.value })}
            />
            {(["bold", "italic", "underline"] as const).map((k, i) => (
              <button
                key={k}
                title={["加粗", "斜体", "下划线"][i]}
                className={["font-bold", "italic", "underline"][i]}
                aria-pressed={!!t[k]}
                onClick={() => change({ [k]: !t[k] })}
              >
                {"BIU"[i]}
              </button>
            ))}
            <select
              aria-label="对齐"
              value={t.align}
              onChange={(e) =>
                change({ align: e.target.value as Item["align"] })
              }
            >
              <option value="left">居左</option>
              <option value="center">居中</option>
              <option value="right">居右</option>
            </select>
          </div>
          <div className="grid grid-cols-2 gap-2">
            {num("spacing", "字间距", 0, 40)}
            {num("leading", "行距", 1, 3, 0.1)}
          </div>
        </>
      ) : t.kind === "image" ? (
        <Upload
          label="替换图片"
          apply={(value) => change({ value })}
          fail={fail}
        />
      ) : (
        <p>签发时自动生成这张证书的查验码，公开查验开关在设置中。</p>
      )}
      <hr />
      <strong>位置与尺寸</strong>
      <div className="grid grid-cols-2 gap-2">
        {num("x", "X")}
        {num("y", "Y")}
        {num("w", "宽度", 8)}
        {t.kind !== "qr" && num("h", "高度", 8)}
      </div>
      <label>
        不透明度 · {Math.round(t.opacity * 100)}%
        <input
          type="range"
          min={0.05}
          max={1}
          step={0.05}
          value={t.opacity}
          onChange={(e) => change({ opacity: +e.target.value })}
        />
      </label>
    </>
  )
}
