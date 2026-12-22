package training

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/storage"
)

func TestCourseFileRanges(t *testing.T) {
	cfg := config.Config{AppEnv: "test"}
	cfg.Storage.Local.Dir = t.TempDir()
	config.SetCurrent(&cfg)
	location, err := storage.Upload(
		t.Context(),
		[]byte("0123456789"),
		storage.UploadOptions{Purpose: storage.CourseMaterial, OrganizationID: 1, Extension: "pdf"},
	)
	if err != nil {
		t.Fatal(err)
	}
	file := &model.Attachment{
		Name:        "课件.pdf",
		ContentType: "application/pdf",
		StorageType: location.Provider,
		ObjectKey:   location.ObjectKey,
	}
	get := func(rng, condition, etag string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/pdf", nil)
		if rng != "" {
			c.Request.Header.Set("Range", rng)
		}
		if condition != "" {
			c.Request.Header.Set(condition, etag)
		}
		if err := streamCourseFile(c, file); err != nil {
			t.Fatal(err)
		}
		c.Writer.WriteHeaderNow()
		return w
	}
	full := get("", "", "")
	etag := full.Header().Get("ETag")
	if full.Code != 200 || full.Body.String() != "0123456789" || etag == "" ||
		full.Header().Get("Content-Length") != "10" ||
		full.Header().Get("Accept-Ranges") != "bytes" ||
		full.Header().Get("Cache-Control") != "private, no-cache, must-revalidate" {
		t.Fatal(full)
	}
	for _, tc := range []struct {
		span, condition, tag string
		code                 int
		body, contentRange   string
	}{
		{"bytes=2-4", "", "", 206, "234", "bytes 2-4/10"},
		{"bytes=7-", "", "", 206, "789", "bytes 7-9/10"},
		{"bytes=-2", "", "", 206, "89", "bytes 8-9/10"},
		{"bytes=8-999", "If-Match", etag, 206, "89", "bytes 8-9/10"},
		{"bytes=1-3", "If-None-Match", etag, 304, "", ""},
		{"bytes=1-3", "If-Match", `"old"`, 412, "", ""},
		{"bytes=1-3", "If-Range", `"old"`, 200, "0123456789", ""},
		{"bytes=11-", "", "", 416, "", "bytes */10"},
	} {
		w := get(tc.span, tc.condition, tc.tag)
		if w.Code != tc.code || (tc.code != 416 && w.Body.String() != tc.body) ||
			w.Header().Get("Content-Range") != tc.contentRange {
			t.Errorf("%+v: %v", tc, w)
		}
	}
}
