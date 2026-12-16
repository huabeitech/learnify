"use client"
import { useEffect, useRef, type ReactNode } from "react"
import { OriginalFile } from "./paper-import-original"
import { FileText } from "lucide-react"
import { cn } from "@/lib/utils"
import { requestDownload } from "@/api/client"
import { Button } from "@/components/ui/button"
import { saveFile } from "./api"
import { useAction } from "./shared"
import {
  importUrl,
  type ImportDetail,
  type SourceBlock,
} from "./paper-import-types"

export function ReviewPanelHeader({ children }: { children: ReactNode }) {
  return (
    <header className="flex min-h-14 shrink-0 flex-wrap items-center gap-1 border-b px-3 py-2 md:min-h-16">
      {children}
    </header>
  )
}

export function SourceView({
  initial,
  active,
  highlights,
  visible,
  choose,
}: {
  initial: ImportDetail
  highlights: number[]
  visible: boolean
  active?: SourceBlock
  choose: (b: SourceBlock) => void
}) {
  const material =
    initial.materials.find((m) => m.key === active?.materialKey) ??
    initial.materials[0]
  const { key: materialKey, name, pasted } = material
  const { run, busy } = useAction()
  const blocks = initial.blocks.filter(
    (b) => pasted && b.materialKey === materialKey && b.text
  )
  const url = importUrl + "/" + initial.id + "/source?source=" + materialKey
  const section = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (active && visible)
      section.current
        ?.querySelector(`[data-block="${active.id}"]`)
        ?.scrollIntoView({ block: "center" })
  }, [active, visible])
  return (
    <div className="flex h-full min-h-0 flex-col">
      <ReviewPanelHeader>
        <select
          aria-label="切换导入资料"
          className="h-8 max-w-52 min-w-0 flex-1 truncate rounded-md border bg-background px-2 text-sm"
          value={materialKey}
          onChange={(e) => {
            const block = initial.blocks.find(
              (b) => b.materialKey === e.target.value
            )
            if (block) choose(block)
          }}
        >
          {initial.materials.map((m, i) => (
            <option key={m.key} value={m.key}>
              {i + 1}. {m.name}
            </option>
          ))}
        </select>
        <Button
          className="ml-auto"
          variant="ghost"
          size="sm"
          disabled={busy}
          onClick={() =>
            void run(
              async () => {
                const file = await requestDownload(url, 30_000)
                if (pasted)
                  await navigator.clipboard.writeText(await file.text())
                else saveFile(file, name)
              },
              pasted ? "已复制试卷原文" : undefined
            )
          }
        >
          {pasted ? "复制原文" : "下载原件"}
        </Button>
      </ReviewPanelHeader>
      <div className="flex items-center gap-2 px-5 py-3 text-xs text-muted-foreground">
        <FileText className="size-4" />
        <span className="min-w-0 flex-1 truncate">
          {pasted ? "粘贴文本" : name}
        </span>
        {active?.location}
      </div>
      {!pasted && !active?.unreadable && (
        <OriginalFile
          key={materialKey}
          visible={visible}
          url={url}
          word={/\.docx$/i.test(name)}
          active={active}
        />
      )}
      {!pasted && active?.unreadable && (
        <p className="p-4 text-sm text-muted-foreground">
          无法预览此资料，可下载原件查看。
        </p>
      )}
      {pasted && (
        <div
          ref={section}
          className="min-h-0 grow [scrollbar-width:thin] overflow-auto p-3"
        >
          {blocks.map((b) => (
            <button
              type="button"
              data-block={b.id}
              key={b.id}
              className={cn(
                "block w-full border-l-2 border-transparent px-3 py-2 text-left text-[15px] leading-6 wrap-anywhere whitespace-pre-wrap text-muted-foreground hover:bg-muted",
                (b.id === active?.id || highlights.includes(b.id)) &&
                  "border-[var(--nav-selected-text)] bg-primary/5 text-foreground",
                b.id === active?.id && "font-medium"
              )}
              onClick={() => choose(b)}
            >
              <span className="mr-2 text-xs text-muted-foreground">
                {b.location}
              </span>
              {b.text}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
