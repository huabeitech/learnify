package dto

import "time"

type Workbench struct {
	Totals   map[string]int64 `json:"totals"`
	Courses  []CourseListItem `json:"courses"`
	Schedule []ScheduleItem   `json:"schedule"`
	Events   []TrainingEvent  `json:"events"`
}
type ScheduleItem struct {
	Kind      string     `json:"kind"`
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	At        *time.Time `json:"at"`
	Scheduled bool       `json:"scheduled"`
	Total     int64      `json:"total"`
	Done      int64      `json:"done"`
	Questions int64      `json:"questions"`
}
type TrainingEvent struct {
	Kind  string    `json:"kind"`
	Name  string    `json:"name"`
	Title string    `json:"title"`
	At    time.Time `json:"at"`
}
