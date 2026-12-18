package enums

type ExamAudienceTargetType string

const (
	ExamAudienceTargetTypeAll        ExamAudienceTargetType = "all"
	ExamAudienceTargetTypeDepartment ExamAudienceTargetType = "department"
	ExamAudienceTargetTypeUser       ExamAudienceTargetType = "user"
)

var examAudienceTargetTypeLabelMap = map[ExamAudienceTargetType]string{
	ExamAudienceTargetTypeAll:        "全员",
	ExamAudienceTargetTypeDepartment: "部门",
	ExamAudienceTargetTypeUser:       "指定用户",
}

type ExamRuleType string

const (
	ExamRuleTypeFixedPaper  ExamRuleType = "fixed_paper"
	ExamRuleTypeRandomRules ExamRuleType = "random_rules"
)

var examRuleTypeLabelMap = map[ExamRuleType]string{
	ExamRuleTypeFixedPaper:  "指定试卷",
	ExamRuleTypeRandomRules: "按规则抽题",
}

type ExamAttemptStatus string

const (
	ExamAttemptStatusInProgress ExamAttemptStatus = "in_progress"
	ExamAttemptStatusSubmitted  ExamAttemptStatus = "submitted"
)

var examAttemptStatusLabelMap = map[ExamAttemptStatus]string{
	ExamAttemptStatusInProgress: "作答中",
	ExamAttemptStatusSubmitted:  "已交卷",
}

type ExamSubmitType string

const (
	ExamSubmitTypeManual  ExamSubmitType = "manual"
	ExamSubmitTypeForced  ExamSubmitType = "forced"
	ExamSubmitTypeTimeout ExamSubmitType = "timeout"
)

var examSubmitTypeLabelMap = map[ExamSubmitType]string{
	ExamSubmitTypeManual:  "主动交卷",
	ExamSubmitTypeForced:  "切屏强制交卷",
	ExamSubmitTypeTimeout: "到期自动交卷",
}
