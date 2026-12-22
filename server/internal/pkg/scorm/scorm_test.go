package scorm

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func TestParseArchive(t *testing.T) {
	const xml = `<manifest><metadata><schemaversion>1.2</schemaversion></metadata>
 <organizations default="chosen"><organization identifier="skip"/><organization identifier="chosen">
 <title>中文课件</title><item identifier="group"><item identifier="1" parameters="?n=1" identifierref="a"/></item>
 </organization></organizations><resources><resource identifier="a" scormtype="sco" href="目录/index.html?x=2"/></resources></manifest>`
	makeZIP := func(manifest, name string) *zip.Reader {
		var buffer bytes.Buffer
		z := zip.NewWriter(&buffer)
		for _, item := range []struct{ name, body string }{{"imsmanifest.xml", manifest}, {name, "hello"}} {
			w, e := z.Create(item.name)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.Write([]byte(item.body)); e != nil {
				t.Fatal(e)
			}
		}
		if e := z.Close(); e != nil {
			t.Fatal(e)
		}
		reader, e := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
		if e != nil {
			t.Fatal(e)
		}
		return reader
	}
	const index = "目录/index.html"
	z := makeZIP(xml, index)
	m, e := Parse(z, 2, 1000, 1000)
	if e != nil || m.Version != "1.2" || m.Title != "中文课件" || len(m.Items) != 1 ||
		m.Items[0].Entry != "%E7%9B%AE%E5%BD%95/index.html?x=2&n=1" {
		t.Fatal(m, e)
	}
	for _, name := range []string{"other.html", "imsmanifest.xml", "../index.html", "/index.html", "x\\a"} {
		if _, e = Parse(makeZIP(xml, name), 2, 1000, 1000); e == nil {
			t.Errorf("accepted %s", name)
		}
	}
	for _, pair := range [][2]string{{"1.2", "1.1"}, {"<title>", "<sequencingRules/><title>"}, {index, "https://other.example/course"}, {`default="chosen"`, `default="unknown"`}} {
		if _, e = Parse(makeZIP(strings.Replace(xml, pair[0], pair[1], 1), index), 2, 1000, 1000); e == nil {
			t.Errorf("accepted %v", pair)
		}
	}
	if _, e = Parse(z, 1, 1000, 1000); e == nil {
		t.Error("file limit ignored")
	}
	if _, e = Parse(z, 2, 128, 1000); e == nil {
		t.Error("total limit ignored")
	}
	if _, e = Parse(z, 2, 1000, 128); e == nil {
		t.Error("file size limit ignored")
	}
}
func TestRuntime(t *testing.T) {
	v, e := Decode(
		"1.2",
		[]byte(
			`{"cmi":{"core":{"lesson_status":"passed","session_time":"01:03:08.5","score":{"raw":"0","max":"100"}}}}`,
		),
	)
	if e != nil || v.Completion != "completed" || v.Success != "passed" || v.Seconds != 3788 ||
		v.Raw == nil ||
		*v.Raw != 0 ||
		v.Min != nil {
		t.Fatal(v, e)
	}
	v, e = Decode(
		"2004",
		[]byte(
			`{"cmi":{"completion_status":"completed","success_status":"failed","session_time":"PT2M1S","score":{"scaled":"0.47"}}}`,
		),
	)
	if e != nil || v.Success != "failed" || v.Completion != "completed" || v.Seconds != 121 ||
		v.Scaled == nil ||
		*v.Scaled != 0.47 {
		t.Fatal(v, e)
	}
	for _, input := range []string{`{}`, `{"cmi":{"success_status":"ok"}}`, `{"cmi":{"progress_measure":"2"}}`, `{"cmi":{"score":{"raw":"NaN"}}}`} {
		if _, err := Decode("2004", []byte(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
