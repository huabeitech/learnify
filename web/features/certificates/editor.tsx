"use client"
import { useMemo, useState, useRef, useEffect, type KeyboardEvent } from "react"
import { useForm, useWatch } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ChevronLeft,
  Check,
  Undo2,
  Redo2,
  LayoutGrid,
  Type,
  Braces,
  ImagePlus,
  Wallpaper,
  Layers,
  Settings2,
  Eye,
  EyeOff,
  Lock,
  Unlock,
  Plus,
  Minus,
  Copy,
  Trash2,
  Sparkles,
  ArrowLeft,
  ArrowRight,
  X,
  SlidersHorizontal,
  ScanQrCode,
} from "lucide-react"
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog"
import { ProjectDialog } from "@/components/project-dialog"
import { useAccount } from "@/components/account-provider"
import { request, errorMessage } from "@/api/client"
import { Art, Download, PageArt } from "./art"
import { post, variables, type Certificate, type Options } from "./types"
import { sampleIssue } from "./sample"
import {
  template,
  themes,
  rotate,
  textItem,
  type Sheet,
  type Item,
  type Theme,
} from "./layout"
import { Properties } from "./properties"
import { Stage, bounded, clamp } from "./stage"
import { Upload } from "./upload"
import { compress } from "./paint"
import "./studio.css"

