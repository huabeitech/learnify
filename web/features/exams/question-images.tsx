"use client"

import { createContext, useCallback, useContext } from "react"

// Only the owning edit/review response can provide original PNGs. The document
// keeps its opaque references and never persists a preview URL.
export const QuestionImages = createContext<Record<string, string> | undefined>(
  undefined
)

export function useQuestionImage() {
  const images = useContext(QuestionImages)
  return useCallback((id: string) => images?.[id], [images])
}
