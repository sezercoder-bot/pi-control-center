package main

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCPU(t *testing.T) {
	a, e := cpuTicks("cpu 10 0 10 60 20 0 0 0 10 5\ncpu0 1")
	if e != nil || a.total != 100 || a.idle != 80 {
		t.Fatal(a, e)
	}
	if p, e := cpuUsage(a, counters{200, 155}); e != nil || p != 25 {
		t.Fatal(p, e)
	}
	if _, e := cpuUsage(a, a); e == nil {
		t.Fatal("zero delta")
	}
}
func TestRAM(t *testing.T) {
	if p, e := ramUsage("MemAvailable: 20 kB\nMemTotal: 100 kB"); e != nil || p != 80 {
		t.Fatal(p, e)
	}
	if _, e := ramUsage("MemTotal: 50 kB"); e == nil {
		t.Fatal("missing available")
	}
}
func TestRoutes(t *testing.T) {
	h := panel(func() (map[string]any, error) { return map[string]any{"temp": nil}, nil })
	for path, code := range map[string]int{"/": 200, "/app.js": 200, "/stats": 200, "/main.go": 404} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, w.Code)
		}
		if path == "/stats" && !strings.Contains(w.Body.String(), "null") {
			t.Fatal("missing sensor")
		}
	}
}
func TestSensorError(t *testing.T) {
	h := panel(func() (map[string]any, error) { return nil, errors.New("private path") })
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/stats", nil))
	if w.Code != 503 || strings.Contains(w.Body.String(), "private") {
		t.Fatal(w.Code)
	}
}
