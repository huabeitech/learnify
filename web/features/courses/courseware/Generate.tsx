import { useState } from "react"
import { Sparkles, Paperclip, X } from "lucide-react"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Button } from "@/components/ui/button"
import { request } from "@/api/client"
import { base, themes, labelStyle, selectStyle } from "./data"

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
  const [quiz, setQuiz] = useState(true)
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
              title: String(data.get("title")).trim(),
              prompt: data.get("prompt"),
              audience: data.get("audience"),
              theme: data.get("theme"),
              minutes: Number(data.get("minutes")),
              passing: quiz ? Number(data.get("passing")) : 80,
              questions: quiz ? Number(data.get("questions")) : 0,
              strict: files.length > 0 && data.has("strict"),
              interactive: data.has("interactive"),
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
      <label className={labelStyle}>
        培训主题
        <Input
          autoFocus
          required
          maxLength={100}
          defaultValue={title.slice(0, 100)}
          name="title"
          placeholder="例如：新员工网络安全意识培训"
        />
      </label>
      <div className="grid gap-2">
        <div className="font-medium">参考资料</div>
        <label className="flex flex-wrap items-center justify-center gap-2 rounded-md border border-dashed bg-muted/30 p-4 text-primary focus-within:ring-2 hover:cursor-pointer">
          <Paperclip className="size-4" />
          添加文件
          <input
            className="sr-only"
            multiple
            type="file"
            accept=".pdf,.docx,.txt"
            onChange={(e) => {
              setFiles([...files, ...Array.from(e.target.files ?? [])])
              e.target.value = ""
            }}
          />
          <span className="text-xs text-muted-foreground">
            PDF、DOCX、TXT，最多 5 份，每份 10 MiB
          </span>
        </label>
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
      <label className={labelStyle}>
        生成要求
        <Textarea
          maxLength={3000}
          name="prompt"
          placeholder="希望学员掌握哪些知识？需要重点练习什么场景？"
        />
      </label>
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
        <label className={labelStyle}>
          目标学员
          <Input name="audience" maxLength={120} placeholder="通用" />
        </label>
        <label className={labelStyle}>
          预计时长
          <select className={selectStyle} name="minutes" defaultValue={10}>
            {[5, 10, 15, 20, 25, 30].map((v) => (
              <option key={v} value={v}>
                {v} 分钟
              </option>
            ))}
          </select>
        </label>
        <label className={labelStyle}>
          视觉风格
          <select name="theme" className={selectStyle}>
            {Object.entries({ auto: "自动匹配", ...themes }).map(([k, v]) => (
              <option value={k} key={k}>
                {v}
              </option>
            ))}
          </select>
        </label>
      </div>
      <div className="flex flex-wrap gap-4 accent-primary">
        <label>
          <input type="checkbox" name="interactive" defaultChecked /> 互动练习
        </label>
        <label>
          <input type="checkbox" name="images" defaultChecked /> 自动配图
        </label>
        <label>
          <input
            type="checkbox"
            checked={quiz}
            onChange={(e) => setQuiz(e.target.checked)}
          />{" "}
          随堂测验
        </label>
      </div>
      {quiz && (
        <div className="grid grid-cols-2 gap-3">
          <label className={labelStyle}>
            测验题数
            <Input
              name="questions"
              required
              type="number"
              min={1}
              max={20}
              defaultValue={5}
            />
          </label>
          <label className={labelStyle}>
            通过分数
            <Input
              name="passing"
              required
              type="number"
              min={1}
              max={100}
              defaultValue={80}
            />
          </label>
        </div>
      )}
      <div className="flex justify-end">
        <Button disabled={working} type="submit">
          <Sparkles />
          {working ? "正在提交…" : "开始生成"}
        </Button>
      </div>
    </form>
  )
}
