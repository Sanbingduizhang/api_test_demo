package api_test_demo

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListItems(t *testing.T) {
	router := NewRouter()
	for _, tc := range []struct {
		query                           string
		page, size, pages, count, first int
	}{
		{"", 1, 10, 3, 10, 1},
		{"page=2&pageSize=3", 2, 3, 9, 3, 4},
		{"page=3", 3, 10, 3, 5, 21},
		{"page=4", 4, 10, 3, 0, 0},
		{"pageSize=100", 1, 100, 1, 25, 1},
	} {
		t.Run(tc.query, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest("GET", "/api/items?"+tc.query, nil))
			var got struct {
				Code *int     `json:"code"`
				Data itemPage `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			d := got.Data
			if w.Code != 200 || got.Code == nil || *got.Code != 0 || d.Page != tc.page || d.PageSize != tc.size || d.TotalPages != tc.pages || d.Total != 25 || d.Items == nil || len(d.Items) != tc.count {
				t.Fatalf("unexpected page: %d %s", w.Code, w.Body)
			}
			for i, item := range d.Items {
				if item.ID != tc.first+i || item.Name == "" {
					t.Fatalf("unexpected item: %+v", item)
				}
			}
		})
	}
}

func TestRejectedPagination(t *testing.T) {
	router := NewRouter()
	for _, query := range []string{"page=0", "pageSize=-1", "pageSize=101", "page=abc", "page=", "page=1&page=2", "page=%zz", "page=999999999999999999999"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/items?"+query, nil))
		var got response
		if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != 400 || got.Code != 1001 || got.Err != "invalid_request" {
			t.Errorf("%s: %d %s", query, w.Code, w.Body)
		}
	}
}

func TestLogin(t *testing.T) {
	router := NewRouter()
	for _, tc := range []struct {
		body         string
		status, code int
	}{
		{`{"username":"welltest","password":"DemoLogin2026!"}`, 200, 0},
		{`{"username":"welltest","password":"wrong"}`, 401, 1002},
		{`{}`, 400, 1001},
		{`{"username":"","password":"wrong"}`, 400, 1001},
		{`{"username":123,"password":"wrong"}`, 400, 1001},
		{`{"username":"welltest","password":"DemoLogin2026!"}` + strings.Repeat(" ", 16<<10), 400, 1001},
		{`{"username":"welltest","password":"DemoLogin2026!"}{}`, 400, 1001},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/api/login", strings.NewReader(tc.body)))
		var got response
		if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != tc.status || got.Code != tc.code {
			t.Errorf("unexpected login response: %d %s", w.Code, w.Body)
		}
	}
}
