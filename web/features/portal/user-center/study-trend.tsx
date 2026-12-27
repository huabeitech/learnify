import { useState } from "react"
import { LearnerSection } from "../learner-section"
import { cn } from "@/lib/utils"

export type StudyDay = { day: string; seconds: number }

function duration(seconds: number) {
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor(seconds / 60) % 60
  return (
    [
      hours && hours + " 小时",
      minutes && minutes + " 分钟",
      seconds % 60 && (seconds % 60) + " 秒",
    ]
      .filter(Boolean)
      .join(" ") || "0 分钟"
  )
}

export function StudyTrend({
  days,
  studySeconds,
}: {
  days: StudyDay[]
  studySeconds: number
}) {
  const [range, setRange] = useState(30)
  const [selected, setSelected] = useState<number>()
  const visible = days.slice(-range)
  const total = visible.reduce((sum, d) => sum + d.seconds, 0)
  const peak = Math.max(...visible.map((d) => d.seconds))
  const unit = peak >= 180 ? 60 : 1
  const step = Math.ceil(peak / unit / 3)
  const active = selected === undefined ? undefined : visible[selected]
  return (
    <div id="study-trend" className="scroll-mt-20">
      <LearnerSection
        title="学习趋势"
        actions={
          <div className="flex gap-1" role="group" aria-label="统计范围">
            {[7, 30].map((n) => (
              <button
                key={n}
                type="button"
                className="min-h-[30px] cursor-pointer rounded-md px-2 text-[13px] text-muted-foreground hover:bg-muted aria-pressed:bg-(--learner-tint) aria-pressed:font-medium aria-pressed:text-(--learner-accent) md:min-h-8 md:px-3"
                aria-pressed={range === n}
                onClick={() => {
                  setRange(n)
                  setSelected(undefined)
                }}
              >
                近 {n} 天
              </button>
            ))}
          </div>
        }
      >
        {total ? (
          <div className="p-3 text-xs text-muted-foreground tabular-nums md:px-5 md:py-4">
            <div className="mb-5 flex flex-wrap justify-between gap-2">
              <span>
                {active ? active.day : "近 " + range + " 天"} 学习时长{" "}
                <strong className="font-semibold text-foreground">
                  {active?.seconds === 0
                    ? "暂无记录"
                    : duration(active?.seconds ?? total)}
                </strong>
              </span>
              <span>学习 {visible.filter((d) => d.seconds).length} 天</span>
            </div>
            <div className="relative ml-11 h-32">
              {[0, 1, 2, 3].map((n) => (
                <div
                  key={n}
                  className="absolute inset-x-0 border-t border-dashed"
                  style={{ bottom: (n / 3) * 100 + "%" }}
                >
                  <span className="absolute right-full mr-2 -translate-y-1/2 whitespace-nowrap">
                    {n * step}
                    {n === 3 ? (unit === 60 ? " 分" : " 秒") : ""}
                  </span>
                </div>
              ))}
              <div
                className="absolute inset-0 flex"
                onPointerLeave={(event) => {
                  if (event.pointerType === "mouse") setSelected(undefined)
                }}
              >
                {visible.map(({ day, seconds }, index) => (
                  <div
                    key={day}
                    className={cn(
                      "flex flex-1 items-end justify-center",
                      index === selected && "bg-muted"
                    )}
                    onPointerEnter={() => setSelected(index)}
                    onPointerDown={() => setSelected(index)}
                  >
                    <div
                      className={cn(
                        "w-[60%] max-w-10 rounded-t-sm bg-primary",
                        seconds && "min-h-0.5",
                        selected !== undefined &&
                          index !== selected &&
                          "opacity-60"
                      )}
                      style={{
                        height: (seconds / (step * 3 * unit)) * 100 + "%",
                      }}
                    />
                  </div>
                ))}
                <input
                  type="range"
                  min={0}
                  max={range - 1}
                  value={selected ?? range - 1}
                  aria-label="每日课程学习时长"
                  aria-valuetext={
                    active
                      ? active.day + " " + duration(active.seconds)
                      : "今天 " + duration(visible[range - 1].seconds)
                  }
                  onFocus={() => setSelected(range - 1)}
                  onChange={(e) => setSelected(Number(e.target.value))}
                  onBlur={() => setSelected(undefined)}
                  className="peer sr-only"
                />
                <div className="pointer-events-none absolute inset-0 peer-focus-visible:ring-2 peer-focus-visible:ring-ring" />
              </div>
            </div>
            <div className="mt-2 ml-11 flex justify-between">
              {visible.map(({ day }, i) =>
                i === range - 1 || i % (range === 7 ? 2 : 10) === 0 ? (
                  <span key={day}>{day.slice(5).replace("-", "/")}</span>
                ) : null
              )}
            </div>
          </div>
        ) : (
          <p className="px-3 py-4 text-center text-[13px] text-muted-foreground md:py-5 md:text-sm">
            近 {range} 天暂无每日学习记录
            {studySeconds > 0 && !days.some((day) => day.seconds > 0) && (
              <span className="mt-2 block px-4 text-xs">
                历史时长已计入总时长，后续学习将按天展示。
              </span>
            )}
          </p>
        )}
      </LearnerSection>
    </div>
  )
}
