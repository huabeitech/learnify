import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { cn } from "@/lib/utils"

import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu"
import {
  Package,
  Ellipsis,
  Plus,
  FileText,
  Files,
  Search,
  GripVertical,
} from "lucide-react"
import { LessonKind } from "@/src/generated/enums"
import { useEffect, useRef, useState, type DragEvent } from "react"
import { lessonTitle, moveLesson, type DropPosition } from "./course-outline"

import type { EditableLesson, EditorIssue } from "./course-authoring"

type DropTarget = { key: string; position: DropPosition }

export function AddChapterMenu({
  disabled,
  onScorm,
  onText,
  onDocument,
  showLabel = false,
}: {
  disabled: boolean
  onScorm?: () => void
  onText: () => void
  onDocument: () => void
  showLabel?: boolean
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant={showLabel ? "ghost" : "outline"}
            size={showLabel ? "default" : "icon"}
            className={showLabel ? "ml-auto h-11" : "size-11 md:size-9"}
            disabled={disabled}
            aria-label="添加章节"
            title="添加章节"
          />
        }
      >
        <Plus />
        {showLabel && "添加章节"}
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-36">
        <DropdownMenuGroup>
          <DropdownMenuItem className="max-md:min-h-11" onClick={onText}>
            <FileText />
            图文章节
          </DropdownMenuItem>
          <DropdownMenuItem className="max-md:min-h-11" onClick={onDocument}>
            <Files />
            文档章节
          </DropdownMenuItem>
          {onScorm && (
            <DropdownMenuItem className="max-md:min-h-11" onClick={onScorm}>
              <Package />
              SCORM 课件
            </DropdownMenuItem>
          )}
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

export function CourseOutline({
  nodes,
  selected,
  disabled,
  issues,
  onSelect,
  onScorm,
  onText,
  onDocument,
  onRename,
  onRemove,
  onChange,
}: {
  nodes: EditableLesson[]
  selected: string
  disabled: boolean
  issues: EditorIssue[]
  onSelect: (key: string) => void
  onScorm?: () => void
  onText: () => void
  onDocument: () => void
  onRename: (key: string) => void
  onRemove: (node: EditableLesson) => void
  onChange: (nodes: EditableLesson[]) => void
}) {
  const [search, setSearch] = useState("")
  const activeRow = useRef<HTMLLIElement>(null)
  useEffect(() => {
    activeRow.current?.scrollIntoView({ block: "nearest" })
  }, [selected, nodes.length, search])
  const incomplete = new Map(issues.map((item) => [item.key, item.message]))
  const [menuKey, setMenuKey] = useState<string>()
  const [drop, setDrop] = useState<DropTarget>()
  const [dragged, setDragged] = useState<string | null>(null)
  const query = search.trim().toLocaleLowerCase()
  const visible = nodes
    .map((node, index) => ({ node, index }))
    .filter(
      ({ node }) =>
        !query || lessonTitle(node).toLocaleLowerCase().includes(query)
    )
  const canDrag = !disabled && !query

  function choose(key: string) {
    setSearch("")
    onSelect(key)
  }

  function move(source: string, target: DropTarget) {
    const next = moveLesson(nodes, source, target.key, target.position)
    if (next !== nodes) onChange(next)
  }

  function findDrop(
    event: DragEvent<HTMLElement>,
    key: string
  ): DropTarget | undefined {
    if (!canDrag || dragged === null || dragged === key) return
    const bounds = event.currentTarget.getBoundingClientRect()
    return {
      key,
      position:
        event.clientY < bounds.top + bounds.height / 2 ? "before" : "after",
    }
  }

  function clearDrag() {
    setDragged(null)
    setDrop(undefined)
  }

  function dragEvents(key: string) {
    return {
      onDragOver(event: DragEvent<HTMLElement>) {
        const next = findDrop(event, key)
        if (next) {
          event.preventDefault()
          event.dataTransfer.dropEffect = "move"
        }
        setDrop((previous) =>
          previous?.key === next?.key && previous?.position === next?.position
            ? previous
            : next
        )
      },
      onDragLeave(event: DragEvent<HTMLElement>) {
        if (
          !(event.relatedTarget instanceof Node) ||
          !event.currentTarget.contains(event.relatedTarget)
        ) {
          setDrop(undefined)
        }
      },
      onDrop(event: DragEvent<HTMLElement>) {
        const next = findDrop(event, key)
        clearDrag()
        if (!next || dragged === null) return
        event.preventDefault()
        move(dragged, next)
      },
    }
  }
  function menu(node: EditableLesson, index: number) {
    const key = node.key
    return (
      <DropdownMenu
        open={menuKey === key}
        onOpenChange={(open) => setMenuKey(open ? key : undefined)}
      >
        <DropdownMenuTrigger
          render={
            <Button
              size="icon"
              className="size-11 md:size-8"
              variant="ghost"
              disabled={disabled}
              aria-label={`${lessonTitle(node)}的操作`}
            />
          }
        >
          <Ellipsis />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuGroup>
            <DropdownMenuItem onClick={() => onRename(key)}>
              重命名
            </DropdownMenuItem>
            <DropdownMenuItem
              disabled={!index}
              onClick={() =>
                move(key, {
                  key: nodes[index - 1].key,
                  position: "before",
                })
              }
            >
              上移
            </DropdownMenuItem>
            <DropdownMenuItem
              disabled={index === nodes.length - 1}
              onClick={() =>
                move(key, {
                  key: nodes[index + 1].key,
                  position: "after",
                })
              }
            >
              下移
            </DropdownMenuItem>
            <DropdownMenuItem
              variant="destructive"
              onClick={() => onRemove(node)}
            >
              移除
            </DropdownMenuItem>
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    )
  }
  return (
    <section
      aria-label="课程目录"
      className="flex h-full min-h-0 flex-col gap-3 p-3 md:p-4"
    >
      <header className="flex items-center gap-2 pt-1">
        <h3 className="font-semibold">课程目录</h3>
        <span className="text-xs text-muted-foreground">{nodes.length} 节</span>
      </header>
      <div className="flex items-center gap-2">
        <div className="relative min-w-0 flex-1">
          <Search
            aria-hidden
            className="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            type="search"
            className="h-11 pl-8 md:h-9"
            aria-label="搜索章节"
            placeholder="搜索章节"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
        <AddChapterMenu
          disabled={disabled}
          onText={onText}
          onScorm={onScorm}
          onDocument={onDocument}
        />
      </div>
      <div className="-mx-1 min-h-0 overflow-y-auto overscroll-contain px-1 py-1">
        {visible.length ? (
          <ol className="grid gap-1">
            {visible.map(({ node, index }) => {
              const active = selected === node.key
              const placement =
                drop?.key === node.key ? drop.position : undefined
              const Icon =
                node.kind === LessonKind.Scorm
                  ? Package
                  : node.kind === LessonKind.PDF
                    ? Files
                    : FileText
              const title = lessonTitle(node)
              const problem = incomplete.get(node.key)
              return (
                <li
                  key={node.key}
                  ref={active ? activeRow : undefined}
                  {...dragEvents(node.key)}
                  className={cn(
                    "group/row flex min-w-0 items-center rounded-md hover:bg-muted",
                    active &&
                      "bg-[var(--nav-selected-bg)] text-[var(--nav-selected-text)] hover:bg-[var(--nav-selected-bg)]",
                    placement === "before" &&
                      "shadow-[inset_0_2px_var(--color-primary)]",
                    placement === "after" &&
                      "shadow-[inset_0_-2px_var(--color-primary)]"
                  )}
                  onContextMenu={(event) => {
                    if (disabled) return
                    event.preventDefault()
                    setMenuKey(node.key)
                  }}
                >
                  <Button
                    disabled={disabled}
                    variant="ghost"
                    aria-pressed={active}
                    className="h-auto min-h-12 min-w-0 flex-1 justify-start gap-2 px-2 py-2 text-left hover:bg-transparent hover:text-inherit"
                    title={title}
                    draggable={canDrag}
                    onDragStart={(event) => {
                      setDragged(node.key)
                      event.dataTransfer.effectAllowed = "move"
                      event.dataTransfer.setData("text/plain", node.key)
                    }}
                    onDragEnd={clearDrag}
                    onClick={() => choose(node.key)}
                  >
                    <span
                      aria-hidden
                      className="relative w-5 shrink-0 text-xs tabular-nums opacity-75"
                    >
                      <span
                        className={
                          canDrag ? "group-hover/row:opacity-0" : undefined
                        }
                      >
                        {String(index + 1).padStart(2, "0")}
                      </span>
                      {canDrag && (
                        <GripVertical className="absolute inset-0 hidden cursor-grab group-hover/row:block" />
                      )}
                    </span>
                    <span className="grid min-w-0 gap-1">
                      <span className="truncate">{title}</span>
                      <span className="flex items-center gap-1 text-xs font-normal text-muted-foreground">
                        <Icon className="size-3" />
                        {node.kind === LessonKind.Scorm
                          ? "SCORM"
                          : node.kind === LessonKind.PDF
                            ? "文档"
                            : "图文"}
                        {problem && (
                          <span className="truncate" title={problem}>
                            ·{" "}
                            {node.convertStatus === "processing"
                              ? "转换中"
                              : node.convertStatus === "failed"
                                ? "转换失败"
                                : "待补充"}
                          </span>
                        )}
                      </span>
                    </span>
                  </Button>
                  {menu(node, index)}
                </li>
              )
            })}
          </ol>
        ) : (
          <p
            role="status"
            className="py-4 text-center text-sm text-muted-foreground"
          >
            没有匹配的章节
          </p>
        )}
      </div>
    </section>
  )
}
