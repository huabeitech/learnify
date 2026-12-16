package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestBuildResponse(t *testing.T) {
	tests := []struct {
		input   any
		code    int
		message string
		data    any
	}{
		{nil, CodeOK, "ok", nil},
		{
			map[string]string{"name": "learnify"},
			CodeOK,
			"ok",
			map[string]string{"name": "learnify"},
		},
		{
			NewErrorData(CodeInvalidParam, "请求参数错误", map[string]string{"field": "username"}),
			CodeInvalidParam,
			"请求参数错误",
			map[string]string{"field": "username"},
		},
		{
			fmt.Errorf("wrapping: %w", NewError(CodeConflict, "冲突")),
			CodeConflict,
			"冲突",
			nil,
		},
		{errors.New("database unavailable"), CodeInternal, "服务暂时不可用", nil},
	}
	for _, test := range tests {
		body := buildResponse(test.input)
		if body.Code != test.code || body.Message != test.message ||
			!reflect.DeepEqual(body.Data, test.data) {
			t.Fatalf("body=%+v", body)
		}
	}
}

func TestHTTPStatus(t *testing.T) {
	if HTTPStatus(CodeUnauthorized) != 401 || HTTPStatus(10001) != 500 {
		t.Fatal("unexpected HTTP status mapping")
	}
}

func TestResponseBodyJSON(t *testing.T) {
	data, err := json.Marshal(buildResponse(nil))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), `{"code":0,"message":"ok","data":null}`; got != want {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}
