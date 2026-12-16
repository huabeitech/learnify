package task

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/xuri/excelize/v2"

	"learnify/server/internal/pkg/httpx"
)

type Row struct {
	Legacy bool
	Number int
	Values []string
}
type Sheet struct {
	Headers []string
	Rows    []Row
}

func invalid(message string) error { return httpx.NewError(httpx.CodeInvalidParam, message) }
func parse(data []byte, h Handler) (Sheet, error) {
	f, e := excelize.OpenReader(
		bytes.NewReader(data),
		excelize.Options{UnzipSizeLimit: 64 << 20, UnzipXMLSizeLimit: 4 << 20},
	)
	if e != nil {
		return Sheet{}, invalid("无法读取 Excel，请使用 .xlsx 模板")
	}
	defer f.Close()
	iter, e := f.Rows(h.SheetName)
	if e != nil {
		return Sheet{}, invalid("缺少工作表「" + h.SheetName + "」")
	}
	defer iter.Close()
	var s Sheet
	legacy := false
	oldQuestionHeader := false
	for n := 1; iter.Next(); n++ {
		cells, e := iter.Columns()
		if e != nil {
			return s, invalid("无法读取工作表")
		}
		if n == 1 {
			legacy = h.Kind == "question" && len(cells) > 4 && cells[4] == "选项A"
		}
		if legacy && len(cells) >= 4 {
			value := ""
			if n == 1 {
				value = "知识点"
			}
			cells = append(cells, "")
			copy(cells[5:], cells[4:])
			cells[4] = value
		}
		if n == 1 && h.Kind == "question" {
			oldQuestionHeader = len(cells) == gradingNotesColumn ||
				(len(cells) > gradingNotesColumn && cells[gradingNotesColumn] == "原始行号")
		}
		if oldQuestionHeader && len(cells) >= gradingNotesColumn {
			cells = slices.Insert(cells, gradingNotesColumn, "")
			if n == 1 {
				cells[gradingNotesColumn] = "评分要点"
			}
		}
		if n == 1 {
			if len(cells) < len(h.Headers) {
				return s, invalid("模板列不完整，请重新下载模板")
			}
			for i, v := range h.Headers {
				if cells[i] != v {
					return s, invalid(fmt.Sprintf("第 %d 列应为「%s」", i+1, v))
				}
			}
			s.Headers = h.Headers
			continue
		}
		if strings.TrimSpace(strings.Join(cells, "")) == "" {
			continue
		}
		if len(s.Rows) >= h.Limit {
			return s, invalid(fmt.Sprintf("每批最多 %d 条记录", h.Limit))
		}
		values := make([]string, len(h.Headers))
		copy(values, cells)
		s.Rows = append(s.Rows, Row{Number: n, Values: values, Legacy: legacy})
	}
	if iter.Error() != nil {
		return s, invalid("工作表损坏")
	}
	if len(s.Rows) == 0 {
		return s, invalid("工作表没有数据")
	}
	return s, nil
}
func Workbook(h Handler, rows [][]string, report bool) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	if e := f.SetSheetName("Sheet1", h.SheetName); e != nil {
		return nil, e
	}
	headers := append([]string{}, h.Headers...)
	if report {
		headers = append(headers, "原始行号", "失败原因")
	}
	for i, line := range append([][]string{headers}, rows...) {
		addr, _ := excelize.CoordinatesToCellName(1, i+1)
		if e := f.SetSheetRow(h.SheetName, addr, &line); e != nil {
			return nil, e
		}
	}
	if _, e := f.NewSheet("填写说明"); e != nil {
		return nil, e
	}
	if h.Kind == "question" {
		if err := formatQuestionWorkbook(f, h, headers); err != nil {
			return nil, err
		}
	} else {
		if e := f.SetCellStr("填写说明", "A1", h.Help); e != nil {
			return nil, e
		}
		for i, line := range append([][]string{h.Headers}, h.Examples...) {
			addr, _ := excelize.CoordinatesToCellName(1, i+3)
			if e := f.SetSheetRow("填写说明", addr, &line); e != nil {
				return nil, e
			}
		}
		for _, name := range []string{h.SheetName, "填写说明"} {
			if e := f.SetColWidth(name, "B", "B", 40); e != nil {
				return nil, e
			}
			if e := f.SetColWidth(name, "D", "D", 36); e != nil {
				return nil, e
			}
		}
	}
	b, e := f.WriteToBuffer()
	if e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
