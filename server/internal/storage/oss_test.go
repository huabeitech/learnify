package storage

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"learnify/server/internal/config"
)

func TestOSSStorageWithExistingLocalFiles(t *testing.T) {
	var mu sync.Mutex
	objects := make(map[string][]byte)
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); !strings.HasPrefix(auth, "OSS4-HMAC-SHA256 ") ||
			!strings.Contains(auth, "Credential=test-id/") {
			t.Error("OSS request was not signed with the configured AccessKey ID")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			data, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			objects[r.URL.Path] = data
		case http.MethodHead:
			data, exists := objects[r.URL.Path]
			if !exists {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		case http.MethodGet:
			data, exists := objects[r.URL.Path]
			if !exists {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			http.ServeContent(w, r, "object", time.Time{}, bytes.NewReader(data))
		case http.MethodDelete:
			delete(objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer endpoint.Close()

	cfg := config.Config{AppEnv: "test", Storage: config.StorageConfig{
		Provider: Local,
		Local:    config.LocalStorageConfig{Dir: t.TempDir()},
		OSS: config.OSSStorageConfig{
			Region: "cn-hangzhou", Bucket: "learnify", Endpoint: endpoint.URL, CNAME: true,
			AccessID: "test-id", AccessSecret: "test-secret",
		},
	}}
	config.SetCurrent(&cfg)
	ctx := t.Context()
	existing, err := Upload(
		ctx,
		[]byte("local file"),
		UploadOptions{Purpose: UserAvatar, Extension: "png"},
	)
	if err != nil {
		t.Fatal(err)
	}

	ossConfig := cfg
	ossConfig.Storage.Provider = OSS
	config.SetCurrent(&ossConfig)
	uploaded, err := Upload(
		ctx,
		[]byte("OSS file"),
		UploadOptions{Purpose: UserAvatar, Extension: "png"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if existing.Provider != Local || uploaded.Provider != OSS {
		t.Fatalf("unexpected providers: %q and %q", existing.Provider, uploaded.Provider)
	}
	assertContent := func(loc Location, want string) {
		t.Helper()
		body, err := loc.Open(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer body.Close()
		got, err := io.ReadAll(body)
		if err != nil || string(got) != want {
			t.Fatalf("read %q, want %q, error = %v", got, want, err)
		}
	}
	assertContent(existing, "local file")
	assertContent(uploaded, "OSS file")
	for _, location := range []Location{uploaded, existing} {
		file, err := location.OpenSeekable(ctx)
		if err != nil {
			t.Fatal(err)
		}
		size, err := file.Seek(-4, io.SeekEnd)
		if err != nil || size < 1 {
			t.Fatalf("seek: %v %v", size, err)
		}
		b := make([]byte, 4)
		_, err = io.ReadFull(file, b)
		file.Close()
		if err != nil || string(b) != "file" {
			t.Fatalf("range: %s %v", b, err)
		}
	}
	remote, e := Reserve(
		UploadOptions{Purpose: AgentWorkspace, OrganizationID: 1, Extension: "png"},
	)
	if e != nil {
		t.Fatal(e)
	}
	if e = existing.CopyTo(ctx, remote, 10); e != nil {
		t.Fatal(e)
	}
	assertContent(remote, "local file")
	localCopy, e := Reserve(
		UploadOptions{Purpose: AgentWorkspace, OrganizationID: 1, Extension: "png"},
	)
	if e != nil {
		t.Fatal(e)
	}
	localCopy.Provider = Local
	if e = remote.CopyTo(ctx, localCopy, 9); e == nil {
		t.Fatal("accepted oversize copy")
	}
	if e = remote.CopyTo(ctx, localCopy, 10); e != nil {
		t.Fatal(e)
	}
	assertContent(localCopy, "local file")
	if e = remote.Delete(ctx); e != nil {
		t.Fatal(e)
	}

	config.SetCurrent(&cfg)
	assertContent(uploaded, "OSS file")
	for range 2 {
		if err := uploaded.Delete(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if body, err := uploaded.Open(ctx); !errors.Is(err, fs.ErrNotExist) {
		if body != nil {
			_ = body.Close()
		}
		t.Fatalf("open after delete = %v, want fs.ErrNotExist", err)
	}
}
