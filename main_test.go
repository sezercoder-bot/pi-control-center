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
	if _, e := cpuUsage(counters{200, 100}, counters{100, 50}); e == nil {
		t.Fatal("counter rollback")
	}
	if _, e := cpuUsage(counters{100, 80}, counters{200, 70}); e == nil {
		t.Fatal("idle rollback")
	}
	if _, e := cpuUsage(counters{100, 50}, counters{110, 70}); e == nil {
		t.Fatal("idle exceeds total delta")
	}
	if p, e := cpuUsage(counters{100, 50}, counters{200, 50}); e != nil || p != 100 {
		t.Fatal("100% cpu", p, e)
	}
	if p, e := cpuUsage(counters{100, 50}, counters{200, 150}); e != nil || p != 0 {
		t.Fatal("0% cpu", p, e)
	}
	for _, bad := range []string{"", "cpu0 1 2 3 4 5", "cpu 1 2 3 4", "cpu 1 2 3 x 5"} {
		if _, e := cpuTicks(bad); e == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}
func TestRAM(t *testing.T) {
	if p, e := ramUsage("MemAvailable: 20 kB\nMemTotal: 100 kB"); e != nil || p != 80 {
		t.Fatal(p, e)
	}
	if p, e := ramUsage("MemTotal: 100 kB\nMemAvailable: 100 kB"); e != nil || p != 0 {
		t.Fatal("0% ram", p, e)
	}
	if p, e := ramUsage("MemTotal: 100 kB\nMemAvailable: 0 kB"); e != nil || p != 100 {
		t.Fatal("100% ram", p, e)
	}
	for _, bad := range []string{
		"MemTotal: 50 kB",
		"MemAvailable: 10 kB",
		"MemTotal: 0 kB\nMemAvailable: 0 kB",
		"MemTotal: 50 kB\nMemAvailable: 60 kB",
		"MemTotal: abc kB\nMemAvailable: 10 kB",
	} {
		if _, e := ramUsage(bad); e == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}
func TestRoutes(t *testing.T) {
	h := panel(func() (map[string]any, error) { return map[string]any{"temp": nil}, nil })
	wantTypes := map[string]string{
		"/":       "text/html; charset=utf-8",
		"/app.js": "text/javascript; charset=utf-8",
		"/stats":  "application/json",
	}
	for path, code := range map[string]int{"/": 200, "/app.js": 200, "/stats": 200, "/main.go": 404, "/index.html": 404, "/unknown": 404} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, w.Code)
		}
		if ct, ok := wantTypes[path]; ok && w.Header().Get("Content-Type") != ct {
			t.Fatalf("%s content-type = %q, want %q", path, w.Header().Get("Content-Type"), ct)
		}
		if path == "/stats" && !strings.Contains(w.Body.String(), "null") {
			t.Fatal("missing sensor")
		}
	}
	for _, method := range []string{"POST", "PUT", "DELETE"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "/stats", nil))
		if w.Code != 405 || w.Header().Get("Allow") != "GET" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s status=%d allow=%q", method, w.Code, w.Header().Get("Allow"))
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
