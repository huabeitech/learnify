package agentapi

import (
	"bytes"
	"image/jpeg"

	kind "learnify/shared/question/enums"
)

// Activity contains display-safe milestones, never prompts, model reasoning or tool payloads.
type Activity struct {
	Thumbnail []byte         `json:"thumbnail,omitempty"`
	Kinds     map[string]int `json:"kinds,omitempty"`
	Targets   map[string]int `json:"targets,omitempty"`
	Code      ActivityCode   `json:"code"`
	Count     int            `json:"count,omitempty"`
	Draft     []string       `json:"draft,omitempty"`
}

func (a Activity) Valid() bool {
	if a.Count < 0 || a.Count > 10000000 || len(a.Draft) > 50 {
		return false
	}
	if len(a.Thumbnail) > 0 {
		if a.Code != ActivityCodeImages || len(a.Thumbnail) > 16<<10 {
			return false
		}
		c, err := jpeg.DecodeConfig(bytes.NewReader(a.Thumbnail))
		if err != nil || c.Width > 144 || c.Height > 144 {
			return false
		}
	}
	for _, counts := range []map[string]int{a.Kinds, a.Targets} {
		for key, n := range counts {
			if a.Code != ActivityCodeQuestions || !kind.IsValidQuestionKind(key) || n < 0 ||
				n > 10000 {
				return false
			}
		}
	}
	for _, s := range a.Draft {
		if len(s) > 480 {
			return false
		}
	}
	if len(a.Draft) > 0 && a.Code != ActivityCodeQuestions && a.Code != ActivityCodeSections {
		return false
	}
	_, valid := activityCodeLabelMap[a.Code]
	return valid
}

type ActivityCode string

const (
	ActivityCodeReading       ActivityCode = "reading"
	ActivityCodePlanning      ActivityCode = "planning"
	ActivityCodeChecking      ActivityCode = "checking"
	ActivityCodeRepair        ActivityCode = "repair"
	ActivityCodeRetry         ActivityCode = "retry"
	ActivityCodeResponse      ActivityCode = "response"
	ActivityCodeReceived      ActivityCode = "received"
	ActivityCodeToolError     ActivityCode = "tool_error"
	ActivityCodeQuestions     ActivityCode = "questions"
	ActivityCodeSections      ActivityCode = "sections"
	ActivityCodeImages        ActivityCode = "images"
	ActivityCodeVerified      ActivityCode = "verified"
	ActivityCodeReadFile      ActivityCode = "read_file"
	ActivityCodeReadImage     ActivityCode = "read_image"
	ActivityCodeGenerateImage ActivityCode = "generate_image"
	ActivityCodeListFiles     ActivityCode = "list_files"
	ActivityCodeWriteFile     ActivityCode = "write_file"
	ActivityCodeEditFile      ActivityCode = "edit_file"
)

var activityCodeLabelMap = map[ActivityCode]string{
	ActivityCodeReading:       "正在读取资料",
	ActivityCodePlanning:      "正在分析需求",
	ActivityCodeChecking:      "正在校验作品",
	ActivityCodeRepair:        "正在根据检查结果修复",
	ActivityCodeRetry:         "模型暂未响应，准备重试",
	ActivityCodeResponse:      "正在接收模型输出",
	ActivityCodeReceived:      "已收到模型回复",
	ActivityCodeToolError:     "操作未完成",
	ActivityCodeQuestions:     "题目草稿",
	ActivityCodeSections:      "课件标题",
	ActivityCodeImages:        "当前图片",
	ActivityCodeVerified:      "试学通过",
	ActivityCodeReadFile:      "已读取文件",
	ActivityCodeReadImage:     "已查看图片",
	ActivityCodeGenerateImage: "已生成插图",
	ActivityCodeListFiles:     "已查看资料清单",
	ActivityCodeWriteFile:     "已写入内容",
	ActivityCodeEditFile:      "已调整内容",
}
