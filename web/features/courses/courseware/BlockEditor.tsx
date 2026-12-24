import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import type { Block, Choice } from "./data"

function field(label: string, value: string, change: (text: string) => void) {
  return (
    <label className="grid gap-1">
      {label}
      <Textarea value={value} onChange={(e) => change(e.target.value)} />
    </label>
  )
}
function replace<T>(list: T[], index: number, value: T) {
  return list.map((item, i) => (i === index ? value : item))
}

function QuestionEditor({
  question,
  change,
}: {
  question: Choice
  change: (q: Choice) => void
}) {
  return (
    <>
      {question.speaker !== undefined &&
        field("对话角色", question.speaker, (speaker) =>
          change({ ...question, speaker })
        )}
      {field("问题", question.question, (value) =>
        change({ ...question, question: value })
      )}
      {question.options.map((option, i) => {
        const update = (values: Partial<typeof option>) =>
          change({
            ...question,
            options: replace(question.options, i, { ...option, ...values }),
          })
        return (
          <div key={i} className="grid gap-2 border-l-2 pl-3">
            {field(
              `选项 ${i + 1}${option.correct ? "（正确）" : ""}`,
              option.text,
              (text) => update({ text })
            )}
            {option.response !== undefined &&
              field("角色回应", option.response, (response) =>
                update({ response })
              )}
            {field("选择反馈", option.feedback, (feedback) =>
              update({ feedback })
            )}
            {option.followUp && (
              <QuestionEditor
                question={option.followUp}
                change={(followUp) => update({ followUp })}
              />
            )}
          </div>
        )
      })}
    </>
  )
}

export function BlockEditor({
  block,
  change,
}: {
  block: Block
  change: (b: Block) => void
}) {
  const table = block.table
  const range = block.range
  return (
    <div className="grid gap-3 rounded-md border p-3">
      {block.text !== undefined &&
        field("正文", block.text, (text) => change({ ...block, text }))}
      {block.note !== undefined &&
        field("要点", block.note, (note) => change({ ...block, note }))}
      {range && (
        <>
          {field("数值问题", range.question, (question) =>
            change({ ...block, range: { ...range, question } })
          )}
          <div className="flex flex-wrap gap-2">
            {(["min", "max", "target"] as const).map((k) => (
              <label key={k} className="min-w-20 flex-1">
                {{ min: "最小值", max: "最大值", target: "目标值" }[k]}
                <Input
                  type="number"
                  value={range[k]}
                  onChange={(e) =>
                    change({
                      ...block,
                      range: { ...range, [k]: Number(e.target.value) },
                    })
                  }
                />
              </label>
            ))}
          </div>
          {field("单位", range.unit, (unit) =>
            change({ ...block, range: { ...range, unit } })
          )}
          {field("数值反馈", range.feedback, (feedback) =>
            change({ ...block, range: { ...range, feedback } })
          )}
        </>
      )}
      {block.choice && (
        <QuestionEditor
          question={block.choice}
          change={(choice) => change({ ...block, choice })}
        />
      )}
      {(["steps", "order", "cards"] as const).map((key) => {
        const list = block[key]
        return list?.map((item, i) => {
          const update = (v: Partial<typeof item>) =>
            change({ ...block, [key]: replace(list, i, { ...item, ...v }) })
          return (
            <div className="grid gap-2" key={i}>
              {field(
                (key === "cards" ? "卡片" : "步骤") + " " + (i + 1),
                item.title,
                (title) => update({ title })
              )}
              {field("说明", item.body, (body) => update({ body }))}
            </div>
          )
        })
      })}
      {block.match?.map((pair, i) => {
        const update = (v: Partial<typeof pair>) =>
          change({
            ...block,
            match: replace(block.match!, i, { ...pair, ...v }),
          })
        return (
          <div key={i} className="grid gap-2">
            {field("配对项", pair.term, (term) => update({ term }))}
            {field("对应含义", pair.meaning, (meaning) => update({ meaning }))}
            {field("反馈", pair.feedback, (feedback) => update({ feedback }))}
          </div>
        )
      })}
      {table &&
        table.headers.map((header, col) => (
          <div key={col} className="grid gap-2">
            {field("列名", header, (v) =>
              change({
                ...block,
                table: { ...table, headers: replace(table.headers, col, v) },
              })
            )}
            {table.rows.map((row, i) => (
              <div key={i}>
                {field("第 " + (i + 1) + " 行", row[col], (value) =>
                  change({
                    ...block,
                    table: {
                      ...table,
                      rows: replace(table.rows, i, replace(row, col, value)),
                    },
                  })
                )}
              </div>
            ))}
          </div>
        ))}
    </div>
  )
}
