package task

import (
	"encoding/json"
	"fmt"

	"strings"

	"gorm.io/gorm"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/services"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

const gradingNotesColumn = 5 + 26 // after the knowledge point and option columns

var Questions = func() Handler {
	headers := []string{"题型", "题干", "正确答案", "解析", "知识点"}
	for c := 'A'; c <= 'Z'; c++ {
		headers = append(headers, "选项"+string(c))
	}
	headers = append(headers, "评分要点")
	essayExample := make([]string, len(headers))
	copy(essayExample, []string{"问答", "简述交接班记录应包含的内容。", "记录当前进度、责任人和待办事项。"})
	essayExample[gradingNotesColumn] = "进度、责任人、待办事项各占三分之一。"
	return Handler{
		Kind:       "question",
		SheetName:  "试题",
		Mode:       "per_item",
		Permission: constant.PermissionTrainingContent,
		Help:       "每行一题。选项从 A 起连续填写，知识点可留空，多个用分号分隔；同名知识点填写完整路径，如 安全/消防。",
		Version:    1,
		Limit:      500,
		Headers:    headers,
		Save:       saveQuestion,
		Examples: [][]string{
			{"单选", "一天有多少小时？", "B", "一天有 24 小时。", "", "12", "24"},
			{"多选", "哪些是偶数？", "AC", "2 和 4 可以被 2 整除。", "", "2", "3", "4"},
			{"判断", "地球绕太阳公转。", "A", "地球是太阳系行星。", "", "正确", "错误"},
			essayExample,
		},
	}
}()

type QuestionOptions struct {
	KnowledgePointIDs []uint64 `json:"knowledgePointIds"`
}

func saveQuestion(db *gorm.DB, user, options string, row Row) error {
	var o QuestionOptions
	if e := json.Unmarshal([]byte(options), &o); e != nil {
		return e
	}
	v := row.Values
	q := dto.Question{
		Stem:              questioncontent.FromText(strings.TrimSpace(v[1])),
		Explanation:       questioncontent.FromText(strings.TrimSpace(v[3])),
		KnowledgePointIDs: o.KnowledgePointIDs,
	}
	kindLabel := strings.TrimSuffix(strings.TrimSpace(v[0]), "题")
	for _, kind := range qkind.QuestionKindValues {
		// Blank insertion requires the interactive question editor.
		if kind == qkind.QuestionKindFillBlank {
			continue
		}
		if qkind.GetQuestionKindLabel(kind) == kindLabel {
			q.Kind = kind
			break
		}
	}
	if q.Kind == "" {
		return invalid("题型须为单选、多选、判断或问答")
	}
	if q.Kind == qkind.QuestionKindEssay {
		q.AnswerKey.Reference = questioncontent.FromText(strings.TrimSpace(v[2]))
		q.GradingNotes = questioncontent.FromText(strings.TrimSpace(v[gradingNotesColumn]))
		for _, option := range v[5:gradingNotesColumn] {
			if strings.TrimSpace(option) != "" {
				return invalid("问答题的选项须留空")
			}
		}
	} else {
		if strings.TrimSpace(v[gradingNotesColumn]) != "" {
			return invalid("仅问答题可以设置评分要点")
		}
		if err := importChoices(&q, v); err != nil {
			return err
		}
	}
	if !row.Legacy {
		ids, err := resolvePoints(db, v[4])
		if err != nil {
			return err
		}
		q.KnowledgePointIDs = ids
	}
	return services.QuestionService.Import(services.NewScope(db, user), q)
}

func importChoices(q *dto.Question, v []string) error {
	answers := strings.ToUpper(
		strings.NewReplacer(",", "", "，", "", " ", "").Replace(strings.TrimSpace(v[2])),
	)
	last := gradingNotesColumn - 1
	for last >= 5 && strings.TrimSpace(v[last]) == "" {
		last--
	}
	var problems []string
	if q.Stem.Text() == "" {
		problems = append(problems, "题干不能为空")
	}
	if last < 6 {
		problems = append(problems, "至少填写两个选项")
	}
	for i := 5; i <= last; i++ {
		letter := rune('A' + i - 5)
		value := strings.TrimSpace(v[i])
		if value == "" {
			problems = append(problems, fmt.Sprintf("选项 %c 为空", letter))
		}
		correct := strings.ContainsRune(answers, letter)
		ref := uint64(i - 4)
		q.Options = append(
			q.Options,
			dto.Choice{ClientID: ref, Content: questioncontent.FromText(value)},
		)
		if correct {
			q.AnswerKey.OptionIDs = append(q.AnswerKey.OptionIDs, ref)
		}
	}
	for _, a := range answers {
		if a < 'A' || int(a-'A') >= len(q.Options) || strings.Count(answers, string(a)) > 1 {
			problems = append(problems, "答案含重复或不存在的选项")
			break
		}
	}
	if answers == "" && strings.TrimSpace(v[2]) != "" {
		problems = append(problems, "答案须填写选项字母或留空")
	} else if q.Kind == qkind.QuestionKindMultipleChoice && len(answers) == 1 {
		problems = append(problems, "多选至少填写两个答案")
	} else if q.Kind != qkind.QuestionKindMultipleChoice && len(answers) > 1 {
		problems = append(problems, "单选和判断须填写一个答案")
	}
	if len(problems) > 0 {
		return invalid(strings.Join(problems, "；"))
	}
	return nil
}
