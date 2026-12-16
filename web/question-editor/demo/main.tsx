import React, { useState } from "react"
import { createRoot } from "react-dom/client"
import {
  QuestionEditor,
  contentError,
  emptyContent,
  type QuestionContent,
  type BlankSettings,
  type AssetKind,
} from "../src"
import "./demo.css"

const initial: QuestionContent = {
  schemaVersion: 1,
  doc: {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: [
          { type: "text", text: "一块矩形展板长 6 厘米，宽 4 厘米。根据公式 " },
          { type: "inlineMath", attrs: { latex: "S=a\\times b" } },
          { type: "text", text: " 计算面积。" },
        ],
      },
      {
        type: "paragraph",
        content: [
          { type: "text", text: "展板的面积为 " },
          { type: "blank", attrs: { id: "area" } },
          { type: "text", text: " 平方厘米。" },
        ],
      },
    ],
  },
}
const assets = new Map<string, string>()
function resolveAsset(id: string) {
  return assets.get(id)
}
function pickAsset(
  kind: AssetKind
): Promise<{ assetId: string; label: string } | null> {
  return new Promise((resolve) => {
    const input = document.createElement("input")
    input.type = "file"
    input.accept = {
      figure: "image/*",
      inlineImage: "image/*",
      audio: "audio/*",
      video: "video/*",
      attachment: "*/*",
    }[kind]
    input.oncancel = () => resolve(null)
    input.onchange = () => {
      const file = input.files?.[0]
      if (!file) {
        resolve(null)
        return
      }
      const assetId = crypto.randomUUID()
      assets.set(assetId, URL.createObjectURL(file))
      resolve({ assetId, label: file.name })
    }
    input.click()
  })
}
function Demo() {
  const simple = new URLSearchParams(location.search).get("mode") === "simple"
  const [value, setValue] = useState(() => (simple ? emptyContent() : initial))
  const [settings, setSettings] = useState<BlankSettings>({
    area: { answer: "24", alternatives: ["二十四"] },
  })
  const [json, setJson] = useState("")
  const [error, setError] = useState("")
  const [readonly, setReadonly] = useState(false)
  return (
    <main>
      <header>
        <h1>试题内容编辑器</h1>
        <label>
          <input
            type="checkbox"
            checked={readonly}
            onChange={(e) => setReadonly(e.target.checked)}
          />
          只读
        </label>
      </header>
      <QuestionEditor
        defaultMode={simple ? "simple" : "normal"}
        value={value}
        blankSettings={settings}
        onChange={(v, s) => {
          setValue(v)
          setSettings(s)
        }}
        resolveAsset={resolveAsset}
        pickAsset={pickAsset}
        readOnly={readonly}
      />
      <details>
        <summary>查看正文 JSON</summary>
        <pre data-testid="json">{JSON.stringify(value, null, 2)}</pre>
      </details>
      <details>
        <summary>加载正文 JSON</summary>
        <textarea
          aria-label="正文 JSON"
          value={json}
          onChange={(e) => setJson(e.target.value)}
        />
        <button
          onClick={() => {
            try {
              const v: unknown = JSON.parse(json)
              const message = contentError(v)
              if (message) throw Error(message)
              setValue(v as QuestionContent)
              setSettings({})
              setError("")
            } catch (e) {
              setError(e instanceof Error ? e.message : "JSON 无效")
            }
          }}
        >
          加载
        </button>
        {error && <p role="alert">{error}</p>}
      </details>
    </main>
  )
}
createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <Demo />
  </React.StrictMode>
)
