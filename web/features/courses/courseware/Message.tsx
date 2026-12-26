import { useState } from "react"
import Markdown from "react-markdown"
import remarkGfm from "remark-gfm"
import {
  Check,
  Copy,
  Paperclip,
  Quote,
  ChevronRight,
  LoaderCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Table } from "@/components/ui/table"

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
    <div className="ml-auto w-fit max-w-[92%] min-w-0 rounded-[14px] rounded-br-md bg-muted px-3.5 py-2.5 wrap-anywhere whitespace-pre-wrap">
      {focus && (
        <details className="group mb-2 rounded-sm border-l-2 border-primary bg-background/75 px-2 py-1.5 text-xs">
          <summary className="cursor-pointer list-none">
            <span className="flex items-center gap-1.5 font-medium text-primary">
              <Quote className="size-3.5" />
              引用内容
              <span className="ml-auto font-normal text-muted-foreground group-open:hidden">
                展开
              </span>
              <span className="ml-auto hidden font-normal text-muted-foreground group-open:inline">
                收起
              </span>
            </span>
            <span className="mt-1 line-clamp-2 text-muted-foreground group-open:hidden">
              {focus.replace(/<[^>]*>/g, " ").trim() || focus}
            </span>
          </summary>
          <div className="mt-1 max-h-44 overflow-auto">{focus}</div>
        </details>
      )}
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
    <div className="min-w-0 space-y-2 wrap-anywhere [&_:is(h1,h2,h3,h4)]:font-semibold [&_:is(h2,h3,h4)]:mt-4 [&_code]:bg-muted [&_code]:text-xs [&_h1]:text-lg [&_h2]:text-base [&_li]:ml-5 [&_ol]:list-decimal [&_p]:whitespace-pre-wrap [&_pre]:overflow-auto [&_pre]:rounded-sm [&_pre]:bg-muted [&_pre]:p-2 [&_ul]:list-disc">
      <Markdown
        remarkPlugins={[remarkGfm]}
        components={{
          table: ({ children }) => (
            <Table className="text-left leading-relaxed [&_:is(th,td)]:min-w-32 [&_:is(th,td)]:border [&_:is(th,td)]:px-3 [&_:is(th,td)]:py-2 [&_:is(th,td)]:align-top [&_th]:bg-muted [&_th]:font-semibold">
              {children}
            </Table>
          ),
        }}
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
          "table",
          "thead",
          "tbody",
          "tr",
          "th",
          "td",
        ]}
        unwrapDisallowed
      >
        {text}
      </Markdown>
    </div>
  )
}
export function ReplySummary({ text }: { text: string }) {
  return (
    <span className="truncate">
      <Markdown
        remarkPlugins={[remarkGfm]}
        skipHtml
        allowedElements={[]}
        unwrapDisallowed
      >
        {text}
      </Markdown>
    </span>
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

export function Process({
  activities = [],
  stage,
  partial,
}: {
  activities?: string[]
  stage?: string
  partial?: string
}) {
  if (!stage && !activities.length) return null
  return (
    <details className="group text-[13px] text-muted-foreground" open={!!stage}>
      <summary className="flex w-fit cursor-pointer list-none items-center gap-1.5 hover:text-foreground [&::-webkit-details-marker]:hidden">
        {stage ? (
          <LoaderCircle className="size-3.5 animate-spin" />
        ) : (
          <Check className="size-3.5" />
        )}
        {stage || "制作过程"}
        <ChevronRight className="size-3.5 transition-transform group-open:rotate-90" />
      </summary>
      {(activities.length > 0 || partial) && (
        <div className="mt-2 ml-1.5 space-y-2 border-l pl-4 leading-relaxed wrap-anywhere">
          {activities.map((v, i) => (
            <p key={i}>{v}</p>
          ))}
          {partial && <Reply text={partial} />}
        </div>
      )}
    </details>
  )
}
