import { useState } from "react"
import { ArrowDown, ArrowUp, ImagePlus, Trash2, Sparkles } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { dialog } from "@/components/dialog"
import {
  type Content,
  type Page,
  type Kind,
  quiz,
  newItems,
  kinds,
  labelStyle,
  selectStyle,
  themes,
} from "./data"

export function PageFields({
  content: c,
  index,
  update,
  upload,
  rewrite,
  remove,
  move,
}: {
  content: Content
  index: number
  update: (changes: Partial<Content>) => void
  upload: (f: File) => void
  rewrite: (text: string) => void
  remove: () => void
  move: (d: number) => void
}) {
  const p = c.pages[index]
  const [prompt, setPrompt] = useState("")
  const set = (changes: Partial<Page>) =>
    update({
      pages: c.pages.map((v, i) => (index === i ? { ...v, ...changes } : v)),
    })
  const image = p ? p.image : c.cover
  const picture = (
    <div className="flex flex-wrap items-center gap-2">
      <label className="flex cursor-pointer items-center gap-2 rounded-md border p-2 focus-within:ring-2">
        <ImagePlus className="size-4" />
        {image ? "替换图片" : "添加图片"}
        <input
          className="sr-only"
          type="file"
          accept="image/png,image/jpeg"
          onChange={(e) => {
            const f = e.target.files?.[0]
            if (f) upload(f)
            e.target.value = ""
          }}
        />
      </label>
      {image && (
        <Button
          variant="ghost"
          onClick={() => (p ? set({ image: "" }) : update({ cover: "" }))}
        >
          移除图片
        </Button>
      )}
    </div>
  )
  if (!p)
    return (
      <>
        <label className={labelStyle}>
          课件标题
          <Input
            value={c.title}
            maxLength={100}
            onChange={(e) => update({ title: e.target.value })}
          />
        </label>
        <label className={labelStyle}>
          导语
          <Textarea
            maxLength={300}
            value={c.subtitle}
            onChange={(e) => update({ subtitle: e.target.value })}
          />
        </label>
        {picture}
        <label className={labelStyle}>
          视觉风格
          <select
            value={c.theme}
            className={selectStyle}
            onChange={(e) => update({ theme: e.target.value })}
          >
            {Object.entries(themes).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
        </label>
        <label className={labelStyle}>
          预计时长（分钟）
          <Input
            type="number"
            min={5}
            max={30}
            value={c.minutes || ""}
            onChange={(e) => update({ minutes: Number(e.target.value) })}
          />
        </label>
        {c.pages.some(quiz) && (
          <label className={labelStyle}>
            通过分数
            <Input
              type="number"
              min={1}
              max={100}
              value={c.passing || ""}
              onChange={(e) => update({ passing: Number(e.target.value) })}
            />
          </label>
        )}
        {!!c.warnings?.length && (
          <div className="rounded-md bg-muted p-3 text-xs leading-6">
            <b>生成时的复核建议</b>
            {c.warnings.map((v, i) => (
              <p key={i}>{v}</p>
            ))}
          </div>
        )}
      </>
    )
  const items = p.items ?? []
  const hasCorrect =
    quiz(p) || ["scenario", "practice", "judgment"].includes(p.kind)
  const fixed = ["compare", "judgment", "boolean"].includes(p.kind)
  return (
    <>
      <div className="flex items-center gap-1">
        <select
          className={selectStyle}
          aria-label="页面类型"
          value={p.kind}
          onChange={async (e) => {
            const kind = e.target.value as Kind
            if (
              !items.length ||
              (await dialog.confirm({
                content: "切换类型会重置本页选项，继续吗？",
              }))
            )
              set({ kind, items: newItems(kind) })
          }}
        >
          {Object.entries(kinds).map(([k, v]) => (
            <option value={k} key={k}>
              {v}
            </option>
          ))}
        </select>
        <Button
          variant="ghost"
          size="icon"
          aria-label="上移"
          disabled={!index}
          onClick={() => move(-1)}
        >
          <ArrowUp />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          aria-label="下移"
          disabled={index === c.pages.length - 1}
          onClick={() => move(1)}
        >
          <ArrowDown />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          aria-label="删除页面"
          onClick={remove}
        >
          <Trash2 />
        </Button>
      </div>
      <label className={labelStyle}>
        {quiz(p) ? "题干" : "页面标题"}
        <Textarea
          value={p.title}
          maxLength={160}
          onChange={(e) => set({ title: e.target.value })}
        />
      </label>
      <label className={labelStyle}>
        正文
        <Textarea
          rows={3}
          value={p.text}
          maxLength={1500}
          onChange={(e) => set({ text: e.target.value })}
        />
      </label>
      {p.source && (
        <details>
          <summary className="cursor-pointer">生成时引用的原文</summary>
          <p className="mt-1 text-muted-foreground">{p.source}</p>
        </details>
      )}
      {picture}
      {items.map((v, i) => (
        <div className="grid gap-2 rounded-md border p-3" key={i}>
          <div className="flex items-center justify-between">
            <span>
              {hasCorrect ? "选项" : "内容"} {i + 1}
            </span>
            {hasCorrect && (
              <label>
                <input
                  type={p.kind === "multiple" ? "checkbox" : "radio"}
                  name="answer"
                  checked={v.correct}
                  onChange={(e) =>
                    set({
                      items: items.map((it, j) => ({
                        ...it,
                        correct:
                          i === j
                            ? e.target.checked
                            : p.kind === "multiple" && it.correct,
                      })),
                    })
                  }
                />{" "}
                正确答案
              </label>
            )}
            {!fixed && (
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label="移除内容项"
                onClick={() => set({ items: items.filter((_, j) => i !== j) })}
              >
                <Trash2 />
              </Button>
            )}
          </div>
          {(["text", "feedback"] as const).map((k) => (
            <Textarea
              key={k}
              aria-label={k === "text" ? "内容" : "说明或解析"}
              placeholder={k === "text" ? "内容" : "说明或解析"}
              value={v[k]}
              maxLength={k === "text" ? 300 : 600}
              onChange={(e) =>
                set({
                  items: items.map((it, j) =>
                    j === i ? { ...it, [k]: e.target.value } : it
                  ),
                })
              }
            />
          ))}
        </div>
      ))}
      {!fixed &&
        !["notice", "article"].includes(p.kind) &&
        items.length < 8 && (
          <Button
            variant="outline"
            onClick={() =>
              set({
                items: [...items, { text: "", feedback: "", correct: false }],
              })
            }
          >
            添加{hasCorrect ? "选项" : "内容项"}
          </Button>
        )}
      <label className={labelStyle}>
        AI 调整本页
        <Textarea
          value={prompt}
          maxLength={1500}
          onChange={(e) => setPrompt(e.target.value)}
          placeholder="例如：换成真实的工作场景"
        />
      </label>
      <Button
        variant="secondary"
        disabled={!prompt.trim()}
        onClick={() => rewrite(prompt)}
      >
        <Sparkles />
        重新生成本页
      </Button>
    </>
  )
}
