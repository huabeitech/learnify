import { cn } from "@/lib/utils"

// Keep the same illustration across the portal, independent of list ordering.
const scenes = [
  {
    sky: "#dcece6",
    sun: "#f9bc64",
    far: "#96c9bc",
    near: "#488d80",
    ink: "#195552",
    landscape: (
      <>
        <path d="M0 118 86 54l51 42 94-64 169 99v69H0Z" />
        <path fill="#fff9ee" d="m231 32-43 29 29-8 14 10 12-9 31 8Z" />
      </>
    ),
    foreground: (
      <path d="M0 174q107-52 206-2t194-9v37H0Zm32-11 18-37H40l18-32h-8l18-34 18 34h-8l18 32H86l18 37Zm70 0 12-25h-7l17-32 17 32h-7l12 25Z" />
    ),
  },
  {
    sky: "#dce9fb",
    sun: "#fff5d7",
    far: "#99bde6",
    near: "#5488bd",
    ink: "#223f71",
    landscape: <path d="M0 98q60-18 137 7t137 2 126-8v101H0Z" />,
    foreground: (
      <>
        <path d="M0 190q120-12 190-9t118-32 92-18v69H0Z" />
        <path fill="#fff7e5" d="m295 151 10-82h20l10 82Z" />
        <path fill="#cb6854" d="m300 109 3-21h24l3 21Z" />
        <path d="M298 65h34v6h-34zm4-4V43h26v18zm-5-21 18-15 18 15Z" />
        <path fill="#ffdb89" d="M307 46h16v12h-16Z" />
      </>
    ),
  },
  {
    sky: "#fae7cd",
    sun: "#f8a767",
    far: "#edbb8a",
    near: "#ce7d5f",
    ink: "#803e38",
    landscape: <path d="M0 90q50-30 130 5t120-12 150-15v132H0Z" />,
    foreground: (
      <>
        <path d="M0 195q100-55 202-13t198-27v45H0Z" />
        <path fill="#fff5d9" d="m105 70 158-37-63 92-28-35Z" />
        <path d="m172 90 91-57-79 65-23 20Z" />
        <path
          d="M161 118q-50 55-129 7"
          stroke="currentColor"
          strokeWidth="2"
          fill="none"
          strokeDasharray="6 6"
        />
      </>
    ),
  },
  {
    sky: "#e6e3f6",
    sun: "#fff4cb",
    far: "#b4b0dc",
    near: "#827fbb",
    ink: "#444578",
    landscape: <path d="M0 146 112 75l75 40 102-57 111 71v71H0Z" />,
    foreground: (
      <>
        <path d="M0 159q80-23 203 18t197-37v60H0Z" />
        <path d="M44 165V99a43 43 0 0 1 86 0v66h-12V99a31 31 0 0 0-62 0v66Zm39 0v-44a31 31 0 0 1 62 0v44h-10v-44a21 21 0 0 0-42 0v44Z" />
      </>
    ),
  },
  {
    sky: "#fae2dc",
    sun: "#fff4cb",
    far: "#eda695",
    near: "#cf7776",
    ink: "#783d58",
    landscape: <path d="M0 94q50-20 115 8t119 3 166-12v107H0Z" />,
    foreground: (
      <>
        <path d="M0 154q78-8 174 20t226-25v51H0Z" />
        <path d="M262 112c-13-17-34-32-34-56a44 44 0 0 1 88 0c0 24-21 39-34 56Zm1 6h18l-3 13h-12Z" />
        <path fill="#ffd595" d="M268 112q-44-84 4-100 48 16 4 100Z" />
      </>
    ),
  },
  {
    sky: "#d7eff3",
    sun: "#ffca82",
    far: "#93cfd5",
    near: "#469aaf",
    ink: "#18536c",
    landscape: <path d="M0 112h230l81-49 89 34v103H0Z" />,
    foreground: (
      <>
        <path d="M0 173q58 26 150 4t250 0v23H0Z" />
        <path d="M53 136h126l-21 20H72Z" />
        <path fill="#fffbed" d="M113 32v98H58Z" />
        <path fill="#e47855" d="M119 57v73h49Z" />
      </>
    ),
  },
]

export function DefaultCourseCover({
  id,
  className,
}: {
  id: number
  className?: string
}) {
  const scene = scenes[id % scenes.length]
  return (
    <span
      aria-hidden="true"
      className={cn(
        "relative block aspect-video w-full overflow-hidden rounded-[8px]",
        className
      )}
    >
      <svg
        className="absolute inset-0 size-full"
        viewBox="0 0 400 200"
        preserveAspectRatio="xMidYMid slice"
        fill={scene.ink}
        color={scene.ink}
      >
        <path fill={scene.sky} d="M0 0h400v200H0Z" />
        <circle fill={scene.sun} cx={id % 2 ? 244 : 96} cy="64" r="32" />
        <g fill={scene.far}>{scene.landscape}</g>
        <path fill={scene.near} d="M0 136q75-27 174 2t226-22v84H0Z" />
        {scene.foreground}
        <path
          d="M154 48q7-2 12 5 4-8 12-8m-44 20q5-2 9 3 4-6 9-6"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
        />
      </svg>
    </span>
  )
}
