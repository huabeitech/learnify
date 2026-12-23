import {
  ArrowLeft,
  ArrowRight,
  ChevronRight,
  CloudCheck,
  LoaderCircle,
  Save,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import {
  courseSteps,
  type CourseStep,
  type EditorIssue,
} from "./course-authoring"

export type Operation = "save" | "publish" | "upload"

export function CourseSteps({
  standalone,
  step,
  disabled,
  onChange,
}: {
  standalone: boolean
  step: CourseStep
  disabled: boolean
  onChange: (step: CourseStep) => void
}) {
  return (
    <nav aria-label="课程编辑步骤">
      <ol className="flex items-center gap-1 md:gap-2">
        {courseSteps.map(({ id, label }, index) => {
          const active = id === step
          return (
            <li key={id} className="flex items-center gap-1 md:gap-2">
              {index > 0 && (
                <ChevronRight
                  aria-hidden
                  className="hidden size-4 text-muted-foreground/60 sm:block"
                />
              )}
              <Button
                variant="ghost"
                aria-current={active ? "step" : undefined}
                disabled={disabled}
                onClick={() => onChange(id)}
                className={cn(
                  "h-11 gap-1.5 px-2 text-muted-foreground sm:gap-2 sm:px-4 md:h-9",
                  active &&
                    "bg-[var(--nav-selected-bg)] font-semibold text-[var(--nav-selected-text)] hover:bg-[var(--nav-selected-bg)] hover:text-[var(--nav-selected-text)]"
                )}
              >
                <span
                  aria-hidden
                  className={cn(
                    "grid size-5 shrink-0 place-items-center rounded-sm bg-muted text-xs max-[370px]:hidden",
                    active && "bg-primary text-primary-foreground"
                  )}
                >
                  {index + 1}
                </span>
                {standalone && id === "chapters" ? "互动课件" : label}
              </Button>
            </li>
          )
        })}
      </ol>
    </nav>
  )
}

export function PublishChecks({
  issues,
  disabled,
  onFix,
}: {
  issues: EditorIssue[]
  disabled: boolean
  onFix: (issue: EditorIssue) => void
}) {
  if (!issues.length) return null
  return (
    <section
      aria-label="发布前检查"
      className="flex max-h-[24dvh] shrink-0 flex-wrap items-baseline gap-x-3 overflow-auto border-b bg-[var(--warning-background)] px-4 py-2 text-sm text-[var(--warning-foreground)] md:px-6"
    >
      <strong className="font-medium">发布前检查 · {issues.length} 项</strong>
      <div className="flex min-w-0 flex-1 basis-52 flex-wrap gap-x-4">
        {issues.map((item) => (
          <button
            key={item.field + (item.key ?? "")}
            type="button"
            disabled={disabled}
            onClick={() => onFix(item)}
            className="inline-flex min-h-8 cursor-pointer items-center text-left underline underline-offset-4 hover:no-underline"
          >
            {item.message}
            <ChevronRight className="size-4 shrink-0" aria-hidden />
          </button>
        ))}
      </div>
    </section>
  )
}

export function CourseEditorBar({
  standalone,
  step,
  operation,
  dirty,
  saved,
  pending,
  listed,
  saveError,
  categoryOnly,
  canPublish,
  publishLabel,
  blocked,
  onSave,
  onNext,
  onBack,
  onPublish,
}: {
  standalone: boolean
  step: CourseStep
  operation: Operation | null
  dirty: boolean
  saved: boolean
  pending: boolean
  listed: boolean
  saveError?: string
  categoryOnly: boolean
  canPublish: boolean
  publishLabel: string
  blocked: boolean
  onSave: () => void
  onNext: () => void
  onBack: () => void
  onPublish: () => void
}) {
  const busy = !!operation
  const preview = step === "preview"
  const saveText = categoryOnly ? "保存分类" : "保存草稿"
  const status =
    operation === "upload"
      ? "正在上传文档…"
      : operation === "save"
        ? "正在保存…"
        : operation === "publish"
          ? "正在发布…"
          : dirty
            ? "有未保存的修改"
            : !saved
              ? "尚未保存"
              : pending
                ? "草稿已保存"
                : preview
                  ? "没有待发布的修改"
                  : "暂无修改"
  return (
    <div className="flex w-full flex-wrap items-center justify-between gap-x-3 gap-y-1 px-3 py-2 md:px-6 md:py-3">
      {saveError ? (
        <p
          role="alert"
          className="max-w-full min-w-0 flex-1 basis-52 break-words text-destructive"
        >
          {saveError}
        </p>
      ) : (
        <div
          role="status"
          className="flex items-center gap-2 text-xs text-muted-foreground md:text-sm"
        >
          {busy ? (
            <LoaderCircle className="size-4 motion-safe:animate-spin" />
          ) : !dirty && saved && pending ? (
            <CloudCheck className="size-4 text-[var(--success)]" />
          ) : null}
          {status}
          {listed && (pending || dirty) && !categoryOnly && (
            <span className="hidden border-l pl-2 lg:inline">
              发布修改前，学员仍看到原内容
            </span>
          )}
        </div>
      )}
      <div
        className={cn(
          "ml-auto flex items-center gap-2 max-md:justify-end [&_button]:h-11 md:[&_button]:h-9 md:[&_button]:px-4",
          preview && "max-md:w-full"
        )}
      >
        {preview && (
          <Button
            variant="ghost"
            className="mr-auto px-1.5"
            disabled={busy}
            onClick={onBack}
          >
            <ArrowLeft className="max-sm:hidden" />
            返回编辑
          </Button>
        )}
        {(!preview || dirty) && (
          <Button
            variant="outline"
            disabled={busy || !dirty}
            onClick={onSave}
            title={saveText + " (⌘ / Ctrl + S)"}
            aria-keyshortcuts="Control+s Meta+s"
          >
            <Save className="max-sm:hidden" />
            {operation === "save" ? "正在保存…" : saveText}
          </Button>
        )}
        {preview ? (
          canPublish && (
            <Button disabled={busy || blocked} onClick={onPublish}>
              {operation === "publish" ? "正在发布…" : publishLabel}
            </Button>
          )
        ) : (
          <Button disabled={busy} onClick={onNext}>
            {step === "profile"
              ? standalone
                ? "查看课件"
                : "编辑章节"
              : "预览课程"}
            <ArrowRight />
          </Button>
        )}
      </div>
    </div>
  )
}
