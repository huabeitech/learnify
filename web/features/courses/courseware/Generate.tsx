import { useState } from "react"
import { Sparkles, Paperclip, X } from "lucide-react"

import { Textarea } from "@/components/ui/textarea"
import { Button } from "@/components/ui/button"
import { request } from "@/api/client"
import { base } from "./data"

export function Generate({
  title,
  onCreated,
  run,
  working,
}: {
  title: string
  onCreated: (id: number) => Promise<void>
  run: (f: () => Promise<void>) => void
  working: boolean
}) {
  const [files, setFiles] = useState<File[]>([])
  const [prompt, setPrompt] = useState(title)
  const [key, setKey] = useState(() => crypto.randomUUID())
  return (
    <form
      className="grid gap-5"
      onChange={() => setKey(crypto.randomUUID())}
      onSubmit={(e) => {
        e.preventDefault()
        e.stopPropagation()
        const data = new FormData(e.currentTarget)
        run(async () => {
          if (
            files.length > 5 ||
            files.some((f) => f.size > 10 * 1024 * 1024 || !f.size)
          )
            throw Error("最多 5 份非空资料，每份不超过 10 MiB")
          const body = new FormData()
          body.set("key", key)
          body.set(
            "settings",
            JSON.stringify({
              auto: true,
              title: prompt.trim().slice(0, 80) || files[0]?.name.slice(0, 80),
              prompt: prompt.trim() || "根据上传资料制作培训课程",
              theme: "auto",
              minutes: 10,
              passing: 80,
              questions: 3,
              interactive: true,
              strict: files.length > 0 && data.has("strict"),

              sourceImages: files.length > 0 && data.has("sourceImages"),
              images: data.has("images"),
            })
          )
          files.forEach((f) => body.append("files", f))
          const r = await request<{ id: number }>(
            base,
            { method: "POST", body },
            120000
          )
          await onCreated(r.id)
        })
      }}
    >
      <div className="mx-auto mt-6 grid w-full max-w-2xl gap-5">
        <div className="text-center">
          <Sparkles className="mx-auto mb-3 size-7 text-primary" />
          <h2 className="text-2xl font-semibold">今天想制作什么课程？</h2>
        </div>
        <div className="rounded-xl border bg-background p-3 shadow-sm focus-within:border-primary">
          <Textarea
            autoFocus
            aria-label="课程需求"
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            onKeyDown={(e) => {
              if (
                e.key === "Enter" &&
                !e.shiftKey &&
                !e.nativeEvent.isComposing
              ) {
                e.preventDefault()
                if (!working && (prompt.trim() || files.length))
                  e.currentTarget.form?.requestSubmit()
              }
            }}
            maxLength={3000}
            placeholder="描述培训主题、受众、时长，或上传资料。发送后可以继续对话修改。"
            className="min-h-28 resize-none border-0 shadow-none outline-none focus-visible:ring-0 focus-visible:outline-none"
          />
          <div className="flex flex-wrap items-center gap-3 text-sm">
            <label className="flex cursor-pointer items-center gap-1">
              <Paperclip className="size-4" />
              添加资料
              <input
                className="sr-only"
                type="file"
                multiple
                accept=".docx,.pdf,.txt"
                onChange={(e) => {
                  setFiles([...files, ...Array.from(e.target.files ?? [])])
                  e.target.value = ""
                }}
              />
            </label>
            <label>
              <input type="checkbox" name="images" defaultChecked /> 自动配图
            </label>
            <Button
              className="ml-auto"
              type="submit"
              disabled={working || (!prompt.trim() && !files.length)}
            >
              开始生成
            </Button>
          </div>
        </div>
        <div className="flex flex-wrap justify-center gap-2">
          {["新员工入职培训", "网络安全意识", "安全生产培训"].map((t) => (
            <Button
              key={t}
              variant="outline"
              type="button"
              onClick={() => {
                setKey(crypto.randomUUID())
                setPrompt(
                  "请制作一门" +
                    t +
                    "课程，时长 10 分钟，加入情景互动和 3 道测验。"
                )
              }}
            >
              {t}
            </Button>
          ))}
        </div>{" "}
        {files.map((f, i) => (
          <div key={i} className="flex min-w-0 items-center gap-1">
            <span className="truncate">{f.name}</span>
            <Button
              type="button"
              size="icon-sm"
              variant="ghost"
              aria-label="移除资料"
              onClick={() => {
                setFiles(files.filter((_, j) => j !== i))
                setKey(crypto.randomUUID())
              }}
            >
              <X />
            </Button>
          </div>
        ))}
        {!!files.length && (
          <>
            <label>
              <input type="checkbox" name="strict" defaultChecked />{" "}
              严格依据参考资料生成
            </label>
            <label className="block">
              <input type="checkbox" name="sourceImages" /> 允许将引用的 PDF 或
              Word 整页作为插图展示给学员
            </label>
            <p className="text-xs text-muted-foreground">
              资料文字将发送到配置的模型服务。请确认有权使用这些资料。
            </p>
          </>
        )}
      </div>
    </form>
  )
}
