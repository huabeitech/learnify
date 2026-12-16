package storage

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"learnify/server/internal/config"
)

func TestObjectKeys(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		env    string
		opts   UploadOptions
		prefix string
	}{
		{"development", UploadOptions{UserAvatar, 0, "png"}, "dev/user/avatar/"},
		{"dev", UploadOptions{CourseCover, 7, "jpg"}, "dev/course/cover/7/"},
		{"testing", UploadOptions{CourseMaterial, 7, "pdf"}, "test/course/material/7/"},
		{"test", UploadOptions{QuestionImport, 7, "XLSX"}, "test/question/import/7/"},
		{"production", UploadOptions{PaperImport, 7, "docx"}, "prod/paper/import/7/"},
		{"prod", UploadOptions{PaperImport, 7, "txt"}, "prod/paper/import/7/"},
	} {
		config.SetCurrent(&config.Config{AppEnv: tc.env})
		key, err := tc.opts.key(now)
		id, ok := strings.CutPrefix(key, tc.prefix+"2026/03/")
		id, extOK := strings.CutSuffix(id, "."+strings.ToLower(tc.opts.Extension))
		if err != nil || !ok || !extOK || uuid.Validate(id) != nil {
			t.Errorf("%s: %q, %v", tc.env, key, err)
		}
	}
	config.SetCurrent(&config.Config{AppEnv: "staging"})
	if _, _, err := Default(); err == nil {
		t.Fatal("unknown environment accepted")
	}
	config.SetCurrent(&config.Config{AppEnv: "test"})
	for _, opts := range []UploadOptions{
		{UserAvatar, 1, "png"}, {CourseCover, 0, "jpg"}, {CourseMaterial, 7, "exe"},
		{PaperImport, 7, "../pdf"}, {"../bad", 7, "pdf"},
	} {
		if _, err := opts.key(now); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
}

func TestRejectForeignAndUnsafeKeys(t *testing.T) {
	config.SetCurrent(&config.Config{AppEnv: "dev"})
	for _, store := range []Store{local{t.TempDir()}, &ossStore{}} {
		for _, key := range []string{"prod/user/a", "test/a", "dev/../prod/a", "dev//a", "/dev/a", "dev/..\\a", "a"} {
			ctx := t.Context()
			if err := store.Write(ctx, key, nil); err == nil {
				t.Errorf("write accepted %q", key)
			}
			if _, err := store.Open(ctx, key); err == nil {
				t.Errorf("open accepted %q", key)
			}
			if err := store.Delete(ctx, key); err == nil {
				t.Errorf("delete accepted %q", key)
			}
		}
	}
}
