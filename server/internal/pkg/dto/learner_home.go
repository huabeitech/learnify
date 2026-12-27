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
	PendingCourses   int        `json:"pendingCourses"`
	PendingPractices int64      `json:"pendingPractices"`
	OpenExams        int64      `json:"openExams"`
	Tasks            []HomeTask `json:"tasks"`
	Records          bool       `json:"records"`
	ServerNow        time.Time  `json:"serverNow"`
	RefreshAt        *time.Time `json:"refreshAt,omitempty"`
}
type HomeCourses struct {
	Mine  bool           `json:"mine"`
	Items []LearningItem `json:"items"`
}

type StudyDay struct {
	Day     string `json:"day"`
	Seconds int64  `json:"seconds"`
}
type LearningOverview struct {
	CompletedCourses  int64      `json:"completedCourses"`
	StudySeconds      int64      `json:"studySeconds"`
	Answered          int64      `json:"answered"`
	ValidCertificates int64      `json:"validCertificates"`
	Days              []StudyDay `json:"days"`
}
