// Package courseware packages the same static renderer for author preview and LMS playback.
package courseware

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strconv"

	cw "learnify/shared/courseware"
)

//go:embed runtime.js
var script string

//go:embed style.css
var style string

const document = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>互动课件</title>`
const body = `</head><body><header></header><main tabindex="-1"></main><footer></footer>`
const manifest = `<?xml version="1.0" encoding="UTF-8"?>
<manifest identifier="CW" xmlns="http://www.imsglobal.org/xsd/imscp_v1p1" xmlns:adlcp="http://www.adlnet.org/xsd/adlcp_v1p3">
<metadata><schema>ADL SCORM</schema><schemaversion>2004 4th Edition</schemaversion></metadata>
<organizations default="ORG"><organization identifier="ORG"><title>%s</title>
<item identifier="LESSON" identifierref="R"><title>%s</title></item></organization></organizations>
<resources><resource identifier="R" type="webcontent" adlcp:scormType="sco" href="index.html">%s</resource></resources></manifest>`

func Preview(c cw.Content, images map[string][]byte) (string, error) {
	if c.App != nil {
		if e := c.Validate(); e != nil {
			return "", e
		}
		return application(c, true), nil
	}
	urls := map[string]string{}
	for key, data := range images {
		urls[key] = "data:" + http.DetectContentType(
			data,
		) + ";base64," + base64.StdEncoding.EncodeToString(
			data,
		)
	}
	data, err := json.Marshal(map[string]any{"course": c, "images": urls})
	if err != nil {
		return "", err
	}
	return document + `<meta http-equiv="Content-Security-Policy" content="default-src 'none';img-src data:;style-src 'unsafe-inline';script-src 'unsafe-inline'"><style>` + style + "</style>" + body + `<script type="application/json" id="lesson">` + string(
		data,
	) + "</script><script>" + script + "</script></body></html>", nil
}

func Pack(c cw.Content, images map[string][]byte) ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if c.App != nil {
		return archive(
			c.Title,
			map[string][]byte{
				"index.html":            []byte(application(c, false)),
				"learnify-sandbox.html": []byte(sandboxDocument()),
			},
		)
	}
	c.Warnings = nil
	c.Pages = slices.Clone(c.Pages)
	for i := range c.Pages {
		c.Pages[i].Source = ""
	}
	files := map[string][]byte{
		"index.html": []byte(
			document + `<link rel="stylesheet" href="style.css">` + body + `<script src="runtime.js"></script></body></html>`,
		),
		"runtime.js": []byte(script), "style.css": []byte(style),
	}
	urls := map[string]string{}
	for k, b := range images {
		if _, err := strconv.ParseUint(k, 10, 64); err != nil {
			return nil, err
		}
		ext := ".png"
		if http.DetectContentType(b) == "image/jpeg" {
			ext = ".jpg"
		}
		name := "assets/" + k + ext
		files[name] = b
		urls[k] = name
	}
	data, err := json.Marshal(map[string]any{"course": c, "images": urls})
	if err != nil {
		return nil, err
	}
	files["course.json"] = data
	return archive(c.Title, files)
}
func archive(name string, files map[string][]byte) ([]byte, error) {
	var names []string
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var title, list, buf bytes.Buffer
	if err := xml.EscapeText(&title, []byte(name)); err != nil {
		return nil, err
	}
	for _, name := range names {
		fmt.Fprintf(&list, `<file href="%s"/>`, name)
	}
	files["imsmanifest.xml"] = []byte(
		fmt.Sprintf(manifest, title.String(), title.String(), list.String()),
	)
	w := zip.NewWriter(&buf)
	for _, name := range append(names, "imsmanifest.xml") {
		entry, e := w.Create(name)
		if e != nil {
			return nil, e
		}
		if _, e = entry.Write(files[name]); e != nil {
			return nil, e
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
