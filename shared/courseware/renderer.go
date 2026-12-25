package courseware

import (
	_ "embed"
	"encoding/json"
)

//go:embed sandbox.js
var sandbox string

//go:embed host.js
var host string

func sandboxDocument() string {
	return document + `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; base-uri 'none'; form-action 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; media-src data: blob:; font-src data:"><style>body{margin:0}</style></head><body><script>` + sandbox + "</script></body></html>"
}

func renderCourse(c Content, preview bool) string {
	source := ""
	c.Verification = nil
	c.Steps = nil
	if preview {
		source = sandboxDocument()
	}
	raw, _ := json.Marshal(map[string]any{"course": c, "source": source})
	return document + `<style>html,body,iframe{margin:0;width:100%;height:100%;border:0;display:block}iframe[hidden]{display:none}body{font:14px system-ui}aside{height:48px;background:#152b36;color:white;text-align:center;line-height:48px}button{font:inherit;margin-left:12px;padding:4px 14px;cursor:pointer}</style></head><body><iframe title="互动课件" sandbox="allow-scripts" referrerpolicy="no-referrer"></iframe><aside hidden role="status"><span></span> <button hidden>重新练习</button></aside><script type="application/json" id="project">` + string(
		raw,
	) + `</script><script>` + host + "</script></body></html>"
}
