package model

import "github.com/google/uuid"

// Models registers all persistent models managed by GORM AutoMigrate.
var Models = []any{
	&Invitation{}, &RegistrationChallenge{}, &ServiceRequest{},
	&AccountActivation{}, &MailRecord{}, &MailAttempt{},
	&Plan{}, &OrganizationEntitlement{}, &EntitlementChange{}, &CreditGrant{}, &TokenUsage{}, &AIModelRate{}, &CreditEntry{},
	&Organization{}, &PlatformOperationLog{},
	&Migration{},
	&User{},
	&Role{},
	&Permission{},
	&UserRole{},
	&RolePermission{},
	&LoginSession{},
	&OrganizationLoginProvider{},
	&UserExternalIdentity{},
	&ExternalLoginChallenge{},
	&LoginCredentialLog{},
	&Department{},
	&Attachment{},
	&Certificate{}, &CertificateRule{}, &CertificateIssue{},
	&Course{},
	&CourseCategory{},
	&CourseAssignment{}, &CourseAssignmentMember{},
	&CourseDraft{},
	&CoursewareTurn{}, &Courseware{}, &CoursewareAsset{},
	&CourseScormPackage{}, &CourseScormProgress{},
	&CourseChapter{}, &CourseEnrollment{}, &CourseChapterProgress{}, &DailyStudy{}, &CourseReadingPosition{},
	&AIWorker{}, &AITask{}, &AITaskRun{}, &AITaskOperation{}, &AITaskEvent{}, &AIWorkspace{}, &AIWorkspaceFile{}, &AIWorkspaceState{}, &QuestionAsset{},
	&PaperImport{}, &PaperImportSource{}, &PaperImportItem{},
	&QuestionGeneration{}, &QuestionGenerationItem{}, &QuestionGenerationTurn{},
	&ImportTask{}, &ImportTaskItem{},
	&Question{},
	&KnowledgePoint{},
	&QuestionKnowledgePoint{},
	&Practice{},
	&PracticeItem{},
	&PracticeAudience{},
	&PracticeProgress{},
	&PracticeAnswer{},
	&QuestionFavorite{},
	&QuestionMistake{},
	&QuestionOption{},
	&PaperCategory{},
	&Paper{},
	&PaperVersion{},
	&PaperItem{},
	&Exam{},
	&ExamAudience{},
	&ExamParticipant{},
	&ExamRule{},
	&ExamSourceQuestion{},
	&ExamPaper{},
	&ExamPaperItem{},
	&ExamAttempt{},
	&ExamEvent{},
}

func assignUUIDv7(id *string) error {
	if *id != "" {
		return nil
	}
	value, err := uuid.NewV7()
	if err != nil {
		return err
	}
	*id = value.String()
	return nil
}
