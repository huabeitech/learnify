// Package paperimport validates submitted files before they enter a workspace.
package paperimport

import (
	"archive/zip"
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const PastedName = "粘贴文本.txt"

const maxSourceBytes = 240_000

type File struct {
	Name string
	Data []byte
}

func (f File) Validate() error {
	if len(f.Data) == 0 || len(f.Data) > 10<<20 {
		return fmt.Errorf("每个文件须为 1 字节至 10 MiB")
	}
	if f.Name == PastedName {
		if !utf8.Valid(f.Data) || bytes.IndexByte(f.Data, 0) >= 0 ||
			len(bytes.TrimSpace(f.Data)) == 0 {
			return fmt.Errorf("请粘贴有效的试卷文本")
		}
		if len(f.Data) > maxSourceBytes {
			return fmt.Errorf("试卷文本超过 240000 字节，请拆分后提交")
		}
		return nil
	}
	switch strings.ToLower(filepath.Ext(f.Name)) {
	case ".pdf":
		if bytes.HasPrefix(f.Data, []byte("%PDF-")) {
			return nil
		}
	case ".docx":
		z, err := zip.NewReader(bytes.NewReader(f.Data), int64(len(f.Data)))
		if err == nil {
			for _, entry := range z.File {
				if entry.Name == "word/document.xml" && entry.UncompressedSize64 <= 16<<20 {
					return nil
				}
			}
		}
	}
	return fmt.Errorf("请选择有效的 DOCX 或 PDF 文件")
}
