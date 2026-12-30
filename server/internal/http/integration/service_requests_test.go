package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
)

func TestPlatformServiceRequests(t *testing.T) {
	f := newPlatformFixture(t)
	const path = "/api/v1/admin/service-requests"
	token := f.root.AccessToken
	f.call(t, "GET", path, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", path, f.tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	for _, bad := range []string{"status=bad", "kind=bad", "start=no", "start=2026-03-02&end=2026-03-01"} {
		f.call(t, "GET", path+"?"+bad, token, "", 400, httpx.CodeInvalidParam)
	}
	now := time.Date(2026, 3, 1, 16, 0, 0, 0, time.UTC)
	for i := 0; i < 13; i++ {
		row := model.ServiceRequest{
			OrganizationID: f.org.ID,
			Trial:          i != 12,
			Contact:        "张三",
			CreatedAt:      now,
		}
		if i > 0 {
			row.ResolvedAt = &now
			row.Accepted = i != 1
			row.Operator = "operator"
		}
		if err := f.db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	const orgs = "/api/v1/admin/organizations"
	f.call(t, "GET", orgs+"?status=pending", token, "", 400, httpx.CodeInvalidParam)
	for _, url := range []string{orgs, fmt.Sprintf("%s/%d", orgs, f.org.ID), fmt.Sprintf("%s/%d/billing", orgs, f.org.ID)} {
		data := f.call(t, "GET", url, token, "", 200, 0)
		if bytes.Contains(data, []byte(`"pendingRequests":`)) ||
			bytes.Contains(data, []byte(`"requests":`)) {
			t.Fatalf("unexpected service requests in %s", url)
		}
	}
	for query, want := range map[string]int{
		"status=pending&keyword=tenant-a":                    1,
		"status=approved&kind=trial":                         10,
		"status=returned":                                    1,
		"status=followed&kind=purchase":                      1,
		"end=2026-03-01":                                     0,
		"keyword=missing":                                    0,
		"start=2026-03-02&end=2026-03-02&page=2&pageSize=10": 13,
	} {
		var got dto.PageResult[dto.PlatformServiceRequest]
		data := f.call(t, "GET", path+"?"+query, token, "", 200, 0)
		if err := json.Unmarshal(data, &got); err != nil || got.Total != int64(want) ||
			got.Items == nil ||
			want > 0 && (len(got.Items) == 0 || got.Items[0].OrganizationName != f.org.Name) ||
			want == 13 && len(got.Items) != 3 {
			t.Fatalf("%s %s", query, data)
		}
	}

	resolve := fmt.Sprintf("/api/v1/admin/organizations/%d/billing/resolve", f.org.ID)
	body := `{"id":1,"accepted":false,"feedback":"请补充信息"}`
	f.call(t, "POST", resolve, token, body, 200, 0)
	var history dto.PageResult[dto.PlatformServiceRequest]
	data := f.call(t, "GET", path+"?status=returned", token, "", 200, 0)
	if err := json.Unmarshal(data, &history); err != nil || len(history.Items) != 2 ||
		history.Items[1].Feedback != "请补充信息" ||
		history.Items[1].Operator != f.root.User.Username {
		t.Fatalf("history: %s", data)
	}
}
