package dto

type FinalExamConfig struct {
	PaperID          uint64 `json:"paperId"`
	PaperVersionID   uint64 `json:"paperVersionId"`
	DurationSeconds  int    `json:"durationSeconds"`
	PassScore        int    `json:"passScore"`
	MaxAttempts      int    `json:"maxAttempts"`
	AIGrading        bool   `json:"aiGrading"`
	ShuffleQuestions bool   `json:"shuffleQuestions"`
	ShuffleOptions   bool   `json:"shuffleOptions"`
}

type FinalExam struct {
	ID              string `json:"id,omitempty"`
	State           string `json:"state"`
	TotalScore      int    `json:"totalScore"`
	PassScore       int    `json:"passScore"`
	MaxAttempts     int    `json:"maxAttempts"`
	DurationSeconds int    `json:"durationSeconds"`
	Attempts        int    `json:"attempts"`
	ActiveID        string `json:"activeId,omitempty"`
	Score           *int   `json:"score,omitempty"`
}
type FinalPaper struct {
	ID        uint64 `json:"id"`
	VersionID uint64 `json:"versionId"`
	VersionNo int    `json:"versionNo"`
	Name      string `json:"name"`
	Count     int    `json:"count"`
	Total     int    `json:"total"`
	AITotal   int    `json:"aiTotal"`
}
