"use client"

import { useLayoutEffect, useRef } from "react"
import { useImageViewer } from "@/components/image-viewer"

// HTML comes exclusively from the Go questioncontent/view renderer.
export function QuestionHTML({ html }: { html: string }) {
  const region = useRef<HTMLDivElement>(null)
  const { bindImages, viewer } = useImageViewer()
  useLayoutEffect(() => bindImages(region.current!), [html, bindImages])
  return (
    <>
      <div ref={region} dangerouslySetInnerHTML={{ __html: html }} />
      {viewer}
    </>
  )
}
