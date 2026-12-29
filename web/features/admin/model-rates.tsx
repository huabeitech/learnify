"use client"

import { useState } from "react"
import { useForm } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { DataGrid } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { toast } from "@/components/ui/toast"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { admin, write, date } from "./api"
import { col } from "./grid"

const rate = z.number().int().min(1).max(10000000)
const schema = z.object({
  model: z.string().trim().min(1).max(256),
  inputRate: rate,
  outputRate: rate,
})
type Rate = z.infer<typeof schema>
type Row = Rate & { updatedAt: string }
const initial = { model: "", inputRate: 100, outputRate: 100 }
const modelName = (r: Rate) => (r.model === "*" ? "默认费率（*）" : r.model)

export function ModelRates() {
  const [keyword, setKeyword] = useState("")
  const [editing, edit] = useState<Rate>()
  const list = useDashboardPagedList<Row>(
    "model-rates?keyword=" + encodeURIComponent(keyword),
    10,
    admin
  )
  function search(value: string) {
    setKeyword(value.trim())
    list.setPage(1)
    list.reload()
  }
  if (editing)
    return (
      <RateEditor
        value={editing}
        cancel={() => edit(undefined)}
        done={() => {
          edit(undefined)
          if (editing.model) list.reload()
          else search("")
        }}
      />
    )
  return (
    <div className="h-full min-h-[400px]">
      <DataGrid<Row>
        label="模型费率"
        list={list}
        rowKey={(r) => r.model}
        emptyText={keyword ? "没有匹配的模型" : "暂无模型费率"}
        filters={
          <form
            className="flex flex-wrap items-center gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              search(String(new FormData(e.currentTarget).get("keyword") ?? ""))
            }}
            onReset={() => search("")}
          >
            <Input
              key={keyword}
              name="keyword"
              type="search"
              className="w-full sm:w-52"
              aria-label="模型名称"
              placeholder="模型名称"
              defaultValue={keyword}
            />
            <Button type="submit">查询</Button>
            <Button type="reset" variant="outline">
              重置
            </Button>
          </form>
        }
        actions={<Button onClick={() => edit(initial)}>新增费率</Button>}
        columns={[
          col<Row>("model", "模型名称", modelName, 240),
          col<Row>(
            "inputRate",
            "输入积分 / 百万 Token",
            (r) => r.inputRate,
            192
          ),
          col<Row>(
            "outputRate",
            "输出积分 / 百万 Token",
            (r) => r.outputRate,
            192
          ),
          col<Row>("updatedAt", "更新时间", (r) => date(r.updatedAt), 190),
          dataGridActionsColumn<Row>(
            (r) => ({
              label: modelName(r),
              items: [{ label: "编辑", onSelect: () => edit(r) }],
            }),
            { inline: true }
          ),
        ]}
      />
    </div>
  )
}

function RateEditor({
  value,
  done,
  cancel,
}: {
  value: Rate
  done: () => void
  cancel: () => void
}) {
  const {
    register,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<Rate>({ resolver: zodResolver(schema), defaultValues: value })
  const [error, fail] = useState("")
  async function save(v: Rate) {
    if (
      value.model &&
      !window.confirm("确认更新 " + modelName(v) + " 的费率？")
    )
      return
    fail("")
    try {
      await write("model-rates", "POST", { ...v, create: !value.model })
      toast.add({ type: "success", title: "费率已保存" })
      done()
    } catch (e) {
      fail((e as Error).message)
    }
  }
  return (
    <section className="workspace-panel workspace-form">
      <h2 className="font-semibold">{value.model ? "编辑费率" : "新增费率"}</h2>
      <form
        className="grid gap-5 py-4"
        onSubmit={handleSubmit(save, () =>
          fail("请输入模型名称及 1 至 1000 万之间的整数费率")
        )}
      >
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          <label>
            模型名称
            <Input
              required
              maxLength={256}
              readOnly={!!value.model}
              placeholder="与 Agent 配置一致"
              {...register("model")}
            />
          </label>
          <label>
            输入积分 / 百万 Token
            <Input
              required
              min="1"
              max="10000000"
              type="number"
              {...register("inputRate", { valueAsNumber: true })}
            />
          </label>
          <label>
            输出积分 / 百万 Token
            <Input
              required
              min="1"
              max="10000000"
              type="number"
              {...register("outputRate", { valueAsNumber: true })}
            />
          </label>
        </div>
        <p className="text-muted-foreground">
          未单独配置的模型使用默认费率（*）。修改仅对新调用生效。
        </p>
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        <div className="flex gap-2">
          <Button type="submit" disabled={isSubmitting}>
            保存
          </Button>
          <Button type="button" variant="outline" onClick={cancel}>
            取消
          </Button>
        </div>
      </form>
    </section>
  )
}
