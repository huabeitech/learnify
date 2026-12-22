package scorm

import (
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type Result struct {
	Completion, Success            string
	Raw, Min, Max, Scaled, Measure *float64
	Seconds                        int64
}
type fields struct {
	Lesson     string `json:"lesson_status"`
	Completion string `json:"completion_status"`
	Success    string `json:"success_status"`
	Measure    string `json:"progress_measure"`
	Session    string `json:"session_time"`
	Score      struct{ Raw, Min, Max, Scaled string }
}

var invalid = errors.New("课件运行数据无效")
var duration = regexp.MustCompile(`^PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+(?:\.\d+)?)S)?$`)

func Decode(version string, data []byte) (Result, error) {
	var out Result
	var obj struct {
		CMI *struct {
			fields
			Core *fields
		}
	}
	if len(data) > 2<<20 || json.Unmarshal(data, &obj) != nil || obj.CMI == nil {
		return out, invalid
	}
	f := &obj.CMI.fields
	out.Completion = "incomplete"
	out.Success = "unknown"
	if version == "1.2" {
		f = obj.CMI.Core
		if f == nil {
			return out, invalid
		}
		switch f.Lesson {
		case "completed":
			out.Completion = "completed"
		case "passed":
			out.Completion = "completed"
			out.Success = "passed"
		case "failed":
			out.Success = "failed"
		case "", "incomplete", "not attempted", "browsed":
		default:
			return out, invalid
		}
	} else {
		switch f.Success {
		case "passed", "failed":
			out.Success = f.Success
		case "", "unknown":
		default:
			return out, invalid
		}
		switch f.Completion {
		case "completed":
			out.Completion = "completed"
		case "", "unknown":
			if out.Success == "passed" {
				out.Completion = "completed"
			}
		case "not attempted", "incomplete":
		default:
			return out, invalid
		}
	}
	for dest, value := range map[**float64]string{&out.Raw: f.Score.Raw, &out.Min: f.Score.Min, &out.Max: f.Score.Max, &out.Scaled: f.Score.Scaled, &out.Measure: f.Measure} {
		if value == "" {
			continue
		}
		n, e := strconv.ParseFloat(value, 64)
		if e != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return out, invalid
		}
		*dest = &n
	}
	if out.Measure != nil && (*out.Measure < 0 || *out.Measure > 1) ||
		out.Scaled != nil && math.Abs(*out.Scaled) > 1 {
		return out, invalid
	}
	parts := strings.Split(f.Session, ":")
	if matches := duration.FindStringSubmatch(f.Session); len(matches) > 0 {
		parts = matches[1:]
	}
	if len(parts) == 3 {
		var seconds float64
		for _, part := range parts {
			v, _ := strconv.ParseFloat(part, 64)
			seconds = seconds*60 + v
		}
		if seconds > 0 && seconds < 1e9 {
			out.Seconds = int64(seconds)
		}
	}
	return out, nil
}
