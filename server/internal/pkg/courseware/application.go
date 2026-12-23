package courseware

import (
	_ "embed"
	"encoding/json"

	cw "learnify/shared/courseware"
)

//go:embed sandbox.js
var sandbox string

//go:embed host.js
var host string

//go:embed sandbox.css
var baseStyle string

func sandboxDocument() string {
	return document + `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; base-uri 'none'; form-action 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; worker-src blob:"><style>` + baseStyle + `</style></head><body><div id="app"></div><script>` + sandbox + "</script></body></html>"
}

func application(c cw.Content, preview bool) string {
	app := *c.App
	app.Test = nil
	source := ""
	if preview {
		source = sandboxDocument()
		app.Test = c.App.Test
	}
	// encoding/json escapes HTML metacharacters, including script end tags.
	raw, _ := json.Marshal(map[string]any{"app": app, "passing": c.Passing, "source": source})
	return document + `<style>html,body,iframe{margin:0;width:100%;height:100%;border:0;display:block}iframe[hidden]{display:none}body{font:14px system-ui}aside{height:48px;background:#152b36;color:white;text-align:center;line-height:48px}button{font:inherit;padding:4px 14px;cursor:pointer}</style></head><body><iframe title="互动应用" sandbox="allow-scripts" referrerpolicy="no-referrer"></iframe><aside hidden>尚未通过　<button>重新练习</button></aside><script type="application/json" id="project">` + string(
		raw,
	) + `</script><script>` + host + "</script></body></html>"
}
