package api_test_demo

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDemoEndpoints(t *testing.T) {
	router := NewRouter()
	for _, tc := range []struct {
		method, path, body string
		status, code       int
		wantData           map[string]any
	}{
		{"GET", "/api/items/3", "", 200, 0, map[string]any{"id": 3.0, "name": "测试项 03"}},
		{"GET", "/api/items/x", "", 400, 1001, nil},
		{"GET", "/api/items/26", "", 404, 1003, nil},
		{"POST", "/api/quotes", `{"itemId":3,"quantity":2}`, 200, 0, map[string]any{"itemId": 3.0, "quantity": 2.0, "unitPriceCents": 1250.0, "totalCents": 2500.0}},
		{"POST", "/api/quotes", `{"itemId":26,"quantity":1}`, 404, 1003, nil},
		{"POST", "/api/quotes", `{"itemId":1,"quantity":0}`, 400, 1001, nil},
		{"POST", "/api/quotes", `{"itemId":1,"quantity":101}`, 400, 1001, nil},
		{"GET", "/api/delay?delayMs=30001", "", 400, 1001, nil},
		{"GET", "/api/delay?delayMs=0", "", 400, 1001, nil},
		{"GET", "/api/delay?delayMs=1&delayMs=2", "", 400, 1001, nil},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var got struct {
			Code *int
			Data map[string]any
		}
		if json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Code == nil || *got.Code != tc.code || w.Code != tc.status || !reflect.DeepEqual(got.Data, tc.wantData) {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
}

func TestDelay(t *testing.T) {
	router := NewRouter()
	for _, tc := range []struct {
		path string
		ms   int
	}{
		{"/api/delay", 2000},
		{"/api/delay?delayMs=15", 15},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		w := httptest.NewRecorder()
		start := time.Now()
		router.ServeHTTP(w, req)
		var got struct{ Data struct{ DelayMs int } }
		if time.Since(start) < time.Duration(tc.ms)*time.Millisecond || w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Data.DelayMs != tc.ms {
			t.Errorf("%s: %d %s after %s", tc.path, w.Code, w.Body, time.Since(start))
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/delay?delayMs=3000", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if ctx.Err() != context.DeadlineExceeded || w.Body.Len() != 0 {
		t.Fatalf("canceled request: %v, body %s", ctx.Err(), w.Body)
	}
}
