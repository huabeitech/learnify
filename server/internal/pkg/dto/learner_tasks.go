package dto

// LearnerTaskGroup selects a section of a learner's task list.
type LearnerTaskGroup string

const (
	LearnerTaskActive LearnerTaskGroup = "active"
	LearnerTaskOther  LearnerTaskGroup = "other"
)
