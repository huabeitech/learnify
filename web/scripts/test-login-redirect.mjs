import assert from "node:assert/strict"
import { resolveLoginRedirect, loginHref } from "../lib/login-redirect.ts"

for (const path of [
  "/",
  "/practice?page=2&keyword=中文#details",
  "/courses/learning/7?read=1",
  "/practice",
  "/user/profile",
  "/user/profile/account?from=portal#password",
  "/exams/123",
  "/learn/exams/123?from=list#details",
  "/dashboard/exams/questions?page=3",
]) {
  assert.equal(
    resolveLoginRedirect(path),
    (path === "/"
      ? "/learn"
      : path.startsWith("/learn/") || path.startsWith("/dashboard/")
        ? ""
        : "/learn") +
      (path === "/" ? "" : new URL(path, "https://learnify.invalid").pathname) +
      new URL(path, "https://learnify.invalid").search +
      new URL(path, "https://learnify.invalid").hash
  )
  assert.equal(resolveLoginRedirect(path, "/learn"), resolveLoginRedirect(path))
  const login = new URL(loginHref(path), "https://learnify.invalid")
  assert.equal(login.pathname, "/login")
  assert.equal(
    resolveLoginRedirect(login.searchParams.get("redirect")),
    resolveLoginRedirect(path)
  )
}
for (const invalid of [
  undefined,
  null,
  "",
  "https://evil.example",
  "//evil.example",
  "/\\evil.example",
  "/%5cevil.example",
  "/%2f%2fevil.example",
  "javascript:alert(1)",
  "/login",
  "/learn/login",
  "/login?redirect=/",
  "/practice/../login",
  "/practice/%2e%2e/login",
  "/api/v1/org/auth/logout",
  "/practice-other",
  "/user-other",
  "/practice\n",
  "/practice/%00",
  "/%zz",
]) {
  assert.equal(resolveLoginRedirect(invalid), "/dashboard", String(invalid))
  assert.equal(
    resolveLoginRedirect(invalid, "/learn"),
    "/learn",
    String(invalid)
  )
}
console.log(
  "Login redirect: valid paths, query/hash round trips, and unsafe targets passed."
)
