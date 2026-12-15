package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestStockAndSales(t *testing.T) {
	router := newApp().Router()
	for _, step := range []struct {
		method string
		path   string
		status int
	}{
		{"GET", "", 404},
		{"PUT", "", 200},
		{"POST", "/receive?qty=10", 200},
		{"POST", "/sell?qty=3", 200},
		{"POST", "/sell?qty=8", 409},
		{"POST", "/sell?qty=-1", 400},
		{"POST", "/typo?qty=1", 404},
		{"PUT", "", 200},
		{"GET", "", 200},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(step.method, "/parts/F01"+step.path, nil))
		if w.Code != step.status {
			t.Fatalf("%s %s: got %d, want %d", step.method, step.path, w.Code, step.status)
		}
		if step.method == "GET" && w.Code == 200 {
			var got part
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got != (part{"F01", 7, 3}) {
				t.Fatalf("unexpected final inventory: %s", w.Body.String())
			}
		}
	}
}
