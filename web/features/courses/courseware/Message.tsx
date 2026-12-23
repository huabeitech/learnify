import { useState } from "react"
import Markdown from "react-markdown"
import { Check, Copy, Paperclip, Quote, X, AlertCircle } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

export function Reference({
  text,
  remove,
}: {
  text: string
  remove?: () => void
}) {
  const error = text.startsWith("试学失败：")
  const version = text.startsWith("版本 ")
  const Icon = error ? AlertCircle : Quote
  const label = error ? "试学错误" : version ? "历史版本" : "选中元素"
  return (
    <div
      className={cn(
        "mb-2 flex items-start gap-1 rounded-sm border-l-2 bg-background/75 px-2 py-1.5 text-xs",
        error ? "border-destructive" : "border-primary"
      )}
    >
      <details className="group min-w-0 flex-1">
        <summary className="cursor-pointer list-none">
          <span
            className={cn(
              "flex items-center gap-1.5 font-medium",
              error ? "text-destructive" : "text-primary"
            )}
          >
            <Icon className="size-3.5" />
            {label}
            <span className="ml-auto font-normal text-muted-foreground group-open:hidden">
              展开
            </span>
            <span className="ml-auto hidden font-normal text-muted-foreground group-open:inline">
              收起
            </span>
          </span>
          <span className="mt-1 line-clamp-2 text-muted-foreground group-open:hidden">
            {text
              .replace(/^试学失败：/, "")
              .replace(/<[^>]*>/g, " ")
              .trim() || text}
          </span>
        </summary>
        <div className="mt-1 max-h-44 overflow-auto wrap-anywhere whitespace-pre-wrap">
          {text}
        </div>
      </details>
      {remove && (
        <Button
          size="icon"
          variant="ghost"
          aria-label="取消引用"
          className="size-5"
          onClick={remove}
        >
          <X />
        </Button>
      )}
    </div>
  )
}
export function Prompt({
  text,
  focus,
  files,
}: {
  text: string
  focus?: string
  files?: string[]
}) {
  return (
    <div className="ml-auto w-fit max-w-[92%] min-w-0 rounded-md bg-primary/10 px-3.5 py-2.5 wrap-anywhere whitespace-pre-wrap">
      {focus && <Reference text={focus} />}
      {files?.map((file, i) => (
        <div
          key={i}
          className="mb-1 flex items-center gap-1.5 text-xs text-muted-foreground"
        >
          <Paperclip className="size-3 shrink-0" />
          {file}
        </div>
      ))}
      {text}
    </div>
  )
}
export function Reply({ text }: { text: string }) {
  return (
    <div className="min-w-0 space-y-2 wrap-anywhere [&_code]:bg-muted [&_code]:text-xs [&_li]:ml-5 [&_ol]:list-decimal [&_p]:whitespace-pre-wrap [&_pre]:overflow-auto [&_pre]:rounded-sm [&_pre]:bg-muted [&_pre]:p-2 [&_ul]:list-disc">
      <Markdown
        skipHtml
        allowedElements={[
          "p",
          "strong",
          "em",
          "ol",
          "ul",
          "li",
          "pre",
          "code",
          "blockquote",
          "br",
          "h1",
          "h2",
          "h3",
          "h4",
        ]}
        unwrapDisallowed
      >
        {text}
      </Markdown>
    </div>
  )
}
export function CopyMessage({ text }: { text: string }) {
  const [status, set] = useState("")
  return (
    <Button
      size="icon"
      variant="ghost"
      className="size-7"
      aria-label="复制消息"
      title={status || "复制消息"}
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(text)
          set("已复制")
        } catch {
          set("复制失败")
        }
        setTimeout(() => set(""), 1800)
      }}
    >
      {status === "已复制" ? <Check /> : <Copy />}
      {status === "复制失败" && (
        <span className="absolute bg-background text-xs">复制失败</span>
      )}
    </Button>
  )
}
