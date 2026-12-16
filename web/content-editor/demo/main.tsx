import { useState } from "react"
import { FilePenLine, RotateCcw, Settings2, Code2 } from "lucide-react"
import { createRoot } from "react-dom/client"
import { ContentEditor } from "@learnify/content-editor"
import "./demo.css"

const initialValue =
  "<h1>街区声音观察手记</h1><p>清晨七点，旧街已经醒了。早餐铺的蒸汽从门口漫出来，自行车铃穿过巷子，远处传来第一班公交车报站的声音。</p><h2>出发前的准备</h2><p>带上笔记本，把手机调到静音。先用一分钟听清周围，再记下吸引你的声音。</p><ul><li><p>在同一个位置停留三分钟，区分近处和远处的声音。</p></li><li><p>记下时间、地点，以及声音发生时你正在做什么。</p></li></ul><blockquote><p>先描述你听到了什么，再写下它让你想到了什么。</p></blockquote><p></p>"

function Demo() {
  const [value, setValue] = useState(initialValue)
  const [theme, setTheme] = useState<"light" | "dark">("light")
  const [disabled, setDisabled] = useState(false)
  const [documentScroll, setDocumentScroll] = useState(false)
  const [rejectUploads, setRejectUploads] = useState(false)

  return (
    <main className="demo" data-theme={theme}>
      <section>
        <header>
          <div className="demo-brand">
            <span>
              <FilePenLine size={19} />
            </span>
            <h1>Content Editor</h1>
          </div>
          <div className="demo-controls">
            <button type="button" onClick={() => setValue(initialValue)}>
              <RotateCcw size={15} /> 恢复示例
            </button>

            <details className="demo-settings">
              <summary>
                <Settings2 size={16} /> 设置
              </summary>
              <div className="demo-options">
                <label>
                  主题{" "}
                  <select
                    value={theme}
                    onChange={(event) =>
                      setTheme(event.target.value as typeof theme)
                    }
                  >
                    <option value="light">浅色</option>
                    <option value="dark">深色</option>
                  </select>
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={disabled}
                    onChange={(event) => setDisabled(event.target.checked)}
                  />{" "}
                  只读
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={documentScroll}
                    onChange={(event) =>
                      setDocumentScroll(event.target.checked)
                    }
                  />{" "}
                  页面滚动
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={rejectUploads}
                    onChange={(event) => setRejectUploads(event.target.checked)}
                  />{" "}
                  模拟上传失败
                </label>
              </div>
            </details>
          </div>
        </header>
        <ContentEditor
          value={value}
          onChange={setValue}
          placeholder="开始写作，或输入 / 插入内容"
          theme={theme}
          disabled={disabled}
          height="clamp(440px, 72vh, 780px)"
          scrollMode={documentScroll ? "document" : "editor"}
          onUploadImage={async (file) => {
            if (rejectUploads) throw new Error("Demo upload failed")
            const url = await new Promise<string>((resolve, reject) => {
              const reader = new FileReader()
              reader.onload = () => resolve(String(reader.result))
              reader.onerror = () => reject(reader.error)
              reader.readAsDataURL(file)
            })
            return { url, alt: file.name }
          }}
        />
        <div className="demo-foot">
          <span>可直接拖入或粘贴图片，选中后拖动四角调整大小。</span>
        </div>
        <details className="demo-output">
          <summary>
            <Code2 size={16} /> HTML 输出
          </summary>
          <pre data-testid="output">{value}</pre>
        </details>
      </section>
    </main>
  )
}

createRoot(document.getElementById("root")!).render(<Demo />)
