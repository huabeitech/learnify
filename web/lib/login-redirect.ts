const localOrigin = "https://learnify.invalid"
const legacyLearnerRoots = ["/courses", "/practice", "/exams", "/user"]

function isWithin(path: string, root: string) {
  return path === root || path.startsWith(`${root}/`)
}

/** Accept only application paths, never external URLs or the login page itself. */
export function resolveLoginRedirect(
  value: string | null | undefined,
  fallback: "/dashboard" | "/learn" = "/dashboard"
) {
  if (
    !value?.startsWith("/") ||
    value.startsWith("//") ||
    /[\\\u0000-\u0020\u007f]/.test(value)
  ) {
    return fallback
  }
  try {
    const url = new URL(value, localOrigin)
    const path = decodeURIComponent(url.pathname)
    if (
      url.origin !== localOrigin ||
      /[\\\u0000-\u0020\u007f]/.test(path) ||
      path.startsWith("//")
    )
      return fallback
    const suffix = url.search + url.hash
    if (path === "/") return "/learn" + suffix
    if (legacyLearnerRoots.some((root) => isWithin(url.pathname, root))) {
      return "/learn" + url.pathname + suffix
    }
    if (
      /^\/verify\/[a-f0-9-]{36}$/.test(url.pathname) ||
      isWithin(url.pathname, "/dashboard") ||
      (isWithin(url.pathname, "/learn") && !isWithin(path, "/learn/login"))
    ) {
      return url.pathname + suffix
    }
    return fallback
  } catch {
    return fallback
  }
}

export function currentPagePath() {
  return (
    window.location.pathname + window.location.search + window.location.hash
  )
}

export function loginHref(returnTo: string) {
  const destination = resolveLoginRedirect(returnTo)
  return `/login?redirect=${encodeURIComponent(destination)}`
}
