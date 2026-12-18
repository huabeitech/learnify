import { Controller, useWatch, type Control } from "react-hook-form"
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { Field, FieldError, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { ExamRuleType } from "@/src/generated/enums"
import { ExamChoice } from "./steps"
import type { ExamForm } from "./editor"

export function IntegritySettings({
  control,
  disabled,
}: {
  control: Control<ExamForm>
  disabled: boolean
}) {
  const fixed =
    useWatch({ control, name: "rule.ruleType" }) === ExamRuleType.FixedPaper
  const switching = useWatch({ control, name: "integrity.switching" })
  return (
    <Card>
      <CardHeader>
        <CardTitle>防作弊设置</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-4">
        <p className="text-sm text-muted-foreground">
          同一时间仅允许一个窗口作答。换窗口继续时，原窗口将失效。
        </p>
        <div className="flex flex-wrap gap-x-6 gap-y-3">
          {(["shuffleQuestions", "shuffleOptions", "watermark"] as const).map(
            (key) =>
              key === "shuffleQuestions" && !fixed ? null : (
                <Controller
                  key={key}
                  control={control}
                  name={`integrity.${key}`}
                  render={({ field }) => (
                    <FieldLabel>
                      <Checkbox
                        checked={field.value}
                        disabled={disabled}
                        onCheckedChange={field.onChange}
                      />
                      {
                        {
                          shuffleQuestions: "题目乱序",
                          shuffleOptions: "选项乱序",
                          watermark: "试卷水印",
                        }[key]
                      }
                    </FieldLabel>
                  )}
                />
              )
          )}
        </div>
        <p className="text-xs leading-5 text-muted-foreground">
          {fixed && "题目间有引用时请保留题序。"}
          仅打乱题库中允许乱序的单选和多选题。水印包含脱敏姓名和作答编号。
        </p>
        <div className="grid gap-4 border-t pt-4">
          <Controller
            control={control}
            name="integrity.switching"
            render={({ field }) => (
              <FieldLabel>
                <Checkbox
                  disabled={disabled}
                  checked={!!field.value}
                  onCheckedChange={(checked) =>
                    field.onChange(
                      checked ? { seconds: 5, limit: 3, action: "warn" } : null
                    )
                  }
                />
                切屏检测
              </FieldLabel>
            )}
          />
          {switching && (
            <>
              <div className="grid gap-4 sm:grid-cols-2">
                {(["seconds", "limit"] as const).map((key) => (
                  <Controller
                    key={key}
                    name={`integrity.switching.${key}`}
                    control={control}
                    render={({ field, fieldState }) => (
                      <Field data-invalid={fieldState.invalid}>
                        <FieldLabel htmlFor={key}>
                          {key === "seconds"
                            ? "单次离开时长（秒）"
                            : "累计触发次数（次）"}
                        </FieldLabel>
                        <Input
                          id={key}
                          type="number"
                          min={1}
                          max={key === "limit" ? 20 : 300}
                          disabled={disabled}
                          {...field}
                          value={field.value || ""}
                          onChange={(event) =>
                            field.onChange(Number(event.target.value))
                          }
                          aria-invalid={fieldState.invalid}
                          aria-describedby={key + "-message"}
                        />
                        <FieldError id={key + "-message"}>
                          {fieldState.error?.message}
                        </FieldError>
                      </Field>
                    )}
                  />
                ))}
              </div>
              <p className="text-xs leading-5 text-muted-foreground">
                每次离开达到设定时长记 1 次，累计达到指定次数时执行以下操作。
              </p>
              <Controller
                name="integrity.switching.action"
                control={control}
                render={({ field }) => (
                  <div className="grid gap-3 sm:grid-cols-2">
                    <ExamChoice
                      name="action"
                      title="提醒并标记待复核"
                      hint="允许继续作答，交卷后复核。"
                      selected={field.value === "warn"}
                      disabled={disabled}
                      change={() => field.onChange("warn")}
                    />
                    <ExamChoice
                      name="action"
                      title="强制交卷"
                      hint="结束本次作答，只提交已保存的答案。"
                      selected={field.value === "force"}
                      disabled={disabled}
                      change={() => field.onChange("force")}
                    />
                  </div>
                )}
              />
              {switching.action === "force" && (
                <p className="rounded-md bg-(--warning-background) px-3 py-2 text-sm text-(--warning-foreground)">
                  手机锁屏、接听来电也可能计次。触发后直接交卷，占用本次考试机会。
                </p>
              )}
            </>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
