package dto

import "time"

type HomeTask struct {
	ExamState  string     `json:"examState,omitempty"`
	Kind       string     `json:"kind"`
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	At         *time.Time `json:"at"`
	Scheduled  bool       `json:"scheduled,omitempty"`
	AttemptID  string     `json:"attemptId,omitempty"`
	AttemptNo  int        `json:"attemptNo,omitempty"`
	Duration   *int       `json:"duration,omitempty"`
	Started    bool       `json:"started,omitempty"`
	AllowStudy bool       `json:"allowStudy,omitempty"`
	Count      int64      `json:"count"`
	Answered   int64      `json:"answered"`
}
type HomeSchedule struct {
	Tasks     []HomeTask `json:"tasks"`
	Records   bool       `json:"records"`
	ServerNow time.Time  `json:"serverNow"`
	RefreshAt *time.Time `json:"refreshAt,omitempty"`
}
type HomeCourses struct {
	Mine  bool           `json:"mine"`
	Items []LearningItem `json:"items"`
}
