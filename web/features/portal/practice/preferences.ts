export type PracticeMode = "answer" | "study"

export type PracticePreferences = {
  mode?: PracticeMode
  round?: number
  answer?: number
  study?: number
}

export function readPracticePreferences(key: string): PracticePreferences {
  try {
    const value = JSON.parse(localStorage.getItem(key) ?? "{}")
    return {
      mode:
        value?.mode === "answer" || value?.mode === "study"
          ? value.mode
          : undefined,
      round: Number.isSafeInteger(value?.round) ? value.round : undefined,
      answer: Number.isSafeInteger(value?.answer) ? value.answer : undefined,
      study: Number.isSafeInteger(value?.study) ? value.study : undefined,
    }
  } catch {
    return {}
  }
}

export function savePracticePreferences(
  key: string,
  values: PracticePreferences
) {
  try {
    localStorage.setItem(
      key,
      JSON.stringify({ ...readPracticePreferences(key), ...values })
    )
  } catch {
    // Storage can be blocked by the browser.
  }
}

export function practicePreferenceKey(
  accountId: string | undefined,
  practiceId: string | number
) {
  return `learnify.practice.${accountId}.${practiceId}`
}

export function subscribePracticePreferences(callback: () => void) {
  function onStorage(event: StorageEvent) {
    if (event.key === null || event.key.startsWith("learnify.practice."))
      callback()
  }

  window.addEventListener("storage", onStorage)
  return () => window.removeEventListener("storage", onStorage)
}
