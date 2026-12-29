package enums

type PaperImportStatus string

const (
	PaperImportStatusQueued    PaperImportStatus = "queued"
	PaperImportStatusRunning   PaperImportStatus = "running"
	PaperImportStatusReview    PaperImportStatus = "review"
	PaperImportStatusFailed    PaperImportStatus = "failed"
	PaperImportStatusPublished PaperImportStatus = "published"
	PaperImportStatusExpired   PaperImportStatus = "expired"
)

var paperImportStatusLabelMap = map[PaperImportStatus]string{
	PaperImportStatusQueued:    "等待处理",
	PaperImportStatusRunning:   "识别中",
	PaperImportStatusReview:    "待校对",
	PaperImportStatusFailed:    "识别失败",
	PaperImportStatusPublished: "已发布",
	PaperImportStatusExpired:   "已过期",
}
