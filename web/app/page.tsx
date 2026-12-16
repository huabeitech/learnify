import type { Metadata } from "next"
import Image from "next/image"
import Link from "next/link"
import {
  ArrowDown,
  ArrowRight,
  GraduationCap,
  LayoutDashboard,
} from "lucide-react"

import { buttonVariants } from "@/components/ui/button"
import { WebsiteHeader } from "@/features/website/header"
import { platformFeatures } from "@/features/website/platform-features"
import { TrainingScenarios } from "@/features/website/training-scenarios"
import { cn } from "@/lib/utils"

export const metadata: Metadata = {
  title: "青禾学院 · 企业培训与学习平台",
  description:
    "在青禾学院组织入职培训、岗位学习和制度考核。学员学习课程、完成练习与考试，培训负责人维护课程、组织练习与考试、查看作答记录与成绩。",
}

function PlatformFeatures() {
  return (
    <section
      id="features"
      tabIndex={-1}
      aria-labelledby="features-heading"
      className="scroll-mt-16 border-y bg-background lg:scroll-mt-20 xl:scroll-mt-16"
    >
      <h2 id="features-heading" className="sr-only">
        平台功能
      </h2>
      <ul className="grid grid-cols-2 lg:grid-cols-4">
        {platformFeatures.map(({ title, description, href, icon: Icon }) => (
          <li
            key={href}
            className="min-w-0 border-border even:border-l max-lg:nth-[n+3]:border-t lg:not-first:border-l"
          >
            <Link
              href={href}
              className="group block h-full px-4 py-5 -outline-offset-2 hover:bg-muted/60 focus-visible:outline-2 sm:px-6 lg:px-7 xl:px-10"
            >
              <div className="flex items-center gap-2">
                <Icon
                  className="size-5 shrink-0 text-(--nav-selected-text)"
                  strokeWidth={1.6}
                  aria-hidden="true"
                />
                <h3 className="font-semibold">{title}</h3>
                <ArrowRight
                  className="ml-auto size-3.5 shrink-0 text-muted-foreground group-hover:text-foreground"
                  aria-hidden="true"
                />
              </div>
              <p className="mt-2 text-sm leading-6 text-muted-foreground">
                {description}
              </p>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}

const workspaces = [
  {
    href: "/learn",
    name: "学员端",
    description: "继续学习，查看个人记录",
    icon: GraduationCap,
  },
  {
    href: "/dashboard",
    name: "单位管理端",
    description: "管理培训内容、人员与成绩",
    icon: LayoutDashboard,
  },
]

export default function ProductHome() {
  return (
    <div className="min-h-svh bg-muted/35">
      <WebsiteHeader />
      <main className="mx-auto max-w-[78rem] border-x bg-background">
        <section
          aria-labelledby="home-heading"
          className="grid bg-muted/45 lg:min-h-[72svh] lg:grid-cols-2"
        >
          <div className="flex flex-col items-start justify-center px-4 pt-16 pb-8 sm:px-8 sm:pt-20 lg:px-10 lg:py-16">
            <h1
              id="home-heading"
              className="text-4xl leading-tight font-medium tracking-tight sm:text-5xl xl:text-[3.5rem]"
            >
              企业培训，
              <br />
              从课程到<span className="text-(--nav-selected-text)">考核</span>
            </h1>
            <p className="mt-5 max-w-md text-base leading-7 text-pretty text-muted-foreground xl:text-lg">
              <span className="block">
                学员在这里学课程、做练习、参加考试。
              </span>
              <span className="block">
                培训负责人可维护课程、组织练习与考试，查看考核成绩。
              </span>
            </p>
            <div className="mt-7 flex flex-wrap items-center gap-2.5 lg:mt-8">
              <Link
                href="/learn"
                className={cn(
                  buttonVariants({ size: "lg" }),
                  "h-11 gap-2 px-4 xl:h-9"
                )}
              >
                进入学员端
                <ArrowRight data-icon="inline-end" aria-hidden="true" />
              </Link>
              <a
                href="#features"
                className={cn(
                  buttonVariants({ variant: "outline", size: "lg" }),
                  "h-11 gap-2 px-4 xl:h-9"
                )}
              >
                了解平台功能
                <ArrowDown data-icon="inline-end" aria-hidden="true" />
              </a>
            </div>
          </div>
          <div
            className="grid min-w-0 place-items-center px-6 pb-10 sm:pb-14 lg:border-l lg:border-dashed lg:bg-primary/2 lg:px-10 lg:py-14"
            aria-hidden="true"
          >
            <Image
              src="/website/learning-handbook.webp"
              width={1050}
              height={840}
              sizes="(min-width: 1280px) 480px, (min-width: 1024px) 39vw, (min-width: 640px) 384px, (min-width: 400px) 320px, calc(100vw - 50px)"
              preload
              alt=""
              className="h-auto w-full max-w-80 sm:max-w-96 lg:max-w-120"
            />
          </div>
        </section>
        <PlatformFeatures />
        <TrainingScenarios />
      </main>
      <footer
        id="workspaces"
        tabIndex={-1}
        aria-labelledby="workspaces-heading"
        className="scroll-mt-16 border-y bg-background lg:scroll-mt-20 xl:scroll-mt-16"
      >
        <div className="mx-auto grid max-w-[78rem] gap-3 border-x px-4 py-8 sm:px-8 md:grid-cols-[.8fr_1fr_1fr] md:items-center md:gap-6 md:py-10 lg:px-10">
          <h2
            id="workspaces-heading"
            className="text-2xl font-semibold tracking-tight"
          >
            平台入口
          </h2>
          {workspaces.map(({ href, name, description, icon: Icon }) => (
            <Link
              key={href}
              href={href}
              className="group flex min-h-16 items-center gap-3 border-t py-3 hover:bg-muted/50 focus-visible:outline-2 md:border-t-0 md:border-l md:px-5"
            >
              <Icon
                aria-hidden="true"
                className="size-6 shrink-0 text-(--nav-selected-text)"
                strokeWidth={1.6}
              />
              <div className="flex-1">
                <p className="font-semibold">{name}</p>
                <p className="mt-1 text-sm text-muted-foreground">
                  {description}
                </p>
              </div>
              <ArrowRight
                className="size-4 shrink-0 text-muted-foreground group-hover:text-foreground"
                aria-hidden="true"
              />
            </Link>
          ))}
        </div>
      </footer>
    </div>
  )
}
