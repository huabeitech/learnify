package dto

import (
	"reflect"
	"strings"
	"testing"
)

func TestNewPageResult(t *testing.T) {
	result := NewPageResult[string](nil, 11)
	if result.Items == nil || len(result.Items) != 0 || result.Total != 11 {
		t.Fatalf("result=%+v", result)
	}
}

func TestResponseJSONFieldNamesUseCamelCase(t *testing.T) {
	responseTypes := []any{
		UserResponse{},
		LoginResponse{},
		RoleResponse{},
		ActivationInfo{},
		PlatformOrganizationResponse{}, PlatformUserResponse{},
		PlatformOverview{}, PlatformOperationLog{},
		BillingSummary{}, TokenStats{},
		CertificateResponse{}, CertificateOptionsResponse{}, CertificateIssueResponse{},
		CertificateRuleResponse{}, CertificateVerificationResponse{},
		CoursewareResponse{}, QuestionStudioResponse{}, ActivityFeed{},
		MailDetail{}, ImportRecord{}, PaperImportDetail{},
	}
	for _, value := range responseTypes {
		assertCamelCaseJSONFields(t, reflect.TypeOf(value), map[reflect.Type]bool{})
	}
}

func assertCamelCaseJSONFields(t *testing.T, typ reflect.Type, seen map[reflect.Type]bool) {
	t.Helper()
	if seen[typ] {
		return
	}
	seen[typ] = true
	for field := range typ.Fields() {
		if field.Anonymous {
			assertCamelCaseJSONFields(t, field.Type, seen)
			continue
		}
		if !field.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" || name[0] < 'a' || name[0] > 'z' ||
			strings.Contains(name, "_") {
			t.Errorf("%s.%s JSON tag %q is not camelCase", typ.Name(), field.Name, name)
		}
	}
}
