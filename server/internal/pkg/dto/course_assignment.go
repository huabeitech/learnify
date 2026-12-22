package dto

import "time"

type AssignmentFields struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DeadlineAt  *time.Time `json:"deadlineAt"`
}

type AssignmentInput struct {
	AssignmentFields
	CourseID uint64       `json:"courseId"`
	Audience ExamAudience `json:"audience"`
}

type Assignment struct {
	AssignmentFields
	ID          uint64     `json:"id"`
	CourseID    uint64     `json:"courseId"`
	CourseTitle string     `json:"courseTitle"`
	CreatedAt   time.Time  `json:"createdAt"`
	RevokedAt   *time.Time `json:"revokedAt,omitempty"`
	Total       int64      `json:"total"`
	ExamReady   int64      `json:"examReady"`
	Started     int64      `json:"started"`
	Completed   int64      `json:"completed"`
}

type AssignmentMember struct {
	LearningProgress
	ID                     uint64     `json:"id"`
	Name                   string     `json:"name"`
	DepartmentName         string     `json:"departmentName"`
	EnrollmentID           uint64     `json:"enrollmentId"`
	EnrolledAt             *time.Time `json:"enrolledAt,omitempty"`
	LastOpenedAt           *time.Time `json:"lastOpenedAt,omitempty"`
	LastOpenedChapterTitle string     `json:"lastOpenedChapterTitle,omitempty"`
}

type AssignmentPreview struct {
	Names     []string `json:"names"`
	Total     int      `json:"total"`
	Existing  int      `json:"existing"`
	Completed int      `json:"completed"`
}

type CourseRequirement struct {
	CourseID uint64 `json:"courseId"`
	AssignmentFields
}
