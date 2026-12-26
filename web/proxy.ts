import { NextResponse, type NextRequest } from "next/server"

// Resolve the upstream at request time so one image works in Compose and on its own.
export function proxy(request: NextRequest) {
  if (/^\/api\/v1\/admin(?:\/|$)/i.test(request.nextUrl.pathname))
    return new NextResponse(null, { status: 404 })
  const target = new URL(
    process.env.LEARNIFY_API_ORIGIN ?? "http://127.0.0.1:8080"
  )
  target.pathname = request.nextUrl.pathname
  target.search = request.nextUrl.search
  return NextResponse.rewrite(target)
}

export const config = {
  matcher:
    "/api/v1/((?!org/training/course-scorm-packages$|org/certificates/background$).*)",
}
