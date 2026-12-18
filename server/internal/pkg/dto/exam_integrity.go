package dto

import "time"

type ExamIntegrity struct {
	ShuffleQuestions bool          `json:"shuffleQuestions"`
	ShuffleOptions   bool          `json:"shuffleOptions"`
	Watermark        bool          `json:"watermark"`
	Switching        *SwitchPolicy `json:"switching"`
}

type SwitchPolicy struct {
	Seconds int    `json:"seconds"`
	Limit   int    `json:"limit"`
	Action  string `json:"action"`
}

type ExamWindowRequest struct {
	Action         string `json:"action"`
	Version        int    `json:"version"`
	EventID        string `json:"eventId"`
	Position       int    `json:"position"`
	DurationMillis int64  `json:"durationMillis"`
}

type ExamWindowState struct {
	State   string `json:"state"`
	Version int    `json:"version"`
	Count   int    `json:"count"`
}

type IntegrityDecision struct {
	Revision int    `json:"revision"`
	Decision string `json:"decision"`
	Note     string `json:"note"`
}

type ExamEvent struct {
	Kind           string    `json:"kind"`
	Position       int       `json:"position"`
	At             time.Time `json:"at"`
	DurationMillis *int64    `json:"durationMillis"`
	Decision       string    `json:"decision"`
	Note           string    `json:"note"`
	ActorName      string    `json:"actorName"`
}

type ExamIntegrityDetail struct {
	Policy        ExamIntegrity `json:"policy"`
	TraceCode     string        `json:"traceCode"`
	Count         int           `json:"count"`
	TotalMillis   int64         `json:"totalMillis"`
	LongestMillis int64         `json:"longestMillis"`
	Status        string        `json:"status"`
	Revision      int           `json:"revision"`
	Cleared       bool          `json:"cleared"`
	Own           bool          `json:"own"`
	Events        []ExamEvent   `json:"events"`
}
