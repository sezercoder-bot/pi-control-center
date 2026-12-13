//go:build linux

package main

import (
	"embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed index.html app.js
var assets embed.FS

type counters struct{ total, idle uint64 }

func cpuTicks(data string) (counters, error) {
	fields := strings.Fields(strings.SplitN(data, "\n", 2)[0])
	var c counters
	if len(fields) < 6 || fields[0] != "cpu" {
		return c, errors.New("invalid /proc/stat")
	}
	// Guest time is already included in user/nice.
	for i, field := range fields[1:min(9, len(fields))] {
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return c, err
		}
		c.total += n
		if i == 3 || i == 4 {
			c.idle += n
		}
	}
	return c, nil
}

func cpuUsage(a, b counters) (float64, error) {
	if b.total <= a.total || b.idle < a.idle || b.idle-a.idle > b.total-a.total {
		return 0, errors.New("invalid CPU sample")
	}
	return 100 * (1 - float64(b.idle-a.idle)/float64(b.total-a.total)), nil
}

func ramUsage(data string) (float64, error) {
	values := map[string]uint64{}
	for _, line := range strings.Split(data, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || (f[0] != "MemTotal:" && f[0] != "MemAvailable:") {
			continue
		}
		n, err := strconv.ParseUint(f[1], 10, 64)
		if err != nil {
			return 0, err
		}
		values[f[0]] = n
	}
	total := values["MemTotal:"]
	available, ok := values["MemAvailable:"]
	if !ok || total == 0 || available > total {
		return 0, errors.New("invalid /proc/meminfo")
	}
	return 100 * float64(total-available) / float64(total), nil
}

func readTicks() (counters, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return counters{}, err
	}
	return cpuTicks(string(data))
}

func snapshot() (map[string]any, error) {
	a, err := readTicks()
	if err != nil {
		return nil, err
	}
	time.Sleep(200 * time.Millisecond)
	b, err := readTicks()
	if err != nil {
		return nil, err
	}
	cpu, err := cpuUsage(a, b)
	if err != nil {
		return nil, err
	}
	mem, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	ram, err := ramUsage(string(mem))
	if err != nil {
		return nil, err
	}
	var disk syscall.Statfs_t
	if err := syscall.Statfs("/", &disk); err != nil {
		return nil, err
	}
	if disk.Blocks == 0 || disk.Bfree > disk.Blocks {
		return nil, errors.New("invalid root filesystem")
	}
	var info syscall.Sysinfo_t
	if err := syscall.Sysinfo(&info); err != nil {
		return nil, err
	}
	var temp any
	if data, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		if milli, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 32); err == nil {
			temp = float64(milli) / 1000
		}
	}
	return map[string]any{"cpu": cpu, "ram": ram, "disk": 100 * float64(disk.Blocks-disk.Bfree) / float64(disk.Blocks),
		"machine": runtime.GOARCH, "uptime": info.Uptime / 60, "temp": temp}, nil
}

func panel(sample func() (map[string]any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			w.WriteHeader(405)
			return
		}
		switch r.URL.Path {
		case "/stats":
			data, err := sample()
			if err != nil {
				http.Error(w, "Metrics unavailable", 503)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(data)
		case "/", "/app.js":
			name, kind := "index.html", "text/html"
			if r.URL.Path == "/app.js" {
				name, kind = "app.js", "text/javascript"
			}
			data, err := assets.ReadFile(name)
			if err != nil {
				w.WriteHeader(500)
				return
			}
			w.Header().Set("Content-Type", kind+"; charset=utf-8")
			w.Write(data)
		default:
			http.NotFound(w, r)
		}
	})
}

func main() {
	s := &http.Server{Addr: "127.0.0.1:8765", Handler: panel(snapshot), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	log.Print("http://" + s.Addr)
	log.Fatal(s.ListenAndServe())
}
