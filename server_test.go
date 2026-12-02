package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDateRange(t *testing.T) {
	begin, end, year, err := dateRange("2025-01-01", "2025-12-31")
	if err != nil || year != 2025 || begin.Hour() != 0 || end.Format("2006-01-02 15:04:05") != "2025-12-31 23:59:59" {
		t.Fatalf("range: %v %v %d %v", begin, end, year, err)
	}
	_, _, year, err = dateRange("2024-12-30", "2025-12-31")
	if err != nil || year != 0 {
		t.Fatalf("cross-year should infer year: %d %v", year, err)
	}
	for _, pair := range [][2]string{{"invalid", ""}, {"2025-12-31", "2025-01-01"}, {"2099-01-01", ""}} {
		if _, _, _, err := dateRange(pair[0], pair[1]); err == nil {
			t.Errorf("accepted invalid dates %v", pair)
		}
	}
}

func TestGenerateRejectsInvalidStateAndPreservesReport(t *testing.T) {
	s := &webSession{state: "expected", report: []byte("existing"), lastSeen: time.Now()}
	req := httptest.NewRequest("POST", "/fetch", strings.NewReader(`{"Address":"https://net.sjtu.edu.cn/?code=fake&state=wrong"}`))
	res := httptest.NewRecorder()
	s.generate(res, req, "fetch")
	if res.Code != 400 || !strings.Contains(res.Body.String(), "不属于本次登录") {
		t.Fatalf("response: %d %s", res.Code, res.Body.String())
	}
	if s.busy || string(s.report) != "existing" || s.state != "expected" {
		t.Fatal("failed request changed session")
	}
	req = httptest.NewRequest("POST", "/import", strings.NewReader(`{"entities":[]}`))
	res = httptest.NewRecorder()
	s.generate(res, req, "import")
	if res.Code != 400 || string(s.report) != "existing" {
		t.Fatal("empty import replaced report")
	}
}
