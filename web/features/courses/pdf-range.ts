import { pdfjs } from "react-pdf"
import { ApiError, requestFile } from "@/api/client"

export const chunkSize = 256 * 1024
type Chunk = { bytes: Uint8Array; etag: string; total: number }

// Browsers don't consistently cache 206 responses. Keep at most 8 MiB in
// memory and require a fresh authenticated 304 before reusing any bytes.
const cache = new Map<string, Chunk>()

async function read(
  path: string,
  begin: number,
  end: number,
  signal: AbortSignal,
  version?: string
) {
  const range = `bytes=${begin}-${end - 1}`
  const key = path + " " + range
  const cached = cache.get(key)
  const headers = new Headers({ Range: range })
  if (version) headers.set("If-Match", version)
  if (cached) headers.set("If-None-Match", cached.etag)
  const response = await requestFile(
    path,
    { headers, signal, cache: "no-store" },
    120000
  )
  if (
    response.status === 304 &&
    cached &&
    cached.etag === response.headers.get("etag")
  )
    return cached
  const match = /^bytes (\d+)-(\d+)\/(\d+)$/.exec(
    response.headers.get("content-range") ?? ""
  )
  const etag = response.headers.get("etag")
  const total = Number(match?.[3])
  if (
    response.status !== 206 ||
    !etag ||
    (version && etag !== version) ||
    !match ||
    Number(match[1]) !== begin ||
    Number(match[2]) !== Math.min(total, end) - 1
  ) {
    await response.body?.cancel()
    throw new ApiError("文档分段读取失败，请重试", response.status)
  }
  const bytes = new Uint8Array(await response.arrayBuffer())
  if (bytes.length !== Math.min(total, end) - begin)
    throw new Error("Incomplete PDF range")
  const chunk = { bytes, etag, total }
  if (bytes.length <= chunkSize) {
    cache.delete(key)
    cache.set(key, chunk)
    if (cache.size > 32) cache.delete(cache.keys().next().value!)
  }
  return chunk
}

export async function openPDF(
  path: string,
  controller: AbortController,
  fail: (error: unknown) => void
) {
  const { signal } = controller
  const first = await read(path, 0, chunkSize, signal)
  // PDF.js transfers buffers to the worker. Keep the cached originals intact.
  if (first.bytes.length === first.total) return { data: first.bytes.slice() }
  class Transport extends pdfjs.PDFDataRangeTransport {
    override requestDataRange(begin: number, end: number) {
      void read(path, begin, end, signal, first.etag)
        .then(({ bytes }) => {
          if (!signal.aborted) this.onDataRange(begin, bytes.slice())
        })
        .catch(fail)
    }
    override abort() {
      controller.abort()
    }
  }
  return { range: new Transport(first.total, first.bytes.slice(), true) }
}
