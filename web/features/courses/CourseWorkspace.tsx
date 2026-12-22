import { useRef, useState } from "react"
import { ScormEditor } from "./scorm/ScormEditor"
import { Package, Eye, FileText, Files, PanelLeft, Upload } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Field, FieldLabel, FieldError } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { SplitPanel } from "@/components/split-panel"
import { useIsMobile } from "@/hooks/use-mobile"
import { cn } from "@/lib/utils"
import { LessonKind } from "@/src/generated/enums"
import { AddChapterMenu, CourseOutline } from "./CourseOutline"
import { CourseTextEditor } from "./CourseTextEditor"
import { DocumentEditorPreview, type CourseDocument } from "./course-document"
import type { EditableLesson, EditorIssue } from "./course-authoring"

import { DurationInput } from "./DurationInput"
export function CourseWorkspace({
  defaultSeconds,
  lessons,
  node,
  issues,
  issue,
  busy,
  onSelect,
  onRename,
  onText,
  onScorm,
  scormLimit,
  onUpload,
  onRemove,
  onReorder,
  onEdit,
  onKind,
  onConversion,
  onPreview,
  onWrite,
}: {
  defaultSeconds?: number
  lessons: EditableLesson[]
  node?: EditableLesson
  issues: EditorIssue[]
  issue?: EditorIssue
  busy: boolean
  onSelect: (key: string) => void
  onRename: (key: string) => void
  onScorm: () => void
  scormLimit: number
  onText: () => void
  onUpload: (file: File, replace: boolean) => void
  onRemove: (lesson: EditableLesson) => void
  onReorder: (lessons: EditableLesson[]) => void
  onEdit: (changes: Partial<EditableLesson>) => void
  onKind: (kind: LessonKind) => void
  onConversion: (doc: CourseDocument) => void
  onPreview: () => void
  onWrite: () => void
}) {
  const [open, setOpen] = useState(false)
  const compact = useIsMobile(850)
  const picker = useRef<HTMLInputElement>(null)
  const replacing = useRef(false)
  function pick(replace = false) {
    replacing.current = replace
    picker.current?.click()
  }
  const input = (
    <input
      type="file"
      id="course-pdf-picker"
      hidden
      ref={picker}
      accept=".pdf,.docx,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
      onChange={(e) => {
        const file = e.target.files?.[0]
        if (file) onUpload(file, replacing.current)
        e.target.value = ""
      }}
    />
  )
  function dropZone(replace = false) {
    return {
      onDragOver: (event: React.DragEvent) => event.preventDefault(),
      onDrop: (event: React.DragEvent) => {
        event.preventDefault()
        const file = event.dataTransfer.files[0]
        if (file) onUpload(file, replace)
      },
    }
  }
  if (!node)
    return (
      <div className="flex min-h-0 flex-1 overflow-auto p-5">
        {input}
        <div
          className={cn(
            "m-auto w-full text-center",
            scormLimit ? "max-w-3xl" : "max-w-xl"
          )}
        >
          <h3 className="mb-6 text-xl font-semibold">添加第一章</h3>
          <div
            className={cn(
              "grid gap-3 sm:gap-5",
              scormLimit ? "sm:grid-cols-3" : "sm:grid-cols-2"
            )}
          >
            <Button
              id="course-add-lesson"
              variant="outline"
              onClick={onText}
              className="h-auto flex-col gap-2 px-3 py-6 hover:border-primary hover:bg-[var(--nav-selected-bg)] sm:py-10"
            >
              <FileText className="mb-2 size-7 text-[var(--nav-selected-text)]" />
              <span className="text-base font-semibold">编写图文</span>
              <span className="text-sm font-normal text-muted-foreground">
                直接在编辑器中写作
              </span>
            </Button>
            <Button
              variant="outline"
              onClick={() => pick()}
              {...dropZone()}
              className="h-auto flex-col gap-2 px-3 py-6 hover:border-primary hover:bg-[var(--nav-selected-bg)] sm:py-10"
            >
              <Upload className="mb-2 size-7 text-[var(--nav-selected-text)]" />
              <span className="text-base font-semibold">上传文档</span>
              <span className="text-sm font-normal text-muted-foreground">
                PDF 或 DOCX，最大 10 MiB
              </span>
            </Button>
            {scormLimit > 0 && (
              <Button
                variant="outline"
                onClick={onScorm}
                className="h-auto flex-col gap-2 px-3 py-6 hover:border-primary hover:bg-[var(--nav-selected-bg)] sm:py-10"
              >
                <Package className="mb-2 size-7 text-[var(--nav-selected-text)]" />
                <span className="text-base font-semibold">SCORM 课件</span>
                <span className="text-sm font-normal text-muted-foreground">
                  导入 1.2 或 2004 课件包
                </span>
              </Button>
            )}
          </div>
        </div>
      </div>
    )

  const outline = (
    <CourseOutline
      key={node.key}
      nodes={lessons}
      selected={node.key}
      issues={issues}
      disabled={busy}
      onSelect={(key) => {
        setOpen(false)
        onSelect(key)
      }}
      onRename={(key) => {
        setOpen(false)
        onRename(key)
      }}
      onRemove={(item) => {
        setOpen(false)
        onRemove(item)
      }}
      onScorm={
        scormLimit
          ? () => {
              setOpen(false)
              onScorm()
            }
          : undefined
      }
      onText={() => {
        setOpen(false)
        onText()
      }}
      onDocument={() => {
        setOpen(false)
        pick()
      }}
      onChange={onReorder}
    />
  )
  const current = issue?.key === node.key ? issue : undefined
  const titleError =
    current?.field === "course-lesson-title" ? current.message : undefined
  const bodyError =
    current?.field === "course-lesson-content" ? current.message : undefined
  const pdfError =
    current?.field === "course-pdf-picker" &&
    (!current.conversion || current.conversion === node.convertStatus)
      ? current.message
      : undefined
  const isDocument = node.kind === LessonKind.PDF
  const uploadButton = (
    <Button
      id="course-pdf-upload"
      variant="outline"
      onClick={() => pick(true)}
      className="h-11 md:h-9"
      aria-invalid={!!pdfError}
      aria-describedby={pdfError ? "course-pdf-error" : undefined}
    >
      {node.attachmentId ? "更换文档" : "选择文档"}
    </Button>
  )
  return (
    <>
      {input}
      {compact && (
        <div className="flex items-center gap-1 border-b px-2 py-1">
          <Button
            variant="ghost"
            className="h-11"
            onClick={() => setOpen(true)}
          >
            <PanelLeft />
            目录 · {lessons.length}
          </Button>
          <AddChapterMenu
            showLabel
            disabled={busy}
            onText={onText}
            onScorm={scormLimit ? onScorm : undefined}
            onDocument={() => pick()}
          />
          <Sheet open={open} onOpenChange={setOpen}>
            <SheetContent
              side="left"
              forceOverlay
              className="w-[min(88vw,340px)] gap-0 pb-2 [&_[data-slot=sheet-close]]:size-11"
            >
              <SheetHeader className="sr-only">
                <SheetTitle>课程目录</SheetTitle>
              </SheetHeader>
              {outline}
            </SheetContent>
          </Sheet>
        </div>
      )}
      <SplitPanel
        minWidth={240}
        maxWidthRatio={0.35}
        resizeLabel="调整课程目录宽度"
        left={!compact && outline}
        className="min-h-0 min-w-0 flex-1"
      >
        <section
          key={node.key}
          className="min-h-0 min-w-0 overflow-auto overscroll-contain"
        >
          <div className="flex min-h-full w-full flex-col gap-3 p-3 md:gap-5 md:p-4">
            <div className="flex flex-wrap items-center justify-between gap-1">
              <div
                role="group"
                aria-label="章节类型"
                className="flex gap-1 rounded-md bg-muted p-1"
              >
                {[
                  LessonKind.Text,
                  LessonKind.PDF,
                  ...(scormLimit ? [LessonKind.Scorm] : []),
                ].map((kind) => {
                  const Icon =
                    kind === LessonKind.Scorm
                      ? Package
                      : kind === LessonKind.Text
                        ? FileText
                        : Files
                  return (
                    <Button
                      key={kind}
                      variant="ghost"
                      aria-pressed={kind === node.kind}
                      disabled={busy}
                      onClick={() => onKind(kind)}
                      className={cn(
                        "h-11 px-2 text-muted-foreground md:h-8 md:px-3",
                        kind === node.kind &&
                          "bg-background text-foreground shadow-xs hover:bg-background"
                      )}
                    >
                      <Icon />
                      {kind === LessonKind.Scorm
                        ? "SCORM"
                        : kind === LessonKind.Text
                          ? "图文"
                          : "文档"}
                    </Button>
                  )
                })}
              </div>
              <Button
                variant="ghost"
                className="h-11 px-1 md:h-9"
                onClick={onPreview}
              >
                <Eye />
                预览本章
              </Button>
            </div>
            <div
              className={cn(
                "grid min-w-0 items-start gap-3 md:gap-5",
                node.kind !== LessonKind.Scorm &&
                  defaultSeconds !== undefined &&
                  "md:grid-cols-[minmax(0,1fr)_14rem]"
              )}
            >
              <Field data-invalid={!!titleError || undefined}>
                <FieldLabel htmlFor="course-lesson-title">章节标题</FieldLabel>
                <Input
                  id="course-lesson-title"
                  placeholder="输入章节标题"
                  required
                  maxLength={200}
                  value={node.title}
                  className="h-11 font-medium md:h-10 md:text-base"
                  aria-invalid={!!titleError}
                  aria-describedby={
                    titleError ? "course-lesson-title-error" : undefined
                  }
                  onChange={(e) => onEdit({ title: e.target.value })}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && !e.nativeEvent.isComposing) {
                      e.preventDefault()
                      onWrite()
                    }
                  }}
                />
                <FieldError id="course-lesson-title-error">
                  {titleError}
                </FieldError>
              </Field>
              {node.kind !== LessonKind.Scorm &&
                defaultSeconds !== undefined && (
                  <Field>
                    <div className="flex items-center justify-between gap-2">
                      <FieldLabel htmlFor="chapter-duration">
                        本章学习时长
                      </FieldLabel>
                      {node.requiredSeconds === undefined ? (
                        <span className="text-xs text-muted-foreground">
                          继承课程默认值
                        </span>
                      ) : (
                        <Button
                          type="button"
                          variant="link"
                          className="relative h-5 px-0 text-xs max-md:after:absolute max-md:after:inset-x-0 max-md:after:-inset-y-2"
                          onClick={() => onEdit({ requiredSeconds: undefined })}
                        >
                          恢复默认
                        </Button>
                      )}
                    </div>
                    <DurationInput
                      id="chapter-duration"
                      value={node.requiredSeconds ?? defaultSeconds}
                      onChange={(requiredSeconds) =>
                        onEdit({ requiredSeconds })
                      }
                    />
                  </Field>
                )}
            </div>
            {node.kind === LessonKind.Scorm ? (
              <ScormEditor
                limit={scormLimit}
                node={node}
                onEdit={onEdit}
                issue={pdfError}
              />
            ) : isDocument ? (
              <Field
                className="flex-1"
                data-invalid={!!pdfError || undefined}
                {...dropZone(true)}
              >
                <FieldLabel htmlFor="course-pdf-upload">文档附件</FieldLabel>
                <FieldError id="course-pdf-error">{pdfError}</FieldError>
                {node.attachmentId ? (
                  <DocumentEditorPreview
                    key={node.attachmentId}
                    id={node.attachmentId}
                    name={node.attachmentName ?? "课程文档"}
                    status={node.convertStatus}
                    hint={node.convertHint}
                    error={node.convertError}
                    onResult={onConversion}
                    replaceButton={uploadButton}
                  />
                ) : (
                  <div className="flex flex-col items-center gap-3 rounded-md border border-dashed bg-muted/30 px-3 py-12">
                    <Upload
                      aria-hidden
                      className="size-5 text-muted-foreground"
                    />
                    <span className="text-sm text-muted-foreground">
                      拖入 PDF 或 DOCX，最大 10 MiB
                    </span>
                    {uploadButton}
                  </div>
                )}
              </Field>
            ) : (
              <Field className="flex-1" data-invalid={!!bodyError || undefined}>
                <FieldLabel id="course-body-label">章节正文</FieldLabel>
                <FieldError id="course-body-error">{bodyError}</FieldError>
                <div
                  className="relative min-h-60 flex-1"
                  id="course-lesson-content"
                  role="group"
                  aria-labelledby="course-body-label"
                >
                  <CourseTextEditor
                    disabled={busy}
                    value={node.content}
                    placeholder="在这里编写章节内容…"
                    onChange={(content) => onEdit({ content })}
                    inputAria={{
                      "aria-label": "章节正文",
                      "aria-invalid": !!bodyError || undefined,
                      "aria-describedby": bodyError
                        ? "course-body-error"
                        : undefined,
                    }}
                  />
                </div>
              </Field>
            )}
          </div>
        </section>
      </SplitPanel>
    </>
  )
}
