import { lazy, Suspense, type ComponentProps } from "react"
import { useTheme } from "next-themes"
const ContentEditor = lazy(() =>
  import("@learnify/content-editor").then(({ ContentEditor }) => ({
    default: ContentEditor,
  }))
)

export function CourseTextEditor(props: ComponentProps<typeof ContentEditor>) {
  const { resolvedTheme } = useTheme()
  return (
    <Suspense fallback={<p role="status">正在加载编辑器…</p>}>
      <ContentEditor
        {...props}
        allowPreview={false}
        theme={resolvedTheme === "dark" ? "dark" : "light"}
        className="absolute inset-0"
        height="100%"
      />
    </Suspense>
  )
}