const schema = z.object({
  name: z.string().trim().min(1).max(60),
  issuer: z.string().trim().min(1).max(60),
  prefix: z.string().regex(/^[A-Z0-9]{1,12}$/),
  duration: z.number().int().min(1).max(3650),
  unit: z.enum(["forever", "year", "month", "day"]),
  enabled: z.boolean(),
  public: z.boolean(),
})
type Meta = z.infer<typeof schema>
type State = { pages: Sheet[]; index: number }
type Draft = State & { meta: Meta }
const tools = [
  ["模板", LayoutGrid],
  ["文字", Type],
  ["字段", Braces],
  ["图片", ImagePlus],
  ["背景", Wallpaper],
  ["图层", Layers],
  ["设置", Settings2],
  ["属性", SlidersHorizontal],
] as const
function Gallery({ choose }: { choose: (t: Theme) => void }) {
  const sample = useMemo(
    () =>
      sampleIssue(
        {
          name: "培训合格证书",
          design: {
            body: "",
            style: "blue",
            title: "",
            logo: "",
            seal: "",
            issuer: "企业培训中心",
            duration: 1,
            unit: "forever",
            prefix: "LF",
          },
        },
        "示例学院"
      ),
    []
  )
  const cards = useMemo(
    () =>
      (Object.keys(themes) as Theme[]).map((key) => ({
        key,
        preview: {
          ...sample,
          proof: { ...sample.proof, pages: [template(key)] },
        },
      })),
    [sample]
  )

  return (
    <div className="studio-gallery">
      {cards.map(({ key, preview }) => (
        <button key={key} onClick={() => choose(key)}>
          <PageArt small row={preview} />
          <span>{themes[key][0]}</span>
        </button>
      ))}
    </div>
  )
}
type Props = {
  initial?: Certificate
  options: Options
  close: () => void
  saved: () => void
}
export function Editor({ initial, options, close, saved }: Props) {
  const { profile } = useAccount()
  const key = [
    "learnify.certificate.v1",
    profile?.id || profile?.username,
    options.organization,
    initial?.id || initial?.name || "new",
  ].join(":")
  const old = initial?.design
  const [draft, setDraft] = useState<Draft | undefined>(() => {
    try {
      const raw = localStorage.getItem(key)
      if (raw) {
        const v = JSON.parse(raw)
        if (
          v.pages?.[v.index] &&
          schema.partial().safeParse({
            ...v.meta,
            name: "draft",
            issuer: "draft",
            prefix: "LF",
          }).success
        )
          return v
      }
    } catch {}
  })
  const [choosing, choose] = useState(!initial)
  const [state, set] = useState<State>(() => ({
    pages: old?.pages?.length
      ? old.pages
      : [template((old?.style as Theme) || "blue", old)],
    index: 0,
  }))
  const { pages, index } = state
  const p = pages[index]
  const [active, select] = useState(-1)
  const selected = p.elements[active]
  const [panel, show] = useState("模板")
  const [mobile, setMobile] = useState("")
  function drawer(v: string) {
    setMobile(window.innerWidth < 1050 ? v : "")
  }
  const [zoom, scale] = useState(1)
  const [preview, view] = useState(false)
  const [long, longer] = useState(false)
  const [error, fail] = useState("")
  const [prompt, describe] = useState("")
  const [busy, generating] = useState(false)
  const [generated, result] = useState("")
  const [dirty, mark] = useState(false)
  const [draftStatus, status] = useState("")
  const [past, setPast] = useState<State[]>([])
  const [future, setFuture] = useState<State[]>([])
  const clipboard = useRef<Item | null>(null)
  const {
    register,
    handleSubmit,
    control,
    reset,
    formState: { isSubmitting, isDirty },
  } = useForm<Meta>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: initial?.name || "",
      issuer: old?.issuer || options.organization,
      prefix: old?.prefix || "LF",
      duration: old?.duration || 1,
      unit: (old?.unit as Meta["unit"]) || "forever",
      enabled: initial?.enabled ?? true,
      public: initial?.public ?? false,
    },
  })
  const meta = useWatch({ control }) as Meta
  const changed = dirty || isDirty
  function certificate(m: Meta) {
    const { name, enabled, public: visible, ...d } = m
    return {
      id: initial?.id || 0,
      name,
      enabled,
      public: visible,
      design: {
        ...d,
        pages,
        title: "",
        body: "",
        style: "blue",
        logo: "",
        seal: "",
      },
    }
  }
  const row = sampleIssue(certificate(meta), options.organization)
  if (long) {
    row.holder = "阿卜杜拉·买买提江"
    row.proof.course = row.proof.exam =
      "企业信息安全与数据保护合规管理年度专项培训及综合能力考核"
  }
  useEffect(() => {
    if (!changed || draft) return
    const warn = (event: BeforeUnloadEvent) => {
      event.preventDefault()
      event.returnValue = true
    }
    window.addEventListener("beforeunload", warn)
    const timer = setTimeout(() => {
      try {
        localStorage.setItem(key, JSON.stringify({ ...state, meta }))
        status("草稿已保存到本机")
      } catch {
        status("本机空间不足，请及时保存")
      }
    }, 450)
    return () => {
      clearTimeout(timer)
      window.removeEventListener("beforeunload", warn)
    }
  }, [state, meta, key, changed, draft])
  function clean() {
    try {
      localStorage.removeItem(key)
    } catch {}
  }
  function exit() {
    if (isSubmitting) return
    if (draft) {
      close()
      return
    }
    if (changed) {
      if (!window.confirm("尚未保存到服务器，退出并保留本机草稿？")) return
      try {
        localStorage.setItem(key, JSON.stringify({ ...state, meta }))
      } catch {
        fail("本机空间不足，请先保存证书")
        return
      }
    }
    close()
  }
  function commit(next: State) {
    setPast([...past.slice(-39), state])
    setFuture([])
    set(next)
    mark(true)
    fail("")
  }
  function history(back: boolean) {
    const [from, to] = back ? [past, future] : [future, past]
    const next = from.at(-1)
    if (next) {
      ;(back ? setPast : setFuture)(from.slice(0, -1))
      ;(back ? setFuture : setPast)([...to, state])
      set(next)
      select(-1)
      fail("")
    }
  }
  function changePage(fields: Partial<Sheet>) {
    commit({
      pages: pages.map((s, i) => (i === index ? { ...s, ...fields } : s)),
      index,
    })
  }
  function patch(i: number, fields: Partial<Item>) {
    changePage({
      elements: p.elements.map((t, j) =>
        j === i ? bounded(p, { ...t, ...fields }) : t
      ),
    })
  }
  function pick(i: number) {
    select(i)
  }
  function add(item: Item) {
    if (p.elements.length >= 50) {
      fail("每页最多 50 个元素")
      return
    }
    changePage({ elements: [...p.elements, bounded(p, item)] })
    pick(p.elements.length)
    drawer("")
  }
  function duplicate(t: Item) {
    add({ ...t, x: t.x + 28, y: t.y + 28, locked: false })
  }
  function remove() {
    changePage({ elements: p.elements.filter((_, i) => i !== active) })
    select(-1)
    drawer("")
  }
  function order(dir: number) {
    const items = [...p.elements]
    const [t] = items.splice(active, 1)
    const i = clamp(active + dir, 0, items.length)
    items.splice(i, 0, t)
    changePage({ elements: items })
    select(i)
  }
  function pageAction(type: string) {
    const next = [...pages]
    let i = index
    if (type === "delete") {
      if (!window.confirm("删除当前页？可以撤销此操作。")) return
      next.splice(index, 1)
      i = Math.min(index, next.length - 1)
    } else if (type === "left" || type === "right") {
      i = index + (type === "left" ? -1 : 1)
      next.splice(index, 1)
      next.splice(i, 0, p)
    } else {
      if (pages.length >= 10) {
        fail("每张证书最多 10 页")
        return
      }
      i++
      next.splice(
        i,
        0,
        type === "copy" ? p : { ...template("plain"), portrait: p.portrait }
      )
    }
    commit({ pages: next, index: i })
    select(-1)
    show("模板")
    drawer("")
  }
  function start(sheet: Sheet) {
    if (
      !choosing &&
      (p.elements.length || p.background) &&
      !window.confirm("替换当前页的背景和全部元素？可以撤销。")
    )
      return
    changePage({
      background: "",
      ...(!choosing && p.portrait && !sheet.portrait ? rotate(sheet) : sheet),
    })
    choose(false)
    select(-1)
    drawer("")
    show("模板")
  }
  function keys(e: KeyboardEvent) {
    if (
      (e.target as HTMLElement).closest(
        "input,textarea,select,[contenteditable=true]"
      ) ||
      preview ||
      choosing
    )
      return
    const mod = e.ctrlKey || e.metaKey
    const k = e.key.toLowerCase()
    if (mod && (k === "z" || k === "y")) {
      e.preventDefault()
      history(k === "z" && !e.shiftKey)
      return
    }
    if (mod && k === "v" && clipboard.current) {
      e.preventDefault()
      duplicate(clipboard.current)
      return
    }
    if (!selected || selected.locked) return
    if (mod && k === "c") {
      e.preventDefault()
      clipboard.current = selected
    }
    if (mod && k === "d") {
      e.preventDefault()
      duplicate(selected)
    }
    if (k === "delete" || k === "backspace") {
      e.preventDefault()
      remove()
    }
    if (k.startsWith("arrow")) {
      e.preventDefault()
      const step = e.shiftKey ? 10 : 1
      patch(active, {
        x:
          selected.x +
          (k === "arrowleft" ? -step : k === "arrowright" ? step : 0),
        y:
          selected.y + (k === "arrowup" ? -step : k === "arrowdown" ? step : 0),
      })
    }
  }
  async function generate() {
    generating(true)
    fail("")

    try {
      const src = await request<string>(
        "/certificates/background",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ prompt, portrait: p.portrait }),
        },
        160000
      )
      result(await compress(src, true))
    } catch (e) {
      fail(errorMessage(e, "生成失败，请检查服务或重试"))
    } finally {
      generating(false)
    }
  }
  const submit = handleSubmit(
    async (m) => {
      const data = certificate(m)
      const empty = pages.findIndex(
        (page) =>
          !page.background &&
          !page.elements.some(
            (element) =>
              !element.hidden &&
              element.opacity > 0 &&
              (element.kind !== "text" || element.value.trim())
          )
      )
      if (empty >= 0) {
        fail("第 " + (empty + 1) + " 页为空，请添加内容或删除该页")
        return
      }
      if (new Blob([JSON.stringify(data)]).size > 3 * 1024 * 1024) {
        fail("设计超过 3 MB，请压缩图片或减少页数")
        return
      }
      try {
        await post("/certificates", data)
        clean()
        saved()
      } catch (e) {
        fail(errorMessage(e, "保存失败，请重试"))
      }
    },
    (errors) => {
      if (errors.name) fail("请填写证书名称")
      else {
        select(-1)
        show("模板")
        drawer("设置")
        fail("请检查颁发单位、有效期和编号前缀（1–12 位大写字母或数字）")
      }
    }
  )
  const settings = (
    <>
      <strong>证书设置</strong>
      <label>
        颁发单位
        <input maxLength={60} {...register("issuer")} />
      </label>
      <label>
        有效期限
        <select {...register("unit")}>
          <option value="forever">长期有效</option>
          <option value="year">年</option>
          <option value="month">个月</option>
          <option value="day">天</option>
        </select>
      </label>
      {meta.unit !== "forever" && (
        <label>
          期限数值
          <input
            type="number"
            min={1}
            {...register("duration", { valueAsNumber: true })}
          />
        </label>
      )}
      <label>
        编号前缀
        <input maxLength={12} {...register("prefix")} />
      </label>
      <label className="flex">
        <input type="checkbox" {...register("enabled")} />
        启用证书
      </label>
      <label className="flex">
        <input type="checkbox" {...register("public")} />
        允许持二维码者公开查验（含历史证书，姓名脱敏）
      </label>
      <hr />
      <strong>当前页</strong>
      <button
        className="border"
        onClick={() => {
          changePage(rotate(p))
          select(-1)
        }}
      >
        切换为 A4 {p.portrait ? "横版" : "竖版"}
      </button>
      <p>
        名称会展示在列表和查验页。画布上的「证书名称」字段会跟随名称变化，也可以替换为自定义标题。
      </p>
    </>
  )
  const properties =
    selected && !selected.locked ? (
      <Properties
        item={selected}
        change={(v) => patch(active, v)}
        remove={remove}
        order={order}
        copy={() => duplicate(selected)}
        fail={fail}
      />
    ) : (
      settings
    )
  const panels: Record<string, React.ReactNode> = {
    模板: (
      <>
        <strong>证书模板</strong>
        <Gallery choose={(k) => start(template(k))} />
      </>
    ),
    文字: (
      <>
        <strong>添加文字</strong>
        {["标题", "副标题", "正文"].map((v, i) => (
          <button
            className="border"
            key={v}
            style={{ fontSize: 22 - 4 * i }}
            onClick={() =>
              add(textItem(v, 110, 463, 960, 160, [76, 52, 38][i]))
            }
          >
            添加{v}
          </button>
        ))}
        <p>
          双击画布上的文字进行编辑。在文字内容中插入字段，发放时会自动替换。
        </p>
      </>
    ),
    字段: (
      <>
        <strong>动态字段</strong>
        <div className="grid grid-cols-2 gap-2">
          {variables.map((v) => (
            <button
              className="border"
              key={v}
              onClick={() => add(textItem("【" + v + "】", 130, 492, 920))}
            >
              {v}
            </button>
          ))}
        </div>
        <button
          className="border"
          onClick={() =>
            add({
              kind: "qr",
              x: 135,
              y: 120,
              w: 180,
              h: 180,
              value: "",
              opacity: 1,
            })
          }
        >
          <ScanQrCode />
          查验二维码
        </button>
      </>
    ),
    图片: (
      <>
        <strong>图片素材</strong>
        <Upload
          label="上传图片"
          fail={fail}
          apply={(value) =>
            add({
              kind: "image",
              value,
              x: 425,
              y: 420,
              w: 310,
              h: 310,
              opacity: 1,
            })
          }
        />
        <p>可添加 Logo、印章或签名。支持 PNG、JPG 和 WebP，最大 10 MB。</p>
      </>
    ),
    背景: (
      <>
        <strong>当前页背景</strong>
        <Upload
          background
          label="上传背景"
          fail={fail}
          apply={(background) => changePage({ background })}
        />
        <label>
          底色
          <input
            type="color"
            value={p.paper}
            onChange={(e) =>
              changePage({ paper: e.target.value, background: "" })
            }
          />
        </label>
        <button
          className="border"
          onClick={() =>
            changePage({ background: "", frame: "plain", paper: "#ffffff" })
          }
        >
          清除背景和边框
        </button>
        <hr />
        <strong className="flex items-center gap-2">
          <Sparkles />
          AI 生成背景
        </strong>
        <label>
          背景描述
          <textarea
            rows={5}
            maxLength={500}
            placeholder="例如：米白纸张，金色麦穗纹样装饰四角，细线双层边框"
            value={prompt}
            onChange={(e) => describe(e.target.value)}
          />
        </label>
        <p>仅发送描述和画幅，请勿输入个人或敏感信息。</p>
        <button
          className="solid"
          disabled={busy || !prompt.trim()}
          onClick={generate}
        >
          {busy ? "正在生成…" : generated ? "重新生成" : "生成背景"}
        </button>
        {generated && (
          <>
            <div
              className="aspect-video bg-contain bg-center bg-no-repeat"
              style={{ backgroundImage: "url(" + generated + ")" }}
            />
            <button
              className="border"
              onClick={() => {
                changePage({ background: generated })
                drawer("")
              }}
            >
              应用到当前页
            </button>
          </>
        )}
      </>
    ),
    图层: (
      <>
        <strong>图层 · {p.elements.length}</strong>
        {p.elements
          .map((t, i) => (
            <div className="flex items-center" key={i}>
              <button
                className="min-w-0 flex-1"
                aria-pressed={i === active}
                onClick={() => {
                  select(i)
                  drawer("属性")
                }}
              >
                <span className="truncate">
                  {t.kind === "text"
                    ? t.value
                    : t.kind === "qr"
                      ? "查验二维码"
                      : "图片"}
                </span>
              </button>
              <button
                title={t.hidden ? "显示" : "隐藏"}
                onClick={() => patch(i, { hidden: !t.hidden })}
              >
                {t.hidden ? <EyeOff /> : <Eye />}
              </button>
              <button
                title={t.locked ? "解锁" : "锁定"}
                onClick={() => patch(i, { locked: !t.locked })}
              >
                {t.locked ? <Lock /> : <Unlock />}
              </button>
            </div>
          ))
          .reverse()}
      </>
    ),
    设置: settings,
    属性: properties,
  }
  const left = panel === "属性" || panel === "设置" ? "模板" : panel
  const side = mobile || left
  useEffect(() => {
    const breakpoint = window.matchMedia("(min-width: 1050px)")
    const resetPanel = () => setMobile("")
    breakpoint.addEventListener("change", resetPanel)
    return () => breakpoint.removeEventListener("change", resetPanel)
  }, [])
  const errorBox = error && (
    <div
      role="alert"
      className="absolute top-16 left-1/2 z-40 flex max-w-full -translate-x-1/2 items-center rounded-md border bg-background px-3 py-1 text-destructive shadow"
    >
      {error}
      <button title="关闭提示" onClick={() => fail("")}>
        <X />
      </button>
    </div>
  )
  return (
    <Dialog
      open
      onOpenChange={(o) => {
        if (!o) {
          if (mobile) drawer("")
          else exit()
        }
      }}
    >
      <DialogContent
        showCloseButton={false}
        className="studio flex h-dvh w-screen max-w-none flex-col gap-0 overflow-hidden rounded-none bg-background p-0 sm:max-w-none"
        onKeyDown={keys}
      >
        <DialogTitle className="sr-only">证书编辑器</DialogTitle>
        {errorBox}
        <div className="studio-top">
          <button onClick={exit} title="返回证书列表">
            <ChevronLeft />
            <span className="hidden md:inline">返回</span>
          </button>
          <input
            aria-label="证书名称"
            placeholder="输入证书名称"
            maxLength={60}
            {...register("name")}
          />
          <span className="hidden text-xs text-muted-foreground xl:block">
            {draftStatus}
          </span>
          <div className="flex-1" />
          {!choosing && (
            <>
              <button
                disabled={!past.length}
                title="撤销"
                onClick={() => history(true)}
              >
                <Undo2 />
              </button>
              <button
                disabled={!future.length}
                title="重做"
                onClick={() => history(false)}
              >
                <Redo2 />
              </button>
              <button onClick={() => view(true)}>预览</button>
              <button
                className="solid"
                disabled={isSubmitting || !!draft}
                onClick={() => void submit()}
              >
                <Check />
                <span>{isSubmitting ? "保存中" : "保存证书"}</span>
              </button>
            </>
          )}
        </div>
        {draft && (
          <div className="flex flex-wrap items-center justify-center gap-3 border-b bg-muted p-2">
            发现本机未保存的草稿
            <button
              className="solid"
              onClick={() => {
                set({ pages: draft.pages, index: draft.index })
                reset(draft.meta)
                mark(true)
                choose(false)
                setDraft(undefined)
                select(-1)
              }}
            >
              恢复草稿
            </button>
            <button
              onClick={() => {
                clean()
                setDraft(undefined)
              }}
            >
              丢弃草稿
            </button>
          </div>
        )}
        {choosing ? (
          <div className="min-h-0 flex-1 overflow-auto bg-muted/50">
            <div className="mx-auto max-w-6xl px-6 py-10">
              <h2 className="mb-2 text-2xl font-semibold">选择证书模板</h2>
              <p>选择一个起点，文字、图片和布局都可以自由调整。</p>
              <div className="my-6 flex flex-wrap gap-3">
                <div>
                  <Upload
                    background
                    label="上传自定义背景"
                    apply={(background) =>
                      start({ ...template("plain"), background })
                    }
                    fail={fail}
                  />
                </div>
                <button
                  className="solid"
                  onClick={() => {
                    start(template("plain"))
                    show("背景")
                    drawer("背景")
                  }}
                >
                  <Sparkles />
                  AI 生成背景
                </button>
              </div>
              <Gallery choose={(k) => start(template(k))} />
            </div>
          </div>
        ) : (
          <div className="studio-body">
            <nav>
              {tools.map(([label, Icon]) => (
                <button
                  key={label}
                  aria-pressed={(mobile || panel) === label}
                  onClick={() => {
                    show(label)
                    drawer(label)
                    if (label === "设置") select(-1)
                  }}
                >
                  <Icon />
                  {label}
                </button>
              ))}
            </nav>
            <section
              className={"studio-panel studio-left " + (mobile ? "opened" : "")}
            >
              <button className="drawer-close" onClick={() => drawer("")}>
                <X />
                收起
              </button>
              {panels[side]}
            </section>
            <div className="flex min-h-0 min-w-0 flex-col">
              <div className="studio-toolbar">
                <button onClick={() => changePage(rotate(p))}>
                  A4 {p.portrait ? "竖版" : "横版"}
                </button>
                <button
                  title="缩小"
                  onClick={() => scale(Math.max(0.3, zoom - 0.1))}
                >
                  <Minus />
                </button>
                <button title="适应窗口" onClick={() => scale(1)}>
                  {Math.round(zoom * 100)}%
                </button>
                <button
                  title="放大"
                  onClick={() => scale(Math.min(3, zoom + 0.1))}
                >
                  <Plus />
                </button>
              </div>
              <Stage
                key={index}
                row={row}
                sheet={p}
                index={index}
                active={active}
                select={pick}
                update={patch}
                zoom={zoom}
                edit={(i) => {
                  pick(i)
                  if (window.innerWidth < 1050) drawer("属性")
                  else drawer("")
                  requestAnimationFrame(() =>
                    document
                      .querySelector<HTMLTextAreaElement>(
                        ".studio-panel.opened textarea,.studio-right textarea"
                      )
                      ?.select()
                  )
                }}
              />
              <div className="studio-toolbar overflow-x-auto">
                <button
                  title="前移页面"
                  disabled={!index}
                  onClick={() => pageAction("left")}
                >
                  <ArrowLeft />
                </button>
                {pages.map((_, i) => (
                  <button
                    key={i}
                    aria-pressed={index === i}
                    onClick={() => {
                      set({ pages, index: i })
                      select(-1)
                    }}
                  >
                    第 {i + 1} 页
                  </button>
                ))}
                <button
                  title="后移页面"
                  disabled={index === pages.length - 1}
                  onClick={() => pageAction("right")}
                >
                  <ArrowRight />
                </button>
                <button onClick={() => pageAction("new")}>
                  <Plus />
                  加页
                </button>
                <button title="复制页面" onClick={() => pageAction("copy")}>
                  <Copy />
                </button>
                <button
                  title="删除页面"
                  disabled={pages.length === 1}
                  onClick={() => pageAction("delete")}
                >
                  <Trash2 />
                </button>
              </div>
            </div>
            <section className="studio-panel studio-right">
              {properties}
            </section>
          </div>
        )}
      </DialogContent>
      {preview && (
        <ProjectDialog
          open
          title={"证书预览 · 共 " + pages.length + " 页"}
          size="xl"
          onOpenChange={view}
          footer={
            <>
              <label>
                <input
                  type="checkbox"
                  checked={long}
                  onChange={(e) => longer(e.target.checked)}
                />{" "}
                长文本样例
              </label>
              <Download row={row} />
            </>
          }
        >
          <Art row={row} />
        </ProjectDialog>
      )}
    </Dialog>
  )
}
