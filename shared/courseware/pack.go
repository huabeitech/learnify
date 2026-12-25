// Package courseware packages the same static renderer for author preview and LMS playback.
package courseware

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"sort"
)

const document = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>互动课件</title>`
const manifest = `<?xml version="1.0" encoding="UTF-8"?>
<manifest identifier="CW" xmlns="http://www.imsglobal.org/xsd/imscp_v1p1" xmlns:adlcp="http://www.adlnet.org/xsd/adlcp_v1p3">
<metadata><schema>ADL SCORM</schema><schemaversion>2004 4th Edition</schemaversion></metadata>
<organizations default="ORG"><organization identifier="ORG"><title>%s</title>
<item identifier="LESSON" identifierref="R"><title>%s</title></item></organization></organizations>
<resources><resource identifier="R" type="webcontent" adlcp:scormType="sco" href="index.html">%s</resource></resources></manifest>`

func Preview(c Content) (string, error) {
	if err := c.ValidateSource(); err != nil {
		return "", err
	}
	return renderCourse(c, true), nil
}
func Pack(c Content) ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if !c.Verified() {
		return nil, errors.New("课件尚未通过试学")
	}
	return archive(c.Title, PlaybackFiles(c))
}

// PlaybackFiles provides the exact SCO documents for packaging and isolated trial runs.
func PlaybackFiles(c Content) map[string][]byte {
	return map[string][]byte{
		"index.html":            []byte(renderCourse(c, false)),
		"learnify-sandbox.html": []byte(sandboxDocument()),
	}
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
