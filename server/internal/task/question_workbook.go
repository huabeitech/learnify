package task

import (
	"fmt"
	"strconv"

	"github.com/xuri/excelize/v2"
)

func formatQuestionWorkbook(f *excelize.File, h Handler, headers []string) error {
	const guide = "填写说明"
	banner, e := f.NewStyle(
		&excelize.Style{
			Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 12},
			Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"18574B"}},
			Alignment: &excelize.Alignment{Vertical: "center", Indent: 1},
		},
	)
	if e != nil {
		return e
	}
	label, e := f.NewStyle(
		&excelize.Style{
			Font:      &excelize.Font{Bold: true, Color: "18574B"},
			Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E6F2EE"}},
			Alignment: &excelize.Alignment{Vertical: "center", Indent: 1},
		},
	)
	if e != nil {
		return e
	}
	body, e := f.NewStyle(
		&excelize.Style{
			NumFmt:    49,
			Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
		},
	)
	if e != nil {
		return e
	}
	last, _ := excelize.ColumnNumberToName(len(headers))
	if e = f.SetColStyle(h.SheetName, "A:"+last, body); e != nil {
		return e
	}
	if e = f.SetCellStyle(h.SheetName, "A1", last+"1", banner); e != nil {
		return e
	}
	if e = f.SetRowHeight(h.SheetName, 1, 32); e != nil {
		return e
	}
	for _, sheet := range []string{h.SheetName, guide} {
		for col, width := range map[string]float64{"A": 16, "B": 38, "C": 15, "D": 32, "E": 24} {
			if e = f.SetColWidth(sheet, col, col, width); e != nil {
				return e
			}
		}
		if e = f.SetColWidth(sheet, "F", "AF", 18); e != nil {
			return e
		}
	}
	if e = f.SetPanes(h.SheetName, &excelize.Panes{Freeze: true, XSplit: 2, YSplit: 1, TopLeftCell: "C2", ActivePane: "bottomRight"}); e != nil {
		return e
	}
	dv := excelize.NewDataValidation(true)
	dv.SetSqref("A2:A" + strconv.Itoa(h.Limit+1))
	if e = dv.SetDropList([]string{"单选", "多选", "判断", "问答"}); e != nil {
		return e
	}
	dv.SetError(excelize.DataValidationErrorStyleStop, "题型无效", "请从列表中选择题型。")
	if e = f.AddDataValidation(h.SheetName, dv); e != nil {
		return e
	}
	answer := excelize.NewDataValidation(true)
	answer.SetSqref("C2:C" + strconv.Itoa(h.Limit+1))
	answer.Type = "custom"
	letters := `SUBSTITUTE(SUBSTITUTE(SUBSTITUTE(C2,",",""),"，","")," ","")`
	answer.Formula1 = fmt.Sprintf(
		`IF(OR(C2="",$A2="问答"),TRUE,IF($A2="多选",AND(LEN(%s)>=2,LEN(%s)&lt;=26),AND(LEN(C2)=1,ISNUMBER(FIND(UPPER(C2),"ABCDEFGHIJKLMNOPQRSTUVWXYZ")))))`,
		letters,
		letters,
	)
	answer.SetInput("正确答案", "选填。无答案的客观题在考试中作答即得满分，在练习中不计入正确率。")
	answer.SetError(excelize.DataValidationErrorStyleStop, "请核对答案", "可留空。单选、判断填一个选项字母，多选至少填写两个。")
	if e = f.AddDataValidation(h.SheetName, answer); e != nil {
		return e
	}
	rules := [][]string{
		{"录入范围", fmt.Sprintf("在「试题」表第 2 行起填写，每行一道题，最多 %d 题。保留工作表名、列名和列顺序。", h.Limit)},
		{"题型与题干", "从下拉列表选择单选、多选、判断或问答。题干必填，可在单元格内换行。"},
		{"正确答案", "选填。按选项字母填写。单选、判断如 B，多选如 AC。问答题参考答案及 AF 列评分要点均选填，所有选项留空。"},
		{"解析", "所有题型均选填。"},
		{"知识点", "选填，使用本单位已有名称。多个用分号分隔，例如 安全；安全/消防。同名时填写完整路径。"},
		{"选项 A 至 Z", "选择和判断题填写 2 至 26 个选项，从 A 开始连续填写，剩余列留空。判断题也要填写选项文字。"},
		{"修正失败行", "导入记录中可下载失败数据，按「失败原因」修正后重新上传。成功题目已入库。"},
	}
	for row, title := range map[int]string{1: "试题导入填写说明", 10: "填写示例"} {
		addr := fmt.Sprintf("A%d", row)
		end := fmt.Sprintf("H%d", row)
		if e = f.MergeCell(guide, addr, end); e != nil {
			return e
		}
		if e = f.SetCellStr(guide, addr, title); e != nil {
			return e
		}
		if e = f.SetCellStyle(guide, addr, end, banner); e != nil {
			return e
		}
		if e = f.SetRowHeight(guide, row, 32); e != nil {
			return e
		}
	}
	for i, rule := range rules {
		n := strconv.Itoa(i + 2)
		if e = f.MergeCell(guide, "B"+n, "F"+n); e != nil {
			return e
		}
		if e = f.SetSheetRow(guide, "A"+n, &rule); e != nil {
			return e
		}
		if e = f.SetCellStyle(guide, "A"+n, "A"+n, label); e != nil {
			return e
		}
		if e = f.SetCellStyle(guide, "B"+n, "F"+n, body); e != nil {
			return e
		}
		if e = f.SetRowHeight(guide, i+2, 34); e != nil {
			return e
		}
	}
	for i, row := range append([][]string{h.Headers}, h.Examples...) {
		if e = f.SetSheetRow(guide, fmt.Sprintf("A%d", 11+i), &row); e != nil {
			return e
		}
		if e = f.SetRowHeight(guide, 11+i, 25); e != nil {
			return e
		}
	}
	return f.SetCellStyle(guide, "A11", "H11", label)
}
