package paperimport

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// A short text-only document needs no conversion. Preserve runs verbatim and
// leave numbering, math, tables and other layout-dependent content to Writer.
func WordText(z *zip.Reader) (string, bool) {
	r, err := z.Open("word/document.xml")
	if err != nil {
		return "", false
	}
	defer r.Close()
	decoder := xml.NewDecoder(io.LimitReader(r, 16<<20))
	var buf strings.Builder
	plain := true
	for buf.Len() <= 24000 {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return strings.TrimSpace(buf.String()), plain
		}
		if err != nil {
			break
		}
		switch tag := token.(type) {
		case xml.StartElement:
			switch tag.Name.Local {
			case "t":
				var value string
				if err = decoder.DecodeElement(&value, &tag); err != nil {
					return "", false
				}
				buf.WriteString(value)
			case "tab":
				buf.WriteByte('\t')
			case "br", "cr":
				buf.WriteByte('\n')
			case "tbl", "oMath", "drawing", "pict", "object", "fldChar", "sym", "vertAlign",
				"altChunk", "numPr", "headerReference", "footerReference", "footnoteReference":
				plain = false
			}
		case xml.EndElement:
			if tag.Name.Local == "p" {
				buf.WriteByte('\n')
			}
		}
	}
	return "", false
}

func InspectWord(data []byte) (string, bool, error) {
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return "", false, errors.New("无法打开 Word 文件")
	}
	var expanded uint64
	for _, entry := range z.File {
		if entry.UncompressedSize64 > 64<<20 || len(z.File) > 4096 {
			return "", false, errors.New("文档超出资源限制")
		}
		expanded += entry.UncompressedSize64
		if expanded > 96<<20 || strings.Contains(strings.ToLower(entry.Name), "vbaproject") {
			return "", false, errors.New("Word 文件过大或包含宏")
		}
	}

	text, plain := WordText(z)

	return text, plain && text != "", nil
}
