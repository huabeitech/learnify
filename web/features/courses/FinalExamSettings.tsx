import { useController, type Control } from "react-hook-form"
import { useEffect, useState } from "react"
import { Switch } from "@/components/ui/switch"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { OptionCombobox } from "@/components/option-combobox"
import { Field, FieldLabel } from "@/components/ui/field"
import { getAllPages } from "@/features/exams/api"
import { errorMessage } from "@/api/client"
import type { CourseFields } from "./course-authoring"
import { coursesURL } from "./api"

type Paper = {
  id: number
  name: string
  versionId: number
  versionNo: number
  count: number
  total: number
  aiTotal: number
}
const defaults = {
  paperId: 0,
  paperVersionId: 0,
  durationSeconds: 3600,
  maxAttempts: 0,
  passScore: 0,
  aiGrading: false,
  shuffleQuestions: false,
  shuffleOptions: false,
}

export function useFinalPapers(cfg: CourseFields["finalExamConfig"]) {
  const [papers, setPapers] = useState<Paper[]>()
  const [error, setError] = useState("")
  const enabled = !!cfg
  useEffect(() => {
    if (!enabled) return
    let active = true
    getAllPages<Paper>(coursesURL + "/final-papers")
      .then((rows) => {
        if (active) {
          setPapers(rows)
          setError("")
        }
      })
      .catch((err) => {
        if (active) setError(errorMessage(err, "试卷读取失败"))
      })
    return () => {
      active = false
    }
  }, [enabled])
  const paper = papers?.find((x) => x.versionId === cfg?.paperVersionId)
  const total = cfg?.aiGrading ? paper?.aiTotal : paper?.total
  return { papers, error, paper, total, enabled }
}
export type FinalPapers = ReturnType<typeof useFinalPapers>

export function FinalExamSettings({
  standalone,
  control,
  savedTitle,
  optionsData,
}: {
  standalone: boolean
  control: Control<CourseFields>
  optionsData: FinalPapers
  savedTitle?: string
}) {
  const {
    field: { value: cfg, onChange },
  } = useController({ control, name: "finalExamConfig" })
  const { papers, error, paper, total, enabled } = optionsData
  const options = (papers ?? []).map((x) => ({
    value: String(x.versionId),
    label: x.name + "（第 " + x.versionNo + " 版）",
  }))
  if (cfg?.paperVersionId && !paper && savedTitle)
    options.unshift({
      value: String(cfg.paperVersionId),
      label: savedTitle + "（已选版本）",
    })
  function update(patch: Partial<typeof defaults>) {
    onChange({ ...cfg, ...patch })
  }
  return (
    <section className="grid gap-4 border-y py-4 text-sm">
      <div className="flex items-start justify-between gap-4">
        <div className="grid gap-1">
          <label className="font-medium" htmlFor="course-final">
            结业考核
          </label>
          <p className="text-xs leading-5 text-muted-foreground">
            {standalone ? "达到课件完成条件" : "学完全部章节"}
            {enabled ? "后解锁考核，通过后完成课程。" : "即可完成课程。"}
          </p>
        </div>
        <Switch
          id="course-final"
          checked={enabled}
          onCheckedChange={(on) => onChange(on ? defaults : null)}
        />
      </div>
      {cfg && (
        <>
          <div className="grid items-start gap-4 sm:grid-cols-3 lg:grid-cols-[minmax(0,2.5fr)_1fr_1fr_1fr]">
            <Field className="min-w-0 sm:col-span-3 lg:col-span-1">
              <FieldLabel htmlFor="final-paper">考核试卷</FieldLabel>
              <OptionCombobox
                id="final-paper"
                options={options}
                value={String(cfg.paperVersionId || "")}
                placeholder={
                  !papers
                    ? "正在加载试卷…"
                    : papers.length
                      ? "选择已发布试卷"
                      : "暂无已发布试卷"
                }
                searchPlaceholder="搜索试卷"
                onChange={(v) => {
                  const x = papers?.find((t) => t.versionId === Number(v))
                  if (x)
                    update({
                      paperId: x.id,
                      paperVersionId: x.versionId,
                      passScore: Math.ceil(
                        (cfg.aiGrading ? x.aiTotal : x.total) * 0.6
                      ),
                    })
                }}
              />
              {error ? (
                <span role="alert" className="text-xs text-destructive">
                  {error}
                </span>
              ) : (
                paper && (
                  <span className="text-xs text-muted-foreground">
                    共 {paper.count} 道题 · 满分 {total} 分
                  </span>
                )
              )}
            </Field>
            {(
              [
                ["及格分数", "passScore", 1],
                ["答题时长（分钟）", "durationSeconds", 60],
                ["考试次数", "maxAttempts", 1],
              ] as const
            ).map(([label, key, scale]) => (
              <Field key={key}>
                <FieldLabel htmlFor={key}>{label}</FieldLabel>
                <Input
                  id={key}
                  type="number"
                  min={1}
                  step={1}
                  max={key === "passScore" ? total : undefined}
                  placeholder={key === "maxAttempts" ? "不限次" : "请输入"}
                  value={cfg[key] / scale || ""}
                  onChange={(e) =>
                    update({
                      [key]:
                        Math.max(0, Math.floor(Number(e.target.value))) * scale,
                    })
                  }
                />
                {key === "passScore" &&
                  total != null &&
                  (cfg.passScore > total || !total) && (
                    <span role="alert" className="text-xs text-destructive">
                      {total ? "及格分不能超过满分" : "请选用含计分题的试卷"}
                    </span>
                  )}
              </Field>
            ))}
          </div>
          <div className="flex flex-wrap gap-x-6 gap-y-3">
            {(
              [
                ["aiGrading", "AI 阅卷"],
                ["shuffleQuestions", "题目乱序"],
                ["shuffleOptions", "选项乱序"],
              ] as const
            ).map(([key, label]) => (
              <label
                key={key}
                className="flex cursor-pointer items-center gap-2 max-md:min-h-11"
              >
                <Checkbox
                  checked={cfg[key]}
                  onCheckedChange={(v) => update({ [key]: v })}
                />
                {label}
              </label>
            ))}
          </div>
        </>
      )}
    </section>
  )
}
