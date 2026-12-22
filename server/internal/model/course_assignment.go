package model

import "time"

type CourseAssignment struct {
	ID             uint64     `gorm:"primaryKey"`                                                                                      // 指派任务ID
	OrganizationID uint64     `gorm:"not null;index:idx_assignment_course;index:idx_assignment_created;index:idx_assignment_deadline"` // 所属单位ID
	CourseID       uint64     `gorm:"not null;index:idx_assignment_course"`                                                            // 课程ID
	Title          string     `gorm:"not null"`                                                                                        // 任务名称
	Description    string     // 学习要求
	DeadlineAt     *time.Time `gorm:"index:idx_assignment_deadline"` // 学习截止时间
	RevokedAt      *time.Time // 撤销时间
	RevokedBy      *string    `gorm:"type:uuid"`                    // 撤销人ID
	CreatedBy      string     `gorm:"type:uuid;not null"`           // 指派人ID
	CreatedAt      time.Time  `gorm:"index:idx_assignment_created"` // 指派时间
	UpdatedAt      time.Time  // 更新时间
}

type CourseAssignmentMember struct {
	ID             uint64     `gorm:"primaryKey"`                                                                    // 名单记录ID
	OrganizationID uint64     `gorm:"not null;uniqueIndex:uk_assignment_member;index:idx_assigned_user"`             // 所属单位ID
	AssignmentID   uint64     `gorm:"not null;uniqueIndex:uk_assignment_member;index:idx_assigned_user,priority:30"` // 指派任务ID
	UserID         string     `gorm:"type:uuid;not null;uniqueIndex:uk_assignment_member;index:idx_assigned_user"`   // 学员ID
	DisplayName    string     `gorm:"not null"`                                                                      // 加入时的姓名
	DepartmentID   *uint64    // 加入时的部门ID
	DepartmentName *string    // 加入时的部门名称
	CreatedBy      string     `gorm:"type:uuid;not null"` // 添加人ID
	CreatedAt      time.Time  // 加入时间
	RemovedBy      *string    `gorm:"type:uuid"` // 移除人ID
	RemovedAt      *time.Time // 移除时间
}
