package params

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

func TestReadJSONAcceptsBodyOver16MiB(t *testing.T) {
	const payloadSize = 16 << 20
	body := `"` + strings.Repeat("a", payloadSize) + `"`
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

	var value string
	if err := ReadJSON(c, &value); err != nil {
		t.Fatal(err)
	}
	if len(value) != payloadSize {
		t.Fatalf("decoded %d bytes, want %d", len(value), payloadSize)
	}
}

func newTestQuery(values url.Values) QueryParams {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/?"+values.Encode(), nil)
	return NewQueryParams(c)
}

func TestPage(t *testing.T) {
	page, err := newTestQuery(nil).Page()
	if err != nil || page.Page != 1 || page.PageSize != 10 {
		t.Fatalf("default page=%+v err=%v", page, err)
	}
	page, err = newTestQuery(nil).PageWithDefault(20)
	if err != nil || page.Page != 1 || page.PageSize != 20 {
		t.Fatalf("overridden default page=%+v err=%v", page, err)
	}
	page, err = newTestQuery(url.Values{"page": {"2"}, "pageSize": {"50"}}).Page()
	if err != nil || page.Page != 2 || page.PageSize != 50 || page.Offset() != 50 {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	for _, values := range []url.Values{
		{"page": {"0"}}, {"page": {""}}, {"page": {"invalid"}},
		{"pageSize": {"101"}}, {"pageSize": {"-1"}},
	} {
		if _, err := newTestQuery(values).Page(); err == nil {
			t.Fatalf("expected invalid page error for %v", values)
		}
	}
}

func TestReadFilters(t *testing.T) {
	var id uint64
	filter := Filter("id", &id, PositiveUint64("ID 无效"))
	query := newTestQuery(url.Values{"id": {"18446744073709551615"}, "unknown": {"invalid"}})
	if err := query.ReadFilters(filter); err != nil || id != ^uint64(0) {
		t.Fatalf("id=%d err=%v", id, err)
	}
	query = newTestQuery(url.Values{"id": {""}})
	if err := query.ReadFilters(filter.IgnoringEmpty()); err != nil {
		t.Fatal(err)
	}
	err := query.ReadFilters(filter)
	if code, ok := err.(*httpx.CodeError); !ok || code.Code != httpx.CodeInvalidParam ||
		code.Message != "ID 无效" {
		t.Fatalf("unexpected error: %v", err)
	}
}
