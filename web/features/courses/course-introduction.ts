import DOMPurify from "dompurify"
import type { CourseDetail } from "./api"

// Only render the formatting controls offered by the introduction editor.
export function cleanIntroductionHtml(html: string) {
  return DOMPurify.sanitize(html, {
    ALLOWED_TAGS: [
      "p",
      "br",
      "strong",
      "b",
      "em",
      "i",
      "u",
      "s",
      "del",
      "blockquote",
      "code",
      "pre",
      "h1",
      "h2",
      "h3",
      "h4",
      "h5",
      "h6",
      "ul",
      "ol",
      "li",
      "a",
      "hr",
      "table",
      "thead",
      "tbody",
      "tr",
      "td",
      "th",
    ],
    ALLOWED_ATTR: ["href", "start", "colspan", "rowspan"],
  })
}

export function initialIntroductionHtml(
  course?: Pick<CourseDetail, "introduction">
) {
  if (course?.introduction) return cleanIntroductionHtml(course.introduction)
  return ""
}

export function hasIntroductionText(html: string) {
  const template = document.createElement("template")
  template.innerHTML = html
  return Boolean(template.content.textContent?.trim())
}
