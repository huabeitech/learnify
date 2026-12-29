import { useResource } from "@/hooks/use-dashboard-paged-list"
import { ScormEditor, ScormPoll } from "./scorm/ScormEditor"
import { MessageDialog } from "@/components/dialog"
import {
  useCallback,
  useEffect,
  useEffectEvent,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react"
import { useForm, useWatch } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { LessonKind, ScormPackageStatus } from "@/src/generated/enums"
import { request, errorMessage } from "@/api/client"
import { useWorkspaceGuard } from "@/hooks/use-workspace-guard"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Empty, EmptyTitle } from "@/components/ui/empty"
import { Badge } from "@/components/ui/badge"
import { toast } from "@/components/ui/toast"
import { useFinalPapers } from "./FinalExamSettings"
import { CourseProfile } from "./CourseProfile"
import { CourseWorkspace } from "./CourseWorkspace"
import {
  CourseSteps,
  CourseEditorBar,
  PublishChecks,
  type Operation,
} from "./CourseEditorBar"
import { CoursePreview, type CoursePreviewData } from "./CoursePreview"
import {
  ConversionWatcher,
  documentsURL,
  type CourseDocument,
} from "./course-document"
import {
  initialIntroductionHtml,
  hasIntroductionText,
} from "./course-introduction"
import {
  courseSchema,
  editable,
  chapterPublishIssues,
  hasContent,
  hasLessonChanges,
  draftBody,
  type CourseStep,
  type EditableLesson,
  type EditorIssue,
} from "./course-authoring"
import {
  courseStatusLabels,
  coursesURL,
  courseDraftURL,
  type CourseStats,
  type CourseCategory,
  type SavedCourseDraft,
} from "./api"

function courseFields(draft?: SavedCourseDraft, categoryId = 0) {
  return {
    finalExamConfig: draft?.finalExamConfig ?? null,
    sequential: draft?.sequential ?? false,
    completionMode: draft?.completionMode ?? ("manual" as const),
    defaultRequiredSeconds: draft?.defaultRequiredSeconds ?? 300,
    title: draft?.title ?? "",
    summary: draft?.summary ?? "",
    categoryId: String(draft?.categoryId ?? categoryId),
    introduction: initialIntroductionHtml(draft),
  }
}

type Confirmation =
  | "publish"
  | {
      title: string
      description: string
      action: string
      accept: () => void
    }

function focusReturnedToDialog() {
  return (
    document.activeElement === document.body ||
    document.activeElement?.matches('[data-slot="dialog-content"]')
  )
}

function useEditorFocus() {
  const [focusRequest, setFocusRequest] = useState<{
    field: EditorIssue["field"]
    selectText?: boolean
  }>()
  useLayoutEffect(() => {
    if (!focusRequest) return
    const { field, selectText } = focusRequest
    const target = document.getElementById(
      field === "course-pdf-picker" ? "course-pdf-upload" : field
    )
    if (!target) return
    let observer: MutationObserver | undefined
    let frame: number
    const cancel = () => {
      cancelAnimationFrame(frame)
      observer?.disconnect()
    }
    function focusInput(input: HTMLElement) {
      const apply = () => {
        input.focus()
        if (selectText && input instanceof HTMLInputElement) input.select()
      }
      apply()
      // Base UI may restore focus to the dialog after the preview unmounts.
      // Retry from the actual mount of the lazy editor, never over new input.
      frame = requestAnimationFrame(() => {
        frame = requestAnimationFrame(() => {
          if (input.isConnected && focusReturnedToDialog()) apply()
        })
      })
    }
    if (field === "course-lesson-content") {
      const mount = () => {
        const input = target.querySelector<HTMLElement>(
          '[contenteditable="true"]'
        )
        if (!input) return
        observer?.disconnect()
        focusInput(input)
      }
      observer = new MutationObserver(mount)
      observer.observe(target, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ["contenteditable"],
      })
      mount()
    } else focusInput(target)
    document.addEventListener("input", cancel, { once: true, capture: true })
    return () => {
      cancel()
      document.removeEventListener("input", cancel, true)
    }
  }, [focusRequest])

  return setFocusRequest
}

