import type { ChainedCommands, Editor } from "@tiptap/react"
import {
  Highlighter,
  Subscript,
  Superscript,
  AlignLeft,
  TextAlignCenter,
  AlignRight,
  TextAlignJustify,
  Bold,
  Code2,
  Heading1,
  Heading2,
  Image,
  Italic,
  Link,
  List,
  ListOrdered,
  Quote,
  SquareCode,
  Strikethrough,
  Type,
  Underline,
  type LucideIcon,
} from "lucide-react"
import { labels } from "./labels"

export type Command = {
  label: string
  icon: LucideIcon
  extended?: boolean
  active?: boolean
  run: (chain: ChainedCommands) => void
}

const alignmentOptions = [
  { value: "left", label: "左对齐", icon: AlignLeft },
  { value: "center", label: "居中对齐", icon: TextAlignCenter },
  { value: "right", label: "右对齐", icon: AlignRight },
  { value: "justify", label: "两端对齐", icon: TextAlignJustify },
]

export function editorCommands(
  editor: Editor,
  openLink: () => void,
  chooseImage?: () => void
) {
  const paragraphs: Command[] = [
    {
      label: "正文",
      icon: Type,
      active: editor.isActive("paragraph"),
      run: (c) => c.setParagraph().run(),
    },
    {
      label: labels.heading1,
      icon: Heading1,
      active: editor.isActive("heading", { level: 1 }),
      run: (c) => c.setHeading({ level: 1 }).run(),
    },
    {
      label: labels.heading2,
      icon: Heading2,
      active: editor.isActive("heading", { level: 2 }),
      run: (c) => c.setHeading({ level: 2 }).run(),
    },
  ]
  const lists: Command[] = [
    {
      label: labels.bulletList,
      icon: List,
      active: editor.isActive("bulletList"),
      run: (c) => c.toggleBulletList().run(),
    },
    {
      label: labels.orderedList,
      icon: ListOrdered,
      active: editor.isActive("orderedList"),
      run: (c) => c.toggleOrderedList().run(),
    },
  ]
  const quote: Command = {
    label: labels.quote,
    icon: Quote,
    active: editor.isActive("blockquote"),
    run: (c) => c.toggleBlockquote().run(),
  }
  const codeBlock: Command = {
    label: labels.codeBlock,
    icon: SquareCode,
    active: editor.isActive("codeBlock"),
    run: (c) => c.toggleCodeBlock().run(),
  }
  const image: Command | undefined = chooseImage
    ? {
        label: labels.image,
        icon: Image,
        run: (c) => {
          c.run()
          chooseImage()
        },
      }
    : undefined
  const format: Command[] = [
    {
      label: labels.bold,
      icon: Bold,
      active: editor.isActive("bold"),
      run: (c) => c.toggleBold().run(),
    },
    {
      label: labels.italic,
      icon: Italic,
      active: editor.isActive("italic"),
      run: (c) => c.toggleItalic().run(),
    },
    {
      label: labels.strike,
      icon: Strikethrough,
      extended: true,
      active: editor.isActive("strike"),
      run: (c) => c.toggleStrike().run(),
    },
    {
      label: labels.inlineCode,
      icon: Code2,
      extended: true,
      active: editor.isActive("code"),
      run: (c) => c.toggleCode().run(),
    },
    {
      label: labels.underline,
      icon: Underline,
      active: editor.isActive("underline"),
      run: (c) => c.toggleUnderline().run(),
    },
    {
      label: "高亮",
      icon: Highlighter,
      extended: true,
      active: editor.isActive("highlight"),
      run: (c) => c.toggleHighlight().run(),
    },
    {
      label: labels.link,
      icon: Link,
      active: editor.isActive("link"),
      run: openLink,
    },
  ]
  const scripts: Command[] = [
    {
      label: "上标",
      icon: Superscript,
      active: editor.isActive("superscript"),
      run: (c) => c.toggleSuperscript().run(),
    },
    {
      label: "下标",
      icon: Subscript,
      active: editor.isActive("subscript"),
      run: (c) => c.toggleSubscript().run(),
    },
  ]
  const alignments: Command[] = alignmentOptions.map(
    ({ value, label, icon }) => ({
      label,
      icon,
      active:
        editor.isActive({ textAlign: value }) ||
        (value === "left" && editor.isActive({ textAlign: null })),
      run: (c) => c.setTextAlign(value).run(),
    })
  )
  const blocks = [...lists, quote, codeBlock]
  if (image) blocks.push(image)
  return {
    paragraphs,
    lists,
    quote,
    codeBlock,
    format,
    scripts,
    alignments,
    image,
    blocks,
    more: [
      ...format.filter((item) => item.extended),
      ...scripts,
      ...alignments,
    ],
    slash: [...paragraphs.slice(1), ...blocks],
  }
}

export function slashRange(editor: Editor) {
  const { empty, $from } = editor.state.selection
  if (
    !empty ||
    $from.parent.type.name !== "paragraph" ||
    $from.parentOffset !== $from.parent.content.size ||
    editor.isActive("code")
  )
    return null
  const text = $from.parent.textContent
  if (!/^\/[^\s/]*$/u.test(text) || text.length !== $from.parentOffset)
    return null
  return { from: $from.start(), to: $from.pos, query: text.slice(1) }
}
