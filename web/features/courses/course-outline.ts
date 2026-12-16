import type { LessonKind } from "@/src/generated/enums"

export type OutlineNode = {
  key: string
  title: string
  kind: LessonKind
}

export type DropPosition = "before" | "after"

export function lessonTitle(node: OutlineNode) {
  return node.title.trim() || "未命名章节"
}

export function moveLesson<T extends OutlineNode>(
  nodes: T[],
  sourceKey: string,
  targetKey: string,
  position: DropPosition
): T[] {
  const source = nodes.findIndex((node) => node.key === sourceKey)
  const target = nodes.findIndex((node) => node.key === targetKey)
  if (source < 0 || target < 0 || source === target) return nodes

  const insertion =
    target + (position === "after" ? 1 : 0) - (source < target ? 1 : 0)
  if (insertion === source) return nodes

  const next = [...nodes]
  next.splice(source, 1)
  next.splice(insertion, 0, nodes[source])
  return next
}
