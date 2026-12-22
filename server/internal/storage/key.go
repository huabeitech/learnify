package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"learnify/server/internal/config"

	"github.com/google/uuid"
)

type Purpose string

const (
	AgentWorkspace Purpose = "ai/workspace"
	UserAvatar     Purpose = "user/avatar"
	CourseScorm    Purpose = "course/scorm"
	CourseCover    Purpose = "course/cover"
	CourseMaterial Purpose = "course/material"
	QuestionImport Purpose = "question/import"
	PaperImport    Purpose = "paper/import"
)

type UploadOptions struct {
	Purpose        Purpose
	OrganizationID uint64
	Extension      string
}

func environment() (string, error) {
	switch strings.ToLower(strings.TrimSpace(config.Current().AppEnv)) {
	case "development", "dev":
		return "dev", nil
	case "test", "testing":
		return "test", nil
	case "production", "prod":
		return "prod", nil
	default:
		return "", fmt.Errorf("unsupported APP_ENV %q", config.Current().AppEnv)
	}
}

// Prefix scopes object lookups to the active storage environment and purpose.
func (p Purpose) Prefix(organizationID uint64) (string, error) {
	env, err := environment()
	if err != nil {
		return "", err
	}
	prefix := env + "/" + string(p) + "/"
	if organizationID != 0 {
		prefix += fmt.Sprintf("%d/", organizationID)
	}
	return prefix, nil
}

func (o UploadOptions) key(now time.Time) (string, error) {
	prefix, err := o.Purpose.Prefix(o.OrganizationID)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(o.Extension)
	valid := false
	switch o.Purpose {
	case UserAvatar:
		valid = ext == "png"
	case CourseScorm:
		valid = ext == "zip"
	case CourseCover:
		valid = ext == "jpg"
	case CourseMaterial:
		valid = ext == "pdf" || ext == "docx"
	case QuestionImport:
		valid = ext == "xlsx"
	case AgentWorkspace:
		valid = ext == "png" || ext == "jpg" || ext == "txt" || ext == "json" || ext == "pdf" ||
			ext == "docx"
	case PaperImport:
		valid = ext == "pdf" || ext == "docx" || ext == "txt"
	}
	if !valid || (o.Purpose == UserAvatar) != (o.OrganizationID == 0) {
		return "", errors.New("invalid upload purpose, organization or extension")
	}
	return prefix + now.Format("2006/01") + "/" + uuid.NewString() + "." + ext, nil
}

func validateKey(key string) error {
	env, err := environment()
	if err != nil {
		return err
	}
	if !fs.ValidPath(key) || strings.ContainsAny(key, "\\:\x00") ||
		!strings.HasPrefix(key, env+"/") {
		return errors.New("invalid storage key or environment")
	}
	return nil
}
