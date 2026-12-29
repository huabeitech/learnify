package dto

import (
	"encoding/json"
	"learnify/server/internal/pkg/enums"
	"time"

	"learnify/server/internal/pkg/scorm"
)

type ScormPackage struct {
	CoursewareID       *uint64                  `json:"coursewareId,omitempty"`
	CoursewareRevision int                      `json:"coursewareRevision,omitempty"`
	ID                 uint64                   `json:"id"`
	Title              string                   `json:"title"`
	Name               string                   `json:"name"`
	Size               int64                    `json:"size"`
	Version            string                   `json:"version"`
	Status             enums.ScormPackageStatus `json:"status"`
	Error              string                   `json:"error,omitempty"`
	Items              []scorm.Item             `json:"items"`
}
type ScormResult struct {
	Title       string                `json:"title"`
	Previous    bool                  `json:"previous"`
	Completion  enums.ScormCompletion `json:"completion"`
	Success     enums.ScormSuccess    `json:"success"`
	Score       *float64              `json:"score"`
	Max         *float64              `json:"max"`
	CompletedAt *time.Time            `json:"completedAt"`
}
type ScormSave struct {
	Session  string          `json:"session"`
	Revision uint64          `json:"revision"`
	Data     json.RawMessage `json:"data"`
}
type ScormLaunch struct {
	URL      string          `json:"url"`
	Session  string          `json:"session"`
	Revision uint64          `json:"revision"`
	Item     string          `json:"item"`
	Data     json.RawMessage `json:"data,omitempty"`
	Review   bool            `json:"review"`
}

type LaunchScormRequest struct {
	Package uint64 `json:"packageId"`
	Item    string `json:"item"`
	Origin  string `json:"origin"`
}
