"use client"
import {
  notifyLearningChange,
  useLearningRefresh,
} from "../use-learning-refresh"
import { useEffect, useRef, useState } from "react"
import { usePathname, useSearchParams } from "next/navigation"
import { request, errorMessage } from "@/api/client"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { DefaultCourseCover } from "./default-cover"
import { CourseOverview } from "@/features/courses/CourseOverview"
import type { CourseStats, CourseDetail } from "@/features/courses/api"
import { useLearnerPageTitle } from "../use-learner-page-title"
import {
  PortalTaskAccess,
  PortalTaskLoading,
  PortalTaskError,
} from "../task-access"
import { CourseReaderLayout } from "@/features/courses/CourseReaderLayout"
import { CourseReader } from "@/features/courses/CourseReader"
import { PortalAccountMenu } from "../account-menu"

type Props = { path: string; preview: boolean; reading: boolean }
type Detail = CourseDetail &
  CourseStats & {
    courseId?: number
    lastChapterId?: number
    enrollmentId?: number
  }
function Overview({
  data,
  path,
  preview,
  reload,
}: {
  data: Detail
  path: string
  preview: boolean
  reload: () => void
}) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const [viewCount, setViewCount] = useState(data.viewCount)
  const reported = useRef(false)
  useEffect(() => {
    if (reported.current) return
    reported.current = true
    request<number>(path + "/views", { method: "POST" })
      .then(setViewCount)
      .catch(() => {
        // Viewing statistics are best effort. Retrying could double count this visit.
      })
  }, [path])
  const pathname = usePathname()
  const searchParams = useSearchParams()
  const directory =
    searchParams.get("tab") === "directory" ||
    (!searchParams.has("tab") && !!data.finalExam)
  function changeSection(showDirectory: boolean) {
    const params = new URLSearchParams(searchParams)
    params.set("tab", showDirectory ? "directory" : "introduction")
    const href = `${pathname}?${params}`
    if (href !== window.location.pathname + window.location.search)
      window.history.pushState(null, "", href)
  }
  async function start() {
    if (busy) return
    const studyTab = window.open("about:blank", "_blank")
    if (!studyTab) {
      setError("无法打开学习页面，请允许弹出窗口后重试")
      return
    }
    studyTab.opener = null
    setBusy(true)
    setError("")
    try {
      let dest = path
      if (preview) {
        const enrollmentId =
          data.enrollmentId ??
          (await request<number>(path + "/join", { method: "POST" }))
        dest = `/courses/learning/${enrollmentId}`
        if (!data.enrollmentId) {
          notifyLearningChange(path)
          notifyLearningChange("/courses")
          reload()
        }
      }
      studyTab.location.replace(`/learn${dest}?read=1`)
    } catch (e) {
      studyTab.close()
      setError(errorMessage(e, "开始学习失败，请重试"))
    } finally {
      setBusy(false)
    }
  }
  return (
    <CourseOverview
      cover={
        !data.coverUrl ? (
          <DefaultCourseCover
            id={data.courseId ?? Number(path.split("/").at(-1))}
          />
        ) : undefined
      }
      data={data}
      stats={{
        viewCount: Math.max(viewCount, data.viewCount),
        learnerCount: data.learnerCount,
      }}
      directory={directory}
      onDirectoryChange={changeSection}
      onStart={start}
      busy={busy}
      error={error}
    />
  )
}

function Loaded({ path, preview, reading }: Props) {
  const res = useResource<Detail>(path)
  const { reload } = res
  const enrollment = res.data?.enrollmentId
  const studyPath = enrollment ? "/courses/learning/" + enrollment : path
  const exam = res.data?.finalExam
  useLearningRefresh(
    reload,
    reading ? undefined : studyPath,
    exam ? "/exams/" + exam.id : undefined
  )
  useLearnerPageTitle(res.error ? undefined : res.data?.title)
  if (res.error || !res.data) {
    const feedback = res.error ? (
      <PortalTaskError error={res.error} retry={res.reload} />
    ) : (
      <PortalTaskLoading label="课程" />
    )
    return reading ? (
      <CourseReaderLayout
        title={res.data?.title}
        headerAction={<PortalAccountMenu showName />}
      >
        <main
          id="course-content"
          tabIndex={-1}
          className="mx-auto max-w-4xl p-6 outline-none"
        >
          {feedback}
        </main>
      </CourseReaderLayout>
    ) : (
      feedback
    )
  }
  return reading ? (
    <CourseReader
      key={path}
      title={res.data.title}
      initialLessonId={res.data.lastChapterId}
      lessons={res.data.lessons}
      pdfUrl={(id) => `${path}/chapters/${id}/pdf`}
      studyPath={path}
      reload={reload}
      rules={res.data}
      headerAction={<PortalAccountMenu showName />}
    />
  ) : (
    <Overview
      data={res.data}
      path={path}
      preview={preview}
      reload={res.reload}
    />
  )
}
export function LearningPage(props: Props) {
  return (
    <PortalTaskAccess
      path={props.path + (props.reading ? "?read=1" : "")}
      label="课程"
    >
      <Loaded {...props} />
    </PortalTaskAccess>
  )
}
