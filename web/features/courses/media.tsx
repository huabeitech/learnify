import dynamic from "next/dynamic"
import Image from "next/image"
import { useEffect, useState } from "react"
import type { ReadingPosition } from "./api"
import { ApiError, requestDownload, errorMessage } from "@/api/client"
import { BookOpen, Download, UserRound } from "lucide-react"
import { cn } from "@/lib/utils"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import { ReadError } from "@/components/dashboard/list/list-feedback"

import { CoursePDFLoading } from "./CoursePDFLoading"

const CoursePDFReader = dynamic(() => import("./CoursePDFReader"), {
  ssr: false,
  loading: () => <CoursePDFLoading />,
})

function useFile(source?: string | File) {
  const [attempt, setAttempt] = useState(0)
  const [result, setResult] = useState<{
    source: string | File
    url?: string
    missing?: boolean
    error?: string
  }>()
  useEffect(() => {
    if (!source) return
    let active = true,
      url: string | undefined
    const file =
      typeof source === "string"
        ? requestDownload(source, 120000)
        : Promise.resolve(source)
    file
      .then((blob) => {
        if (active) {
          url = URL.createObjectURL(blob)
          setResult({ source, url })
        }
      })
      .catch((e) => {
        if (active)
          setResult({
            source,
            missing: e instanceof ApiError && e.status === 404,
            error: errorMessage(e, "文件加载失败"),
          })
      })
    return () => {
      active = false
      if (url) URL.revokeObjectURL(url)
    }
  }, [source, attempt])
  return {
    ...(result?.source === source ? result : undefined),
    retry: () => {
      setResult(undefined)
      setAttempt((n) => n + 1)
    },
  }
}

export function CourseLearnerAvatar({ source }: { source?: string }) {
  const { url } = useFile(source?.replace(/^\/api\/v1\/org/, ""))
  return (
    <Avatar size="sm" aria-hidden>
      <AvatarImage src={url} alt="" />
      <AvatarFallback>
        <UserRound className="size-4" />
      </AvatarFallback>
    </Avatar>
  )
}

export function CourseCover({
  source,
  small,
  className,
}: {
  source?: string | File
  small?: boolean
  className?: string
}) {
  const { url } = useFile(
    typeof source === "string" ? source.replace(/^\/api\/v1\/org/, "") : source
  )
  return (
    <span
      className={cn(
        small
          ? "grid h-8 w-[54px] shrink-0 place-items-center overflow-hidden rounded-md bg-primary/10 text-primary"
          : "grid aspect-video w-[184px] max-w-full place-items-center overflow-hidden rounded-md bg-primary/10 text-primary",
        className
      )}
    >
      {url ? (
        <Image
          unoptimized
          width={320}
          height={180}
          className="size-full object-cover"
          alt=""
          src={url}
        />
      ) : (
        <BookOpen aria-hidden className="course-cover-placeholder" />
      )}
    </span>
  )
}
export function CoursePDFAttachment({
  source,
  filename,
  editing = false,
  onPosition,
  onLoaded,
  position,
  positionURL,
  attachmentId,
}: {
  source: string
  filename?: string
  editing?: boolean
  onPosition?: (next: ReadingPosition) => void
  onLoaded?: () => void
  position?: ReadingPosition
  positionURL?: string
  attachmentId?: number
}) {
  const { url, error, retry, missing } = useFile(source)
  const name = filename?.replace(/\.docx$/i, ".pdf") || "课程附件.pdf"
  if (missing && positionURL)
    return (
      <div role="alert" className="grid justify-items-center gap-3 p-6">
        <p>课程内容已更新，请刷新目录查看最新章节。</p>
        <Button onClick={() => window.location.reload()}>刷新目录</Button>
      </div>
    )
  if (error) return <ReadError error={error} retry={retry} />
  if (!url) return <CoursePDFLoading />
  const download = (
    <Button
      variant="ghost"
      size="icon"
      className="max-md:size-11"
      aria-label="下载 PDF"
      title="下载 PDF"
      nativeButton={false}
      render={<a href={url} download={name} />}
    >
      <Download aria-hidden />
    </Button>
  )
  const reader = (
    <CoursePDFReader
      key={url}
      onPosition={onPosition}
      onLoaded={onLoaded}
      position={position}
      positionURL={positionURL}
      attachmentId={attachmentId}
      url={url}
      retry={retry}
      download={download}
    />
  )
  if (editing)
    return (
      <div className="relative flex min-h-80 min-w-0 flex-1 flex-col overflow-hidden rounded-md border">
        <div className="absolute inset-0 flex flex-col">{reader}</div>
      </div>
    )
  return reader
}
