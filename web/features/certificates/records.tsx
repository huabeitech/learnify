"use client"
import { useState } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { DashboardContent } from "@/components/dashboard-content"
import { DataGrid } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { RefreshCw } from "lucide-react"
import {
  LearnerFilters,
  LearnerSection,
  LearnerStatus,
} from "../portal/learner-section"
import { Pager, ReadError } from "@/components/dashboard/list/list-feedback"
import { toast } from "@/components/ui/toast"
import {
  useResource,
  useDashboardPagedList,
  type PageResult,
} from "@/hooks/use-dashboard-paged-list"
import { requestDownload } from "@/api/client"
import { post, states, sourceName, type Issue, type Options } from "./types"
import { Art, Download, pdf, save } from "./art"
const control = "min-w-0 max-w-full rounded-md border bg-background p-2 text-sm"

function Details({
  row,
  admin,
  close,
}: {
  row: Issue
  admin: boolean
  close: (refresh: boolean) => void
}) {
  const [reason, set] = useState("")
  const [revoke, ask] = useState(false)
  const [busy, loading] = useState(false)
  const [error, fail] = useState("")
  async function submit() {
    loading(true)
    try {
      await post("/certificate-issues/" + row.id + "/revoke", { reason })
      close(true)
    } catch (e) {
      fail((e as Error).message)
    } finally {
      loading(false)
    }
  }
  return (
    <ProjectDialog
      open
      title={row.name + " · " + row.status}
      size="xl"
      allowFullscreen
      onOpenChange={(o) => {
        if (!o && !busy) close(false)
      }}
      footer={
        revoke ? (
          <>
            <Button variant="outline" onClick={() => ask(false)}>
              取消
            </Button>
            <Button
              disabled={!reason.trim() || busy}
              variant="destructive"
              onClick={submit}
            >
              确认撤销
            </Button>
          </>
        ) : (
          <>
            {admin && row.status !== "已撤销" && (
              <Button variant="destructive" onClick={() => ask(true)}>
                撤销证书
              </Button>
            )}
            <Button
              variant="outline"
              nativeButton={false}
              render={<Link href={"/verify/" + row.token} target="_blank" />}
            >
              查验证书
            </Button>
            <Download row={row} />
          </>
        )
      }
    >
      {revoke ? (
        <div className="grid gap-3">
          <p>
            将立即撤销 {row.holder} 的证书 {row.number}
            ，原始学习和考试成绩保留。此操作不可撤回。
          </p>
          <Input
            placeholder="填写撤销原因"
            aria-label="撤销原因"
            value={reason}
            maxLength={500}
            onChange={(e) => set(e.target.value)}
          />
          {error && <p role="alert">{error}</p>}
        </div>
      ) : (
        <>
          <Art row={row} />
          <div className="mt-4 grid gap-2 text-sm wrap-anywhere sm:grid-cols-2">
            <p>编号　{row.number}</p>
            <p>
              来源　{sourceName(row.source)} {row.proof.course} {row.proof.exam}
            </p>
            <p>达标日期　{row.achieved}</p>
            <p>颁发日期　{row.date}</p>
            {row.proof.score != null && (
              <p>
                成绩　{row.proof.score} 分（及格线 {row.proof.pass} 分）
              </p>
            )}
            {admin && (
              <>
                <p>颁发人　{row.actor || "系统自动发放"}</p>
                {row.note && <p>说明　{row.note}</p>}
                {row.revokedAt && (
                  <p>
                    撤销　{row.revokedBy} ·{" "}
                    {new Date(row.revokedAt).toLocaleString()} · {row.reason}
                  </p>
                )}
              </>
            )}
          </div>
        </>
      )}
    </ProjectDialog>
  )
}
export function CertificateLink({ source }: { source: string }) {
  const { data } = useResource<PageResult<Issue>>(
    "/my-certificates?source=" + encodeURIComponent(source)
  )
  const row = data?.items[0]
  return row ? (
    <Link
      className="block py-2 text-sm text-primary underline"
      href="/learn/user/certificates"
    >
      查看证书 · {row.name}（{row.status}）
    </Link>
  ) : null
}
export function Records({ mine = false }: { mine?: boolean }) {
  const query = useSearchParams()
  const [fields, set] = useState<Record<string, string>>({})
  const filters: Record<string, string> = {
    ...fields,
    rule: query.get("rule") ?? "",
    certificate: query.get("certificate") ?? "",
  }
  const [selected, show] = useState<Issue>()
  const [busy, loading] = useState(false)
  const options = useResource<Options>(mine ? "" : "/certificates/options")
  const path =
    (mine ? "/my-certificates" : "/certificate-issues") +
    "?" +
    new URLSearchParams(filters)
  const list = useDashboardPagedList<Issue>(path)
  const update = (field: string, value: string) =>
    set({ ...fields, [field]: value })
  async function download(zip: boolean) {
    loading(true)
    try {
      if (zip) {
        const { zipSync } = await import("fflate")
        const files: Record<string, Uint8Array> = {}
        for (const row of list.rows)
          if (!["已撤销", "待核查"].includes(row.status))
            files[row.number + ".pdf"] = await pdf(row)
        if (!Object.keys(files).length) throw Error("本页没有可下载证书")
        save(zipSync(files, { level: 0 }), "证书.zip")
      } else {
        const data = await requestDownload(
          path.replace("/certificate-issues?", "/certificate-export?"),
          60000
        )
        save(new Uint8Array(await data.arrayBuffer()), "发放记录.xlsx")
      }
    } catch (e) {
      toast.add({ title: (e as Error).message, type: "error" })
    } finally {
      loading(false)
    }
  }
  function reset() {
    if (filters.certificate || filters.rule) {
      const url = new URL(location.href)
      url.searchParams.delete("certificate")
      url.searchParams.delete("rule")
      window.history.replaceState(null, "", url)
    }
    set({})
  }
  const detail = selected && (
    <Details
      row={selected}
      admin={!mine}
      close={(refresh) => {
        show(undefined)
        if (refresh) list.reload()
      }}
    />
  )
  if (mine) {
    const filtered = Object.values(filters).some(Boolean)
    return (
      <LearnerSection
        title="我的证书"
        heading="h1"
        filters={
          <div className="flex min-w-0 items-center gap-2 max-md:w-full max-md:flex-wrap max-md:pb-3 max-md:[&_[data-slot=select-trigger]]:max-w-none max-md:[&_[data-slot=select-trigger]]:flex-1 max-md:[&>form]:contents max-md:[&>form>div]:basis-full">
            <LearnerFilters
              searchLabel="搜索证书名称或编号"
              keyword={filters.keyword ?? ""}
              onSearch={(value) => update("keyword", value)}
              filterLabel="证书状态"
              value={filters.status || ""}
              choices={[
                { label: "全部状态", value: "" },
                ...states.map((value) => ({ label: value, value })),
              ]}
              onFilter={(value) => update("status", value)}
            />
            {filtered && (
              <Button variant="ghost" className="max-md:h-11" onClick={reset}>
                重置
              </Button>
            )}
            <Button
              variant="ghost"
              size="icon"
              className="max-md:size-11"
              aria-label="刷新证书"
              title="刷新"
              onClick={list.reload}
            >
              <RefreshCw />
            </Button>
          </div>
        }
      >
        <div className="px-4 py-4 md:px-5">
          {list.error ? (
            <ReadError error={list.error} retry={list.reload} />
          ) : list.loading ? (
            <p
              role="status"
              className="py-10 text-center text-sm text-muted-foreground"
            >
              正在加载证书…
            </p>
          ) : !list.total ? (
            <p className="py-10 text-center text-sm text-muted-foreground">
              {filtered ? "暂无符合条件的证书" : "还没有获得证书"}
            </p>
          ) : (
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {list.rows.map((row) => (
                <article
                  key={row.id}
                  className="flex min-w-0 flex-col rounded-[8px] bg-muted/50 p-3"
                >
                  <button
                    className="relative cursor-zoom-in rounded-sm focus-visible:ring-2 focus-visible:ring-ring"
                    onClick={() => show(row)}
                    aria-label={"放大查看" + row.name}
                  >
                    <Art row={row} small />
                    {row.proof.pages && row.proof.pages.length > 1 && (
                      <span className="absolute right-2 bottom-2 rounded-sm border bg-card px-1.5 py-0.5 text-xs">
                        {row.proof.pages.length} 页
                      </span>
                    )}
                  </button>
                  <div className="mt-3 flex items-start justify-between gap-2 max-[375px]:flex-col">
                    <h2 className="text-[15px] font-medium text-balance wrap-anywhere">
                      {row.name}
                    </h2>
                    <LearnerStatus
                      tone={
                        row.status === "有效"
                          ? "success"
                          : row.status === "已撤销"
                            ? "error"
                            : row.status === "已过期"
                              ? undefined
                              : "warning"
                      }
                    >
                      {row.status}
                    </LearnerStatus>
                  </div>
                  <p className="mt-1.5 text-[13px] wrap-anywhere">
                    {[sourceName(row.source), row.proof.course, row.proof.exam]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                  <p className="mt-1 mb-3 flex flex-wrap gap-x-3 text-xs leading-5 text-muted-foreground">
                    <span>{row.date} 颁发</span>
                    <span>
                      {row.until === "长期有效"
                        ? row.until
                        : "有效期至 " + row.until}
                    </span>
                  </p>
                  <div className="learner-certificate-actions mt-auto flex flex-wrap items-center justify-between gap-1 border-t border-(--list-line) pt-2">
                    <Button
                      variant="link"
                      className="px-0 text-(--learner-accent)"
                      onClick={() => show(row)}
                    >
                      查看证书
                    </Button>
                    <Download row={row} />
                  </div>
                </article>
              ))}
            </div>
          )}
          <div className="mt-3">
            <Pager paging={list} compact />
          </div>
          {detail}
        </div>
      </LearnerSection>
    )
  }
  const search = (
    <div className="flex flex-wrap items-center gap-2">
      <Input
        className="w-52 max-w-full"
        aria-label="搜索证书"
        placeholder={
          filters.rule
            ? "当前规则内搜索"
            : filters.certificate
              ? "当前证书内搜索"
              : "证书名称、编号或姓名"
        }
        value={filters.keyword ?? ""}
        onChange={(e) => update("keyword", e.target.value)}
      />
      <select
        aria-label="证书状态"
        className={control}
        value={filters.status ?? ""}
        onChange={(e) => update("status", e.target.value)}
      >
        <option value="">全部状态</option>
        {states.map((v) => (
          <option key={v}>{v}</option>
        ))}
      </select>

      <select
        aria-label="发放来源"
        className={control}
        value={filters.source ?? ""}
        onChange={(e) => update("source", e.target.value)}
      >
        <option value="">全部来源</option>
        <option value="manual">手动颁发</option>
        {options.data?.sources?.map((o) => (
          <option key={o.id} value={o.id}>
            {o.name}
          </option>
        ))}
      </select>
      <details className="open:w-full">
        <summary className="cursor-pointer text-sm">部门及日期筛选</summary>
        <div className="mt-2 flex flex-wrap gap-2">
          <Input
            aria-label="部门"
            className="w-36"
            placeholder="部门全称"
            value={filters.department ?? ""}
            onChange={(e) => update("department", e.target.value)}
          />
          {Object.entries({
            from: "颁发自",
            to: "颁发至",
            expiry: "到期不晚于",
          }).map(([id, title]) => (
            <label key={id}>
              {title}{" "}
              <input
                className={control}
                type="date"
                value={filters[id] ?? ""}
                onChange={(e) => update(id, e.target.value)}
              />
            </label>
          ))}
        </div>
      </details>
      <Button variant="outline" onClick={reset}>
        重置
      </Button>
      <Button variant="outline" onClick={list.reload}>
        刷新
      </Button>
    </div>
  )
  return (
    <DashboardContent layout="table">
      <DataGrid
        label="发放记录"
        list={list}
        rowKey={(r) => String(r.id)}
        emptyText="暂无符合条件的发放记录"
        filters={search}
        actions={
          <>
            <Button
              variant="outline"
              disabled={!list.total || busy}
              onClick={() => download(true)}
            >
              下载本页 PDF
            </Button>
            <Button
              disabled={!list.total || busy}
              onClick={() => download(false)}
            >
              导出 Excel
            </Button>
          </>
        }
        columns={[
          {
            id: "name",
            header: "证书名称",
            accessorFn: (r) => r.name,
            size: 215,
          },
          {
            id: "user",
            header: "学员",
            accessorFn: (r) => r.holder,
            size: 110,
          },
          {
            id: "department",
            header: "部门",
            accessorFn: (r) => r.department || "—",
            size: 110,
          },
          {
            id: "source",
            header: "来源",
            accessorFn: (r) => sourceName(r.source),
            size: 108,
          },
          {
            id: "date",
            header: "颁发日期",
            accessorFn: (r) => r.date,
            size: 128,
          },
          {
            id: "until",
            header: "有效期至",
            accessorFn: (r) => r.until,
            size: 128,
          },
          {
            id: "status",
            header: "状态",
            accessorFn: (r) => r.status,
            size: 98,
          },
          {
            id: "number",
            header: "证书编号",
            accessorFn: (r) => r.number,
            size: 315,
          },
          dataGridActionsColumn<Issue>(
            (r) => ({
              label: r.name,
              items: [{ label: "查看", onSelect: () => show(r) }],
            }),
            { inline: true }
          ),
        ]}
      />
      {detail}
    </DashboardContent>
  )
}
