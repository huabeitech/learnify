// AI image requests can outlive the default rewrite timeout. Stream only this endpoint.
export async function POST(request: Request) {
  const target = new URL(
    "/api/v1/org/certificates/background",
    process.env.LEARNIFY_API_ORIGIN ?? "http://127.0.0.1:8080"
  )
  const headers = new Headers()
  for (const name of ["authorization", "content-type"]) {
    const value = request.headers.get(name)
    if (value) headers.set(name, value)
  }
  const init: RequestInit & { duplex: "half" } = {
    method: "POST",
    headers,
    body: request.body,
    duplex: "half",
    redirect: "error",
    signal: request.signal,
  }
  const response = await fetch(target, init)
  return new Response(response.body, {
    status: response.status,
    headers: { "Content-Type": "application/json" },
  })
}
