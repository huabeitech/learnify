import { CalendarDays, MoonStar, Sun, Sunrise, Sunset } from "lucide-react"
import { useEffect, useState, type ReactNode } from "react"

function greeting(hour: number) {
  if (hour >= 5 && hour < 11)
    return { label: "早上好", Icon: Sunrise, color: "text-amber-500" }
  if (hour >= 11 && hour < 14)
    return {
      label: "中午好",
      Icon: Sun,
      color: "text-amber-500 fill-amber-200",
    }
  if (hour >= 14 && hour < 18)
    return { label: "下午好", Icon: Sunset, color: "text-orange-500" }
  return {
    label: "晚上好",
    Icon: MoonStar,
    color:
      "text-indigo-500 fill-indigo-200 dark:text-indigo-300 dark:fill-indigo-500",
  }
}

export function HomeWelcome({
  name,
  children,
}: {
  name: string
  children: ReactNode
}) {
  const [now, setNow] = useState(() => new Date())
  useEffect(() => {
    const update = () => setNow(new Date())
    const timer = window.setInterval(update, 60_000)
    document.addEventListener("visibilitychange", update)
    return () => {
      window.clearInterval(timer)
      document.removeEventListener("visibilitychange", update)
    }
  }, [])

  const { label, Icon, color } = greeting(now.getHours())
  return (
    <header className="flex min-h-36 min-w-0 flex-col justify-center rounded-[10px] bg-[#e4f3ff] bg-[linear-gradient(90deg,#e4f3ff_0%,#e4f3ffe6_48%,transparent_95%),url('/portal/coast.webp')] bg-cover bg-[position:68%_36%] px-4 py-3 text-[#142f50] md:min-h-44 md:px-8 dark:bg-[#102648] dark:bg-[linear-gradient(90deg,#102648_0%,#102648de_48%,transparent_95%),url('/portal/coast-night.webp')] dark:text-white">
      <div className="w-fit max-w-[76%] md:max-w-[63%]">
        <h1 className="flex min-w-0 items-center gap-2 text-xl font-semibold md:gap-3 md:text-[26px]">
          <span className="wrap-anywhere">
            {label}，{name}
          </span>
          <Icon
            aria-hidden="true"
            strokeWidth={1.8}
            className={`size-6 shrink-0 md:size-[30px] ${color}`}
          />
        </h1>
        <div className="mt-2 flex flex-wrap items-center gap-x-2 text-xs text-[#3e5878] md:text-sm dark:text-blue-100">
          <CalendarDays aria-hidden="true" className="size-4" />
          {now.getFullYear()} 年 {now.getMonth() + 1} 月 {now.getDate()} 日
          <span>{now.toLocaleDateString("zh-CN", { weekday: "long" })}</span>
        </div>
        {children}
      </div>
    </header>
  )
}