function withPackage(
  item: EditableLesson,
  scorm: NonNullable<EditableLesson["scorm"]>
): EditableLesson {
  const generated = !item.title.trim() || item.title === item.scorm?.title
  return {
    ...item,
    scorm,
    title: generated
      ? Array.from(scorm.title).slice(0, 200).join("")
      : item.title,
  }
}

export function CourseEditor({
  firstCourse = false,
  seed,
  categories,
  initialCategoryId = 0,
  initialDraft,
  initialPreview = false,
  stats = { viewCount: 0, learnerCount: 0 },
  onClose,
  onSaved,
}: {
  firstCourse?: boolean
  categories?: CourseCategory[]
  seed?: {
    pkg?: import("./api").ScormPackage
    graded?: boolean
    cover?: File
    summary?: string
  }
  initialCategoryId?: number
  initialPreview?: boolean
  stats?: CourseStats
  initialDraft?: SavedCourseDraft
  onClose: () => void
  onSaved: () => void
}) {
  const { data: scormOptions } = useResource<{
    enabled: boolean
    maxUploadMB: number
  }>("/training/scorm-options")
  const [confirm, setConfirm] = useState<Confirmation>()
  const [closing, setClosing] = useState(false)
  const [operation, setOperation] = useState<Operation | null>(null)
  const [error, setError] = useState<string>()
  const lock = useRef(false)
  const busy = !!operation
  async function run(target: Operation, action: () => Promise<void>) {
    if (lock.current) return
    lock.current = true
    setOperation(target)
    setError(undefined)
    try {
      await action()
    } catch (e) {
      setError(
        errorMessage(
          e,
          target === "upload"
            ? "上传失败，请重试"
            : target === "publish"
              ? "发布失败，请重试"
              : "保存失败，请重试"
        )
      )
    } finally {
      lock.current = false
      setOperation(null)
    }
  }

  const [savedDraft, setSavedDraft] = useState(initialDraft)
  const courseId = savedDraft?.courseId
  const status = savedDraft?.status ?? "draft"
  const firstPublication = status === "draft"
  const publishLabel = firstPublication ? "发布并上架" : "发布修改"
  const standalone = !!seed || !!initialDraft?.standalone
  const [defaults] = useState(() => ({
    ...courseFields(initialDraft, initialCategoryId),
    ...(seed?.pkg
      ? { title: seed.pkg.title, summary: seed.summary || seed.pkg.title }
      : {}),
  }))
  const {
    control,
    setValue,
    reset,
    handleSubmit,
    setError: setFieldError,
    clearErrors,
    formState: { dirtyFields },
  } = useForm({
    resolver: zodResolver(courseSchema),
    defaultValues: defaults,
    shouldFocusError: false,
  })
  const [
    title,
    summary,
    categoryId,
    introduction,
    finalExamConfig,
    sequential,
    completionMode,
    defaultRequiredSeconds,
  ] = useWatch({
    control,
    name: [
      "title",
      "summary",
      "categoryId",
      "introduction",
      "finalExamConfig",
      "sequential",
      "completionMode",
      "defaultRequiredSeconds",
    ],
  })
  const finalPapers = useFinalPapers(finalExamConfig)
  function finalValidation(): EditorIssue | undefined {
    if (!finalExamConfig) return
    if (!finalExamConfig.paperId)
      return { field: "final-paper", message: "请选择结业考核试卷" }
    if (!finalExamConfig.passScore)
      return { field: "passScore", message: "请输入大于 0 的及格分数" }
    if (
      finalPapers.total != null &&
      finalExamConfig.passScore > finalPapers.total
    )
      return {
        field: "passScore",
        message: finalPapers.total
          ? "及格分不能超过满分"
          : "请选择含计分题的试卷",
      }
    if (!finalExamConfig.durationSeconds)
      return { field: "durationSeconds", message: "请填写答题时长" }
  }
  const finalIssue = finalValidation()
  const [cover, setCover] = useState<File | string>(
    seed?.cover ?? initialDraft?.coverUrl ?? ""
  )
  const [lessons, setLessons] = useState(() =>
    seed
      ? [
          {
            key: "only",
            title: seed.pkg?.title || "互动课件",
            kind: LessonKind.Scorm,
            content: "",
            scorm: seed.pkg,
            scormRule: seed.graded ? "passed" : "completed",
          } as EditableLesson,
        ]
      : editable(initialDraft?.lessons ?? [])
  )
  const [selected, setSelected] = useState(() => lessons[0]?.key)
  const node = lessons.find((item) => item.key === selected) ?? lessons[0]
  const nextKey = useRef(0)
  const [issue, setIssue] = useState<EditorIssue>()
  const focus = useEditorFocus()
  const [view, setView] = useState<"profile" | "chapters">(
    initialDraft || (seed && !seed.pkg) ? "chapters" : "profile"
  )
  const [previewOpen, setPreviewOpen] = useState(initialPreview)
  const [readingId, setReadingId] = useState<number>()
  const [previewHeader, setPreviewHeader] = useState<HTMLDivElement | null>(
    null
  )
  const step = previewOpen ? "preview" : view
  const contentChanged = !!(
    dirtyFields.finalExamConfig ||
    dirtyFields.sequential ||
    dirtyFields.completionMode ||
    dirtyFields.defaultRequiredSeconds ||
    dirtyFields.title ||
    dirtyFields.summary ||
    dirtyFields.introduction ||
    cover !== (savedDraft?.coverUrl ?? "") ||
    hasLessonChanges(lessons, savedDraft?.lessons)
  )
  const dirty = contentChanged || !!dirtyFields.categoryId
  const categoryOnly = !!courseId && !!dirtyFields.categoryId && !contentChanged
  const pending = firstPublication || !!savedDraft?.hasChanges
  const canPublish = pending || contentChanged
  useWorkspaceGuard(dirty || busy)
  useEffect(() => {
    if (!dirty && !busy) return
    const guard = (event: BeforeUnloadEvent) => event.preventDefault()
    window.addEventListener("beforeunload", guard)
    return () => window.removeEventListener("beforeunload", guard)
  }, [dirty, busy])

  function changeStep(target: CourseStep, chapterId?: number) {
    setError(undefined)
    setPreviewOpen(target === "preview")
    setReadingId(chapterId)
    if (target !== "preview") setView(target)
  }
  function focusIssue(failure: EditorIssue) {
    setIssue(failure)
    const { field, message, key } = failure
    if (
      field === "final-paper" ||
      field === "passScore" ||
      field === "durationSeconds"
    ) {
      changeStep("profile")
      setError(message)
    } else if (field === "course-title" || field === "course-summary") {
      setFieldError(field === "course-title" ? "title" : "summary", { message })
      changeStep("profile")
    } else {
      if (key) setSelected(key)
      changeStep("chapters")
    }
    focus({ field })
  }

  const updateConversion = useCallback((doc: CourseDocument) => {
    setLessons((items) =>
      items.map((item) =>
        item.attachmentId === doc.id
          ? {
              ...item,
              convertStatus: doc.status,
              convertHint: doc.hint,
              convertError: doc.error,
            }
          : item
      )
    )
  }, [])
  const chapterIssues = useMemo(
    () => chapterPublishIssues(lessons, standalone),
    [lessons, standalone]
  )

  function updateLessons(next: EditableLesson[]) {
    setIssue(undefined)
    setLessons(next)
  }
  function changeNode(changes: Partial<EditableLesson>) {
    if (standalone && changes.scorm) {
      changes.title = changes.scorm.title || "互动课件"
      if (!title) setValue("title", changes.title, { shouldDirty: true })
      if (!summary) setValue("summary", changes.title, { shouldDirty: true })
    }

    setIssue(undefined)
    setLessons((current) =>
      current.map((item) =>
        item.key === node.key
          ? changes.scorm
            ? withPackage(
                { ...item, ...changes, scorm: item.scorm },
                changes.scorm
              )
            : { ...item, ...changes }
          : item
      )
    )
  }
  function rename(key: string) {
    setSelected(key)
    focus({ field: "course-lesson-title", selectText: true })
  }
  function addChapter(doc?: CourseDocument, scorm = false) {
    const key = "new-" + ++nextKey.current
    const item: EditableLesson = {
      key,
      title: "",
      content: "",
      kind: scorm ? LessonKind.Scorm : LessonKind.Text,
      scormRule: scorm ? "completed" : undefined,
    }
    setIssue(undefined)
    setLessons((current) => [
      ...current,
      doc ? { ...item, ...documentFields(doc) } : item,
    ])
    rename(key)
  }
  function documentFields(doc: CourseDocument) {
    return {
      kind: LessonKind.PDF,
      attachmentId: doc.id,
      attachmentName: doc.name,
      convertStatus: doc.status,
      convertHint: doc.hint,
      convertError: doc.error,
      title: Array.from(doc.name.replace(/\.(pdf|docx)$/i, "").trim())
        .slice(0, 200)
        .join(""),
    }
  }
  function upload(file: File, replace: boolean) {
    if (busy) return
    if (
      !file.size ||
      file.size > 10 * 1024 * 1024 ||
      !/\.(pdf|docx)$/i.test(file.name)
    ) {
      setError("请选择非空的 PDF 或 DOCX 文件，大小不超过 10 MiB")
      return
    }
    void run("upload", async () => {
      const body = new FormData()
      body.append("file", file)
      const doc = await request<CourseDocument>(
        documentsURL,
        { method: "POST", body },
        120000
      )
      if (!replace) addChapter(doc)
      else {
        const fields = documentFields(doc)
        changeNode({
          ...fields,
          title: node.title.trim() ? node.title : fields.title,
        })
      }
    })
  }
  function remove(item: EditableLesson) {
    setConfirm({
      title: "移除章节？",
      description:
        "将移除「" +
        (item.title.trim() || "未命名章节") +
        "」及其内容。保存后无法恢复该章节的草稿。",
      action: "移除章节",
      accept: () => {
        setIssue(undefined)
        setLessons((current) =>
          current.filter((lesson) => lesson.key !== item.key)
        )
        if (node === item) {
          const index = lessons.indexOf(item)
          setSelected((lessons[index + 1] ?? lessons[index - 1])?.key)
        }
      },
    })
  }
  function changeKind(kind: LessonKind) {
    if (kind === node.kind) return
    const apply = () =>
      changeNode({
        kind,
        scorm: undefined,
        scormRule: kind === LessonKind.Scorm ? "completed" : undefined,
        requiredSeconds:
          kind === LessonKind.Scorm ? undefined : node.requiredSeconds,
        content: "",
        attachmentId: undefined,
        attachmentName: undefined,
        convertStatus: undefined,
        convertHint: undefined,
        convertError: undefined,
      })
    if (!node.scorm && !node.attachmentId && !hasContent(node)) {
      apply()
      return
    }
    setConfirm({
      title: "更改章节类型？",
      description: "更改后将移除本章原有的内容和附件。",
      action: "更改类型",
      accept: apply,
    })
  }
  async function persist() {
    if (!dirty && savedDraft) return savedDraft
    let saved: SavedCourseDraft
    if (categoryOnly && savedDraft) {
      const updatedAt = await request<string>(
        coursesURL + "/" + courseId + "/category",
        {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            categoryId: Number(categoryId),
            baseUpdatedAt: savedDraft.updatedAt,
          }),
        }
      )
      saved = {
        ...savedDraft,
        updatedAt,
        categoryId: Number(categoryId) || null,
      }
    } else {
      const body = draftBody(
        title.trim(),
        summary.trim(),
        introduction,
        cover,
        savedDraft?.updatedAt,
        lessons,
        {
          standalone,
          sequential,
          completionMode,
          defaultRequiredSeconds,
          finalExamConfig,
        },
        !courseId || dirtyFields.categoryId ? Number(categoryId) : undefined
      )
      saved = await request<SavedCourseDraft>(
        courseId ? courseDraftURL(courseId) : coursesURL,
        {
          method: courseId ? "PUT" : "POST",
          ...(body instanceof FormData
            ? { body }
            : {
                body: JSON.stringify(body),
                headers: { "Content-Type": "application/json" },
              }),
        },
        120000
      )
      setCover(saved.coverUrl)
      setLessons(editable(saved.lessons, lessons))
    }
    reset(courseFields(saved))
    setSavedDraft(saved)
    onSaved()
    return saved
  }

  const resumeWriting = useRef<HTMLElement | null>(null)
  useEffect(() => {
    if (busy || !resumeWriting.current) return
    const source = resumeWriting.current
    resumeWriting.current = null
    const frame = requestAnimationFrame(() => {
      if (source.isConnected && focusReturnedToDialog())
        source.focus({ preventScroll: true })
    })
    return () => cancelAnimationFrame(frame)
  }, [busy])

  function save(exit = false) {
    if (!dirty || busy) return
    setError(undefined)
    const source = document.activeElement
    const submit = () => {
      if (
        !exit &&
        source instanceof HTMLElement &&
        source.matches("input, textarea, [contenteditable]")
      )
        resumeWriting.current = source
      return run("save", async () => {
        await persist()
        if (categoryOnly || exit)
          toast.add({
            title: categoryOnly ? "课程分类已更新" : "草稿已保存",
            type: "success",
          })
        if (exit) onClose()
      })
    }
    if (finalIssue) {
      setClosing(false)
      focusIssue(finalIssue)
      return
    }
    if (categoryOnly) return submit()
    return handleSubmit(
      () => {
        const missingTitle = chapterIssues.find(
          (item) => item.field === "course-lesson-title"
        )
        if (missingTitle) {
          setClosing(false)
          focusIssue(missingTitle)
          return
        }
        return submit()
      },
      (invalid) => {
        setClosing(false)
        focusIssue({
          field: invalid.title ? "course-title" : "course-summary",
          message:
            invalid.title?.message ??
            invalid.summary?.message ??
            "请完善课程资料",
        })
      }
    )()
  }

  const saveShortcut = useEffectEvent(() => {
    if (!confirm && !closing) save()
  })
  useEffect(() => {
    function shortcut(event: KeyboardEvent) {
      if (
        event.defaultPrevented ||
        event.isComposing ||
        event.key.toLowerCase() !== "s" ||
        (!event.metaKey && !event.ctrlKey) ||
        event.altKey
      )
        return
      event.preventDefault()
      if (!event.repeat) saveShortcut()
    }
    window.addEventListener("keydown", shortcut)
    return () => window.removeEventListener("keydown", shortcut)
  }, [])

  const emptyPreview =
    previewOpen &&
    !title.trim() &&
    !summary.trim() &&
    !cover &&
    !lessons.length &&
    !hasIntroductionText(introduction)
  const checks: EditorIssue[] = []
  if (previewOpen) {
    const result = courseSchema.safeParse({
      sequential,
      completionMode,
      defaultRequiredSeconds,
      title,
      summary,
      introduction,
      categoryId,
    })
    for (const problem of result.error?.issues ?? []) {
      checks.push({
        field: problem.path[0] === "title" ? "course-title" : "course-summary",
        message: problem.message,
      })
    }
    if (finalIssue) checks.push(finalIssue)
    checks.push(...chapterIssues)
    if (
      !checks.length &&
      !contentChanged &&
      savedDraft?.publishIssue &&
      savedDraft.lessons.every(
        (item, i) => item.convertStatus === lessons[i].convertStatus
      )
    ) {
      checks.push({
        field: "course-add-lesson",
        message: savedDraft.publishIssue,
      })
    }
  }

  function publish() {
    if (!previewOpen || busy || checks.length || !canPublish) return
    setError(undefined)
    setConfirm("publish")
  }
  function publishConfirmed() {
    return run("publish", async () => {
      const draft = await persist()
      if (contentChanged && draft.publishIssue) {
        setConfirm(undefined)
        setError(draft.publishIssue)
        return
      }
      await request(coursesURL + "/" + draft.courseId + "/publish", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ updatedAt: draft.updatedAt }),
      })
      onSaved()
      toast.add({
        title: firstPublication ? "课程已发布并上架" : "课程修改已发布",
        type: "success",
      })
      onClose()
    })
  }
  // Use a stable ID throughout preview, including when the first save assigns real chapter IDs.
  const preview: CoursePreviewData | undefined = previewOpen
    ? {
        standalone,
        title: title.trim() || "未命名课程",
        summary,
        introduction,
        coverUrl: cover,
        finalExam:
          finalExamConfig && finalPapers.total && !finalIssue
            ? {
                id: "",
                state: "locked",
                attempts: 0,
                totalScore: finalPapers.total,
                passScore: finalExamConfig.passScore,
                maxAttempts: finalExamConfig.maxAttempts,
                durationSeconds: finalExamConfig.durationSeconds,
              }
            : undefined,
        lessons: lessons.map((item, index) => ({
          id: index + 1,
          title: item.title.trim() || "未命名章节",
          kind: item.kind,
          scorm: item.scorm,
          scormRule: item.scormRule,
          content: item.content,
          attachmentId: item.attachmentId ?? null,
          attachmentName: item.attachmentName ?? "",
          convertStatus: item.convertStatus,
          convertError: item.convertError,
        })),
      }
    : undefined

  return (
    <ProjectDialog
      open
      defaultFullscreen
      bodyScrollable={false}
      contentClassName="[&>[data-slot=project-dialog-controls]]:right-2 [&>[data-slot=project-dialog-controls]]:top-1 [&>[data-slot=project-dialog-controls]_button]:size-11 md:[&>[data-slot=project-dialog-controls]]:top-2"
      headerClassName="min-h-15 gap-y-0 border-b px-3 py-1.5 md:px-6 [&>div:first-child]:flex-nowrap [&_h2]:min-w-0"
      bodyClassName="flex min-w-0 flex-col overflow-hidden"
      title={
        <span className="flex min-w-0 items-center gap-2">
          <span className="truncate" title={title}>
            {title.trim() || (courseId ? "编辑课程" : "新建课程")}
          </span>
          {courseId && (
            <Badge variant="secondary">{courseStatusLabels[status]}</Badge>
          )}
        </span>
      }
      headerActions={
        previewOpen ? (
          <div
            className="ml-auto shrink-0 empty:hidden"
            ref={setPreviewHeader}
          />
        ) : undefined
      }
      headerCenter={
        <CourseSteps
          standalone={standalone}
          step={step}
          disabled={busy}
          onChange={changeStep}
        />
      }
      onOpenChange={(open) => {
        if (open || busy || closing || confirm) return
        if (dirty) {
          setError(undefined)
          setClosing(true)
        } else onClose()
      }}
      footer={
        <CourseEditorBar
          standalone={standalone}
          step={step}
          operation={operation}
          dirty={dirty}
          saved={!!courseId}
          pending={pending}
          listed={status === "listed"}
          saveError={
            issue?.message === error && !finalIssue ? undefined : error
          }
          categoryOnly={categoryOnly}
          canPublish={canPublish}
          publishLabel={publishLabel}
          blocked={checks.length > 0}
          onSave={() => save()}
          onNext={() => changeStep(view === "profile" ? "chapters" : "preview")}
          onBack={() => changeStep(view)}
          onPublish={publish}
        />
      }
    >
      {lessons.map((item) =>
        item.scorm &&
        [ScormPackageStatus.Pending, ScormPackageStatus.Processing].includes(
          item.scorm.status
        ) ? (
          <ScormPoll
            key={item.scorm.id + "-" + item.key}
            id={item.scorm.id}
            update={(pkg) =>
              setLessons((old) =>
                old.map((l) =>
                  l.scorm?.id === pkg.id ? withPackage(l, pkg) : l
                )
              )
            }
          />
        ) : null
      )}
      {lessons.map((item) =>
        item.attachmentId && item.convertStatus === "processing" ? (
          <ConversionWatcher
            key={item.key + "-" + item.attachmentId}
            id={item.attachmentId}
            onResult={updateConversion}
          />
        ) : null
      )}
      {emptyPreview ? (
        <Empty>
          <EmptyTitle className="text-lg">暂无课程内容可预览</EmptyTitle>
          <div className="flex flex-wrap justify-center gap-2 [&_button]:h-11 md:[&_button]:h-9">
            <Button
              onClick={() => {
                changeStep("profile")
                focus({ field: "course-title" })
              }}
            >
              填写课程资料
            </Button>
            <Button variant="outline" onClick={() => changeStep("chapters")}>
              添加第一章
            </Button>
          </div>
        </Empty>
      ) : (
        preview && (
          <>
            <PublishChecks issues={checks} disabled={busy} onFix={focusIssue} />
            <CoursePreview
              course={preview}
              stats={stats}
              headerHost={previewHeader}
              initialReadingId={readingId}
              onRead={(id) => {
                setSelected(lessons[id - 1].key)
                setView("chapters")
              }}
            />
          </>
        )
      )}
      <fieldset
        disabled={busy}
        hidden={previewOpen}
        className={
          previewOpen
            ? "hidden"
            : view === "profile"
              ? "workspace-canvas min-h-0 min-w-0 flex-1 overflow-y-auto"
              : "flex min-h-0 min-w-0 flex-1 flex-col bg-background"
        }
      >
        {view === "profile" ? (
          <div className="container mx-auto flex min-h-full flex-col p-3 md:p-4">
            {firstCourse &&
              !standalone &&
              !courseId &&
              !title &&
              !summary &&
              !lessons.length && (
                <Button
                  type="button"
                  className="mb-3 self-start"
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    setValue("title", "新员工入职第一课", { shouldDirty: true })
                    setValue(
                      "summary",
                      "熟悉团队协作方式，完成入职第一天的准备。",
                      { shouldDirty: true }
                    )
                    const key = "new-" + ++nextKey.current
                    setLessons([
                      {
                        key,
                        kind: LessonKind.Text,
                        title: "第一天的协作清单",
                        content:
                          "<p>欢迎加入团队！今天请先完成三件事。</p><ol><li>确认可以登录工作邮箱和团队沟通工具。</li><li>和直属负责人确认第一周的工作目标。</li><li>参加团队例会并记录需要跟进的事项。</li></ol><p>完成后，向负责人同步进展和需要帮助的地方。</p>",
                      },
                    ])
                    setSelected(key)
                  }}
                >
                  使用示例内容
                </Button>
              )}
            <CourseProfile
              standalone={standalone}
              finalPapers={finalPapers}
              finalPaperTitle={savedDraft?.finalPaperTitle}
              control={control}
              clearErrors={clearErrors}
              categories={categories}
              cover={cover}
              setCover={setCover}
              busy={busy}
            />
          </div>
        ) : standalone ? (
          <div className="mx-auto w-full max-w-3xl overflow-auto p-5">
            <h2 className="mb-4 font-semibold">互动课件</h2>
            <ScormEditor
              limit={scormOptions?.maxUploadMB ?? 0}
              node={node}
              onEdit={changeNode}
            />
            <Button className="mt-4" onClick={() => changeStep("profile")}>
              完善课程资料
            </Button>
          </div>
        ) : (
          <CourseWorkspace
            defaultSeconds={
              completionMode === "duration" ? defaultRequiredSeconds : undefined
            }
            lessons={lessons}
            node={node}
            issues={chapterIssues}
            issue={issue}
            busy={busy}
            onSelect={setSelected}
            onRename={rename}
            onText={() => addChapter()}
            scormLimit={scormOptions?.enabled ? scormOptions.maxUploadMB : 0}
            onScorm={() => addChapter(undefined, true)}
            onUpload={upload}
            onRemove={remove}
            onReorder={updateLessons}
            onEdit={changeNode}
            onKind={changeKind}
            onConversion={updateConversion}
            onPreview={() => changeStep("preview", lessons.indexOf(node) + 1)}
            onWrite={() =>
              focus({
                field:
                  node.kind === LessonKind.Text
                    ? "course-lesson-content"
                    : "course-pdf-picker",
              })
            }
          />
        )}
      </fieldset>
      {confirm === "publish" ? (
        <MessageDialog
          title={firstPublication ? "发布并上架课程？" : "发布课程修改？"}
          content={
            firstPublication
              ? "上架后，学员即可在课程库中看到「" + title.trim() + "」。"
              : status === "unlisted"
                ? "课程将保持下架，重新上架后学员才能看到修改。"
                : "所有已加入课程的学员将看到更新后的内容，原有学习记录将保留。"
          }
          confirmText={publishLabel}
          onCancel={() => setConfirm(undefined)}
          onConfirm={publishConfirmed}
          error={error}
          busy={busy}
          loadingText="正在发布…"
        />
      ) : (
        confirm && (
          <MessageDialog
            title={confirm.title}
            content={confirm.description}
            confirmText={confirm.action}
            type="danger"
            onCancel={() => setConfirm(undefined)}
            onConfirm={() => {
              setConfirm(undefined)
              confirm.accept()
            }}
          />
        )
      )}
      {closing && (
        <MessageDialog
          type="warning"
          title="保存修改后退出？"
          content="直接退出会丢失未保存的修改。"
          cancelText="继续编辑"
          confirmText="保存并退出"
          onDiscard={onClose}
          onCancel={() => setClosing(false)}
          busy={busy}
          error={error}
          loadingText="正在保存…"
          onConfirm={() => save(true)}
        />
      )}
    </ProjectDialog>
  )
}
