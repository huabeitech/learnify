package scorm

import (
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"learnify/server/internal/config"
)

//go:embed player/scorm-again.min.js
var sdk []byte

//go:embed player/LICENSE
var license []byte

//go:embed player/bridge.js
var bridge []byte

//go:embed player/index.html
var shell []byte

// Only the dedicated virtual host serves executable content. Never fall through
// to organization APIs or the web app, even for an expired resource.
func WithPlayer(app http.Handler) http.Handler {
	origin := config.Scorm().PlayerOrigin
	if origin == "" {
		return app
	}
	u, _ := url.Parse(origin)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if !strings.EqualFold(strings.TrimSuffix(host, "."), u.Hostname()) {
			app.ServeHTTP(w, r)
			return
		}
		if !strings.EqualFold(r.Host, u.Host) || r.Method != "GET" && r.Method != "HEAD" ||
			!strings.HasPrefix(r.URL.Path, "/play/") {
			http.NotFound(w, r)
			return
		}
		key, file, found := strings.Cut(strings.TrimPrefix(r.URL.Path, "/play/"), "/")
		s, ok := Lookup(key)
		if !found || !ok {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "private, no-store")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		base := origin + "/play/" + key + "/"
		content := base + "files/"
		policy := "default-src 'none'; base-uri 'none'; form-action 'none'; object-src 'none'; worker-src 'none'; frame-ancestors " + s.Origin + " 'self'; "
		h.Set(
			"Content-Security-Policy",
			policy+"script-src "+base+"; style-src 'unsafe-inline'; frame-src "+content,
		)
		switch file {
		case "":
			data, _ := json.Marshal(
				map[string]string{"origin": s.Origin, "entry": s.Entry, "version": s.Version},
			)
			h.Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(strings.Replace(string(shell), "__CONFIG__", string(data), 1)))
		case "sdk.js", "bridge.js":
			h.Set("Content-Type", "text/javascript")
			if file == "sdk.js" {
				_, _ = w.Write([]byte("/*! scorm-again 3.9.2\n"))
				_, _ = w.Write(license)
				_, _ = w.Write([]byte("*/\n"))
				_, _ = w.Write(sdk)
			} else {
				_, _ = w.Write(bridge)
			}
		default:
			name, ok := strings.CutPrefix(file, "files/")
			if !ok || !ValidPath(name) || r.Header.Get("Sec-Fetch-Dest") == "serviceworker" {
				http.NotFound(w, r)
				return
			}
			h.Set(
				"Content-Security-Policy",
				policy+"sandbox allow-scripts allow-same-origin allow-modals; script-src 'unsafe-inline' 'unsafe-eval' "+content+"; style-src 'unsafe-inline' "+content+"; font-src data: "+content+"; img-src data: blob: "+content+"; media-src blob: "+content+"; frame-src "+content+"; connect-src "+content,
			)
			// Only the opaque, network-disabled application renderer can start blob workers.
			if name == "learnify-sandbox.html" {
				h.Set(
					"Content-Security-Policy",
					"default-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors "+s.Origin+" "+origin+"; sandbox allow-scripts; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; media-src data: blob:; font-src data:; worker-src blob:",
				)
			}
			loc := s.Location
			loc.ObjectKey += name
			f, e := loc.OpenSeekable(r.Context())
			if e != nil {
				http.NotFound(w, r)
				return
			}
			defer f.Close()
			if strings.Contains(r.Header.Get("Range"), ",") {
				r.Header.Del("Range")
			}
			http.ServeContent(w, r, name, time.Time{}, f)
		}
	})
}
