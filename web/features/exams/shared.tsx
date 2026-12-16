"use client"

import { useWorkspaceGuard } from "@/hooks/use-workspace-guard"
import { useEffect, useRef, useState } from "react"
import { errorMessage } from "@/api/client"
import type { TreeSelectOption } from "@/components/tree-select"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { toast } from "@/components/ui/toast"
import { QuestionKind, QuestionKindLabels } from "@/src/generated/enums"
import {
  knowledgePointTree,
  type KnowledgePointNode,
} from "./knowledge-point-tree"
import type { KnowledgePoint } from "./api"

export function useAction() {
  const [busy, setBusy] = useState(false)
  const pending = useRef(false)
  return {
    busy,
    async run(
      action: () => Promise<unknown>,
      success?: string,
      onError?: (message: string) => void
    ) {
      if (pending.current) return
      pending.current = true
      setBusy(true)
      try {
        await action()
        if (success) toast.add({ title: success, type: "success" })
      } catch (error) {
        const message = errorMessage(
          error,
          error instanceof Error ? error.message : "操作失败，请重试"
        )
        if (onError) onError(message)
        else toast.add({ title: message, type: "error" })
      } finally {
        pending.current = false
        setBusy(false)
      }
    },
  }
}

export const kindOptions = Object.entries(QuestionKindLabels) as [
  QuestionKind,
  string,
][]

export function KindFilter({
  value,
  onChange,
}: {
  value: string
  onChange: (value: string) => void
}) {
  return (
    <Select
      value={value || "all"}
      onValueChange={(value) => onChange(value === "all" ? "" : (value ?? ""))}
    >
      <SelectTrigger aria-label="筛选题型">
        <SelectValue>
          {kindOptions.find(([kind]) => kind === value)?.[1] ?? "全部题型"}
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        <SelectGroup>
          <SelectItem value="all">全部题型</SelectItem>
          {kindOptions.map(([kind, label]) => (
            <SelectItem key={kind} value={kind}>
              {label}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
    </Select>
  )
}

export function Search({
  value,
  onChange,
  label,
}: {
  value: string
  onChange: (value: string) => void
  label: string
}) {
  return (
    <div className="flex min-w-0 items-center gap-1">
      <Input
        type="search"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        aria-label={label}
        placeholder={label}
      />
      {value && (
        <Button variant="ghost" size="sm" onClick={() => onChange("")}>
          清空
        </Button>
      )}
    </div>
  )
}

export function pointOptions(points: KnowledgePoint[], excluded?: number) {
  function options(nodes: KnowledgePointNode[]): TreeSelectOption[] {
    return nodes.map((point) => ({
      value: String(point.id),
      label: point.name,
      children: point.children ? options(point.children) : undefined,
    }))
  }
  return options(knowledgePointTree(points, excluded))
}

export function useDebouncedValue(value: string, delay = 250) {
  const [result, setResult] = useState(value)
  useEffect(() => {
    const timer = window.setTimeout(() => setResult(value), delay)
    return () => window.clearTimeout(timer)
  }, [value, delay])
  return result
}

export function useUnsavedChanges(dirty: boolean) {
  useWorkspaceGuard(dirty)
  useEffect(() => {
    if (!dirty) return
    function confirmLeave(event: BeforeUnloadEvent) {
      event.preventDefault()
      event.returnValue = ""
    }
    window.addEventListener("beforeunload", confirmLeave)
    return () => window.removeEventListener("beforeunload", confirmLeave)
  }, [dirty])
}
