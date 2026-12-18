"use client"

import { useEffect, useRef, useState } from "react"
import { Download, FileSpreadsheet, UploadCloud } from "lucide-react"
import { request, requestDownload } from "@/api/client"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { ListPagination } from "@/components/list-pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Sheet,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { saveFile, training } from "./api"
import { useAction } from "./shared"

const url = training + "/question-imports"
type RecordRow = {
  expired: boolean
  id: number
  name: string
  status: string
  success: number
  failed: number
  total: number
  error: string
  createdAt: string
}
const active = (row: RecordRow) =>
  row.status === "queued" || row.status === "running"
function outcome(row: RecordRow) {
  if (row.status === "queued") return "等待处理"
  if (row.status === "running") return "处理中"
  if (row.status === "failed") return "处理失败"
  if (!row.failed) return "全部成功"
  return row.success ? "部分成功" : "全部失败"
}
async function download(path: string, name: string) {
  saveFile(await requestDownload(url + path), name)
}

export function QuestionImport({ onClose }: { onClose: () => void }) {
  const [tab, setTab] = useState("upload")
  const [file, setFile] = useState<File>()
  const [error, setError] = useState("")
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(10)
  const input = useRef<HTMLInputElement>(null)
  const key = useRef("")
  const {
    data,
    error: loadError,
    loading,
    reload,
  } = useResource<RecordRow[]>(url)
  const { run, busy } = useAction()
  const pending = data?.some(active) ?? false
  useEffect(() => {
    if (!pending || loading) return
    const timer = window.setTimeout(reload, 2000)
    return () => window.clearTimeout(timer)
  }, [loading, pending, reload])
  function select(file?: File) {
    if (!file || busy) return
    if (!/\.xlsx$/i.test(file.name) || file.size > 10 * 1024 * 1024) {
      setError("请选择 10 MiB 以内的 .xlsx 文件")
      return
    }
    setError("")
    setFile(file)
    key.current = ""
  }
  function submit() {
    if (!file || error) return
    void run(async () => {
      const body = new FormData()
      body.append("file", file)
      key.current ||= crypto.randomUUID()
      body.append("requestKey", key.current)
      await request(url, { method: "POST", body })
      setFile(undefined)
      key.current = ""
      setPage(1)
      setTab("records")
      reload()
    }, "已提交后台导入")
  }
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open && !busy) onClose()
      }}
    >
      <SheetContent className="data-[side=right]:w-full data-[side=right]:sm:max-w-xl">
        <SheetHeader>
          <SheetTitle>批量导入试题</SheetTitle>
        </SheetHeader>
        <Tabs
          value={tab}
          onValueChange={setTab}
          className="min-h-0 flex-1 overflow-y-auto px-4"
        >
          <TabsList>
            <TabsTrigger value="upload">上传试题</TabsTrigger>
            <TabsTrigger value="records">我的导入记录</TabsTrigger>
          </TabsList>
          <TabsContent value="upload" className="flex flex-col gap-4 pt-3">
            <div className="flex items-center justify-between rounded-md border p-3">
              <strong>试题模板</strong>
              <Button
                variant="outline"
                disabled={busy}
                onClick={() =>
                  run(() => download("/template", "试题导入模板.xlsx"))
                }
              >
                <Download data-icon="inline-start" />
                下载模板
              </Button>
            </div>
            <section className="grid gap-2">
              <h3 className="font-medium">试题文件</h3>
              <p className="text-sm text-muted-foreground">
                答案、解析和评分要点均可留空。未设答案的客观题在未启用 AI
                阅卷的考试中作答即得满分，在练习中不计入正确率。
              </p>
              <Input
                ref={input}
                className="hidden"
                type="file"
                accept=".xlsx"
                onChange={(event) => {
                  select(event.target.files?.[0])
                  event.target.value = ""
                }}
              />
              <Button
                variant="outline"
                className="h-auto flex-col border-dashed py-6"
                disabled={busy}
                onClick={() => input.current?.click()}
                onDragOver={(event) => event.preventDefault()}
                onDrop={(event) => {
                  event.preventDefault()
                  select(event.dataTransfer.files[0])
                }}
              >
                {file ? <FileSpreadsheet /> : <UploadCloud />}
                {file ? "点击或拖入文件以替换" : "点击选择或拖入 Excel 文件"}
                <span className="text-xs text-muted-foreground">
                  .xlsx · 最多 500 题 · 最大 10 MiB
                </span>
              </Button>
              {file && (
                <div className="flex items-center justify-between gap-2">
                  <span className="min-w-0 wrap-anywhere">{file.name}</span>
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={busy}
                    onClick={() => {
                      setFile(undefined)
                      setError("")
                      key.current = ""
                    }}
                  >
                    移除
                  </Button>
                </div>
              )}
              {error && (
                <p role="alert" className="text-destructive">
                  {error}
                </p>
              )}
            </section>
          </TabsContent>
          <TabsContent value="records">
            {loadError ? (
              <ReadError error={loadError} retry={reload} />
            ) : data?.length ? (
              <>
                <ul aria-busy={loading} className="divide-y">
                  {data.slice((page - 1) * size, page * size).map((row) => (
                    <li key={row.id} className="grid gap-1 py-3">
                      <div className="flex flex-wrap items-center gap-2">
                        <strong className="wrap-anywhere">{row.name}</strong>
                        <Badge variant="secondary">{outcome(row)}</Badge>
                      </div>
                      <p className="text-muted-foreground">
                        {new Date(row.createdAt).toLocaleString()} · 成功{" "}
                        {row.success} 道 · 失败 {row.failed} 道
                        {active(row) &&
                          row.total > 0 &&
                          ` / 共 ${row.total} 道`}
                      </p>
                      {row.error && <p>{row.error}</p>}
                      {row.status === "failed" &&
                        row.total > row.failed + row.success && (
                          <p>
                            未处理 {row.total - row.failed - row.success} 道
                          </p>
                        )}
                      {row.expired && row.failed > 0 && <p>失败文件已过期</p>}
                      {!row.expired && !active(row) && row.failed > 0 && (
                        <Button
                          variant="outline"
                          size="sm"
                          className="justify-self-start"
                          disabled={busy}
                          onClick={() =>
                            run(() =>
                              download(
                                "/" + row.id + "/report",
                                "失败试题.xlsx"
                              )
                            )
                          }
                        >
                          下载失败数据
                        </Button>
                      )}
                    </li>
                  ))}
                </ul>
                {data.length > 10 && (
                  <ListPagination
                    page={page}
                    total={data.length}
                    pageSize={size}
                    onPageChange={setPage}
                    onPageSizeChange={(value) => {
                      setSize(value)
                      setPage(1)
                    }}
                  />
                )}
              </>
            ) : (
              <p role="status" className="py-4 text-muted-foreground">
                {loading ? "正在加载…" : "暂无导入记录"}
              </p>
            )}
          </TabsContent>
        </Tabs>
        {tab === "upload" && (
          <SheetFooter className="flex-row justify-end">
            <Button variant="outline" onClick={onClose} disabled={busy}>
              取消
            </Button>
            <Button disabled={busy || !file || !!error} onClick={submit}>
              {busy ? "正在提交…" : "提交导入"}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  )
}
