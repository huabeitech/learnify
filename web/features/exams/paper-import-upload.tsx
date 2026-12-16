"use client"
import { useRef, useState, useEffect, useEffectEvent } from "react"
import { useForm, useWatch } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import {
  ClipboardPaste,
  LoaderCircle,
  FileText,
  ArrowUp,
  ArrowDown,
  Upload,
  X,
} from "lucide-react"
import { request, errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import {
  Field,
  FieldGroup,
  FieldError,
  FieldLabel,
} from "@/components/ui/field"
import { Textarea } from "@/components/ui/textarea"
import { cn } from "@/lib/utils"
import { useUnsavedChanges } from "./shared"
import { importUrl } from "./paper-import-types"

const fileSchema = z.custom<File>(
  (v) =>
    v instanceof File &&
    /\.(docx|pdf)$/i.test(v.name) &&
    v.size > 0 &&
    v.size <= 10 * 1024 * 1024,
  "请选择非空且不超过 10 MiB 的 DOCX 或 PDF"
)
const schema = z
  .object({
    files: z.array(fileSchema).max(10),
    text: z
      .string()
      .refine(
        (v) => new TextEncoder().encode(v).length <= 240000,
        "文本超过 240000 字节，请拆分后提交"
      ),
  })
  .refine((v) => v.files.length > 0 || Boolean(v.text.trim()), {
    path: ["text"],
    message: "请上传资料或粘贴文本",
  })
type Form = z.infer<typeof schema>

export function ImportUpload({
  active,
  onSubmit,
}: {
  active: boolean
  onSubmit: (id: number) => void
}) {
  const {
    control,
    register,
    setValue,
    reset,
    clearErrors,
    setError,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<Form>({
    resolver: zodResolver(schema),
    defaultValues: { files: [], text: "" },
  })
  const [files, text] = useWatch({
    control,
    name: ["files", "text"],
  })
  const [typing, setTyping] = useState(false),
    [drag, setDrag] = useState(false)
  const fileRef = useRef<HTMLInputElement>(null)
  const key = useRef(""),
    locked = useRef(false)
  useUnsavedChanges(Boolean(files.length || text))
  function changed() {
    key.current = ""
    clearErrors()
  }
  function update(next: File[]) {
    changed()
    setValue("files", next)
  }
  function add(list: FileList | null) {
    if (!list?.length || locked.current) return
    const next = [...files, ...Array.from(list)]
    const invalid = next.find((f) => !fileSchema.safeParse(f).success)
    const message = invalid
      ? invalid.name + "：请选择非空且不超过 10 MiB 的 DOCX 或 PDF"
      : next.length > 10 ||
          next.reduce((sum, f) => sum + f.size, 0) > 50 * 1024 * 1024
        ? "最多上传 10 个文件，合计不超过 50 MiB"
        : null
    if (message) {
      setError("root", { message })
      return
    }
    update(next)
  }
  function move(i: number, offset: number) {
    const next = files.slice()
    next.splice(i + offset, 0, ...next.splice(i, 1))
    update(next)
  }
  function paste(value: string) {
    if (locked.current) return
    changed()
    setValue("text", value)
    setTyping(true)
  }
  const pasteSource = useEffectEvent((e: ClipboardEvent) => {
    if (typing || isSubmitting || !e.clipboardData || e.defaultPrevented) return
    if (
      e.target instanceof Element &&
      e.target.closest("textarea,input,[contenteditable=true],[role=dialog]")
    )
      return
    if (e.clipboardData.files.length) add(e.clipboardData.files)
    else if (e.clipboardData.getData("text/plain"))
      paste(e.clipboardData.getData("text/plain"))
    else return
    e.preventDefault()
  })
  useEffect(() => {
    if (!active) return
    const listener = (event: ClipboardEvent) => pasteSource(event)
    document.addEventListener("paste", listener)
    return () => document.removeEventListener("paste", listener)
  }, [active])
  const submit = (event: React.FormEvent<HTMLFormElement>) =>
    handleSubmit(async (data) => {
      if (locked.current) return
      locked.current = true
      try {
        const body = new FormData()
        for (const f of data.files) body.append("files", f)
        if (data.text.trim()) body.set("text", data.text)
        key.current ||= crypto.randomUUID()
        body.set("requestKey", key.current)
        const id = await request<number>(
          importUrl,
          { method: "POST", body },
          60000
        )
        reset()
        changed()
        setTyping(false)
        onSubmit(id)
      } catch (e) {
        setError("root", { message: errorMessage(e, "提交失败，请重试") })
      } finally {
        locked.current = false
      }
    })(event)
  const textField = register("text")
  const ready = Boolean(files.length || text.trim())

  return (
    <form onSubmit={submit} className="space-y-3 md:space-y-6">
      <fieldset disabled={isSubmitting} className="min-w-0">
        <input
          className="hidden"
          type="file"
          ref={fileRef}
          accept=".pdf,.docx"
          multiple
          aria-label="导入资料"
          onChange={(e) => {
            add(e.target.files)
            e.target.value = ""
          }}
        />
        <FieldGroup className="gap-3 md:gap-5">
          <Field>
            <div
              tabIndex={typing ? -1 : 0}
              role="group"
              aria-label="拖入文件或粘贴试卷内容"
              onDragOver={(e) => {
                e.preventDefault()
                if (!isSubmitting) setDrag(true)
              }}
              onDragLeave={(e) => {
                if (
                  !(e.relatedTarget instanceof Node) ||
                  !e.currentTarget.contains(e.relatedTarget)
                )
                  setDrag(false)
              }}
              onDrop={(e) => {
                e.preventDefault()
                setDrag(false)
                if (isSubmitting) return
                if (e.dataTransfer.files.length) add(e.dataTransfer.files)
                else if (e.dataTransfer.getData("text/plain"))
                  paste(e.dataTransfer.getData("text/plain"))
              }}
              className={cn(
                "flex min-h-60 flex-col items-center justify-center gap-4 rounded-md border border-dashed border-primary/40 bg-primary/[0.03] p-4 text-center outline-none focus-visible:ring-2 focus-visible:ring-ring md:min-h-72",
                typing &&
                  "items-stretch gap-2 border-solid bg-background text-left focus-within:ring-2 focus-within:ring-ring",
                drag && "border-primary bg-primary/10"
              )}
            >
              {typing ? (
                <>
                  <div className="flex items-center justify-between">
                    <FieldLabel htmlFor="paper-text">粘贴文本</FieldLabel>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => fileRef.current?.click()}
                    >
                      添加文件
                    </Button>
                    <Button
                      variant="ghost"
                      onClick={() => {
                        paste("")
                        setTyping(false)
                      }}
                    >
                      清空
                    </Button>
                  </div>
                  <Textarea
                    id="paper-text"
                    autoFocus
                    {...textField}
                    onChange={(e) => {
                      changed()
                      void textField.onChange(e)
                    }}
                    className="[field-sizing:fixed] h-44 resize-none"
                    placeholder="粘贴试题内容。答案、解析和评分要点可一并粘贴，也可留空。"
                    aria-invalid={!!errors.text}
                  />
                  <span className="text-right text-xs text-muted-foreground">
                    共 {text.length} 字
                  </span>
                </>
              ) : (
                <>
                  <div className="relative mb-2 text-primary dark:text-[var(--nav-selected-text)]">
                    <div className="absolute inset-0 -rotate-12 rounded-md bg-primary/10" />
                    <FileText className="relative size-14 stroke-[1.3]" />
                    <Upload className="absolute -right-2 -bottom-1 size-8 rounded-md bg-primary p-1.5 text-primary-foreground" />
                  </div>
                  <div className="space-y-2">
                    <p className="text-base font-semibold wrap-anywhere md:text-lg">
                      拖入同一份试卷的资料，或粘贴文本
                    </p>
                    <p className="text-sm text-muted-foreground">
                      试题、答案、解析和评分标准可一起上传，AI 自动整理。
                      <br />
                      支持 DOCX 和 PDF（含扫描件），最多 10 个，每个不超过 10
                      MiB，合计不超过 50 MiB。
                    </p>
                  </div>
                  <div className="mt-2 flex flex-wrap justify-center gap-3">
                    <Button
                      size="lg"
                      className="px-5 max-md:h-11"
                      onClick={() => fileRef.current?.click()}
                    >
                      <Upload />
                      {files.length ? "继续添加" : "选择文件"}
                    </Button>
                    <Button
                      size="lg"
                      className="px-5 max-md:h-11"
                      variant="outline"
                      onClick={() => paste("")}
                    >
                      <ClipboardPaste />
                      粘贴文本
                    </Button>
                  </div>
                </>
              )}
            </div>
            {files.length > 0 && (
              <ol className="divide-y rounded-md border">
                {files.map((f, i) => (
                  <li
                    key={i}
                    className="flex items-center gap-2 px-3 py-1 text-sm"
                  >
                    <FileText className="size-4 shrink-0 text-muted-foreground" />
                    <span title={f.name} className="min-w-0 flex-1 truncate">
                      {f.name}
                    </span>
                    <span className="text-xs text-muted-foreground">
                      {Math.ceil(f.size / 1024)} KB
                    </span>
                    <Button
                      variant="ghost"
                      size="icon"
                      disabled={!i}
                      aria-label={"上移 " + f.name}
                      onClick={() => move(i, -1)}
                    >
                      <ArrowUp />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      disabled={i === files.length - 1}
                      aria-label={"下移 " + f.name}
                      onClick={() => move(i, 1)}
                    >
                      <ArrowDown />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={"移除 " + f.name}
                      onClick={() => update(files.filter((_, j) => i !== j))}
                    >
                      <X />
                    </Button>
                  </li>
                ))}
              </ol>
            )}
            <FieldError errors={[errors.text, errors.root]} />
          </Field>
          <div className="flex flex-wrap items-center gap-2 md:gap-4">
            <Button
              className="ml-auto px-6 max-md:h-11 max-md:w-full"
              type="submit"
              size="lg"
              disabled={isSubmitting || !ready}
            >
              {isSubmitting ? "正在提交…" : "开始识别"}
            </Button>
          </div>
        </FieldGroup>
      </fieldset>
      {isSubmitting && (
        <div
          role="status"
          className="flex items-center gap-2 rounded-md bg-muted/50 px-4 py-4 text-sm text-muted-foreground"
        >
          <LoaderCircle className="size-5 shrink-0 motion-safe:animate-spin" />
          {files.length ? "正在上传文件，请稍候…" : "正在提交试卷文本…"}
        </div>
      )}
    </form>
  )
}
