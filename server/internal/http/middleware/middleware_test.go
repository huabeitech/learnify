package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestFieldsExcludeQueryString(t *testing.T) {
	record := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/v1/org/users?access_token=secret", nil)
	context, _ := gin.CreateTestContext(record)
	context.Request = request
	context.Writer.Header().Set(requestIDHeader, "request-123")

	fields := RequestFields(context)
	joined := strings.TrimSpace(strings.Join(stringValues(fields), " "))
	if strings.Contains(joined, "secret") || strings.Contains(joined, "?") {
		t.Fatalf("request fields leaked query string: %q", joined)
	}
	if !strings.Contains(joined, "request-123") || !strings.Contains(joined, "/api/v1/org/users") {
		t.Fatalf("request fields missing correlation data: %q", joined)
	}
}

func stringValues(values []any) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = value.(string)
	}
	return result
}
