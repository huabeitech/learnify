package http

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"learnify/server/internal/pkg/httpx"
)

func TestRouterHTTPContract(t *testing.T) {
	router := NewRouter()
	const health = "/api/v1/system/health"
	tests := []struct {
		name, method, path string
		status, code       int
		allow              string
	}{
		{"health", http.MethodGet, health, 200, httpx.CodeOK, ""},
		{
			"learner course preview",
			http.MethodGet,
			"/api/v1/org/courses/library/1",
			401,
			httpx.CodeUnauthorized,
			"",
		},
		{
			"enrolled course detail",
			http.MethodGet,
			"/api/v1/org/courses/learning/1",
			401,
			httpx.CodeUnauthorized,
			"",
		},
		{
			"library view",
			http.MethodPost,
			"/api/v1/org/courses/library/1/views",
			401,
			httpx.CodeUnauthorized,
			"",
		},
		{
			"enrolled course view",
			http.MethodPost,
			"/api/v1/org/courses/learning/1/views",
			401,
			httpx.CodeUnauthorized,
			"",
		},
		{
			"retired course assignments",
			http.MethodPost,
			"/api/v1/org/training/courses/1/assignments",
			404,
			httpx.CodeNotFound,
			"",
		},
		{
			"retired course people",
			http.MethodGet,
			"/api/v1/org/training/course-people",
			404,
			httpx.CodeNotFound,
			"",
		},
		{"missing route", http.MethodGet, "/api/v1/missing", 404, httpx.CodeNotFound, ""},
		{"trailing slash", http.MethodGet, health + "/", 404, httpx.CodeNotFound, ""},
		{"wrong method", http.MethodPost, health, 405, httpx.CodeMethodNotAllowed, "OPTIONS, GET"},
		{"options", http.MethodOptions, health, 204, 0, "OPTIONS, GET"},
		{
			"invalid JSON",
			http.MethodPost,
			"/api/v1/org/auth/login",
			400,
			httpx.CodeInvalidParam,
			"",
		},
		{
			"protected route",
			http.MethodGet,
			"/api/v1/org/training/practices/1",
			401,
			httpx.CodeUnauthorized,
			"",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader("{"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Request-ID", "request-123")
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			if res.Code != tc.status || res.Header().Get("Allow") != tc.allow {
				t.Fatalf(
					"status=%d, allow=%q, body=%s",
					res.Code,
					res.Header().Get("Allow"),
					res.Body,
				)
			}
			if got := res.Header().Get("X-Request-ID"); got != "request-123" {
				t.Fatalf("request ID = %q", got)
			}
			if tc.status == http.StatusNoContent {
				if res.Body.Len() != 0 {
					t.Fatalf("OPTIONS returned a body: %s", res.Body)
				}
				return
			}
			assertResponseCode(t, res.Body, tc.code)
		})
	}
}

func TestRouterGzip(t *testing.T) {
	router := NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/health", nil)
	for _, encoding := range []string{"", "gzip"} {
		t.Run("Accept-Encoding="+encoding, func(t *testing.T) {
			req.Header.Set("Accept-Encoding", encoding)
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			if res.Code != http.StatusOK || res.Header().Get("Vary") != "Accept-Encoding" ||
				res.Header().
					Get("Content-Encoding") !=
					encoding || res.Header().Get("X-Request-ID") == "" {
				t.Fatalf("status=%d headers=%v", res.Code, res.Header())
			}
			var body io.Reader = res.Body
			if encoding == "gzip" {
				reader, err := gzip.NewReader(body)
				if err != nil {
					t.Fatal(err)
				}
				defer reader.Close()
				body = reader
			}
			assertResponseCode(t, body, httpx.CodeOK)
		})
	}
}

func TestExternalLoginBodyLimit(t *testing.T) {
	router := NewRouter()
	for _, sizeKnown := range []bool{true, false} {
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/org/auth/external/start",
			strings.NewReader(strings.Repeat(" ", (8<<10)+1)),
		)
		if !sizeKnown {
			req.ContentLength = -1
		}
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("known length=%t: status=%d body=%s", sizeKnown, res.Code, res.Body)
		}
		assertResponseCode(t, res.Body, httpx.CodeRequestTooLarge)
	}
}

func assertResponseCode(t *testing.T, reader io.Reader, want int) {
	t.Helper()
	var body struct {
		Code    *int            `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(reader).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Code == nil || *body.Code != want || body.Message == "" || body.Data == nil {
		t.Fatalf("expected code %d and response envelope, got %+v", want, body)
	}
}
