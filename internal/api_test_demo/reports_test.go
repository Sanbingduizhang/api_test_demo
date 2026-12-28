package api_test_demo

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestReportQueries(t *testing.T) {
	router := NewRouter()
	check := func(path string, data, want any) {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		got := response{Code: -1, Data: data}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if w.Code != 200 || got.Code != 0 || got.Err != "" || !reflect.DeepEqual(got.Data, want) {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
	check("/api/reports", new([]report), &reports)
	check("/api/reports/rpt-101", new(report), &report{ID: "RPT-101", Date: "2026-12-01", Title: "登录回归"})
	type summary struct {
		Date  string
		Count int
	}
	check("/api/reports/summary?date=2026-12-01", new(summary), &summary{"2026-12-01", 2})
	check("/api/reports/summary?date=2026-12-03", new(summary), &summary{"2026-12-03", 0})
}

func TestReportErrors(t *testing.T) {
	router := NewRouter()
	for _, tc := range []struct {
		method, path string
		status, code int
		err          string
	}{
		{"GET", "/api/reports/RPT-999", 404, 1004, "report_not_found"},
		{"GET", "/api/reports/summary", 400, 1001, "invalid_request"},
		{"GET", "/api/reports/summary?date=2026-02-30", 400, 1001, "invalid_request"},
		{"GET", "/api/reports/export", 500, 2002, "report_export_failed"},
		{"POST", "/api/reports/sync", 503, 2003, "report_sync_unavailable"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			var got response
			if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != tc.status || got.Code != tc.code || got.Err != tc.err || got.Message == "" || got.Data != nil {
				t.Fatalf("unexpected report error: %d %s", w.Code, w.Body)
			}
		})
	}
}
