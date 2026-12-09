package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"
)

func main() {
	listen := flag.String("listen", ":8080", "HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Go %s on %s/%s\n\n/healthz   /metrics\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			OS   string `json:"os"`
			Arch string `json:"arch"`
			Go   string `json:"go"`
		}{runtime.GOOS, runtime.GOARCH, runtime.Version()})
	})
	mux.HandleFunc("GET /metrics", metrics)

	server := &http.Server{
		Addr:              *listen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("serving on %s (%s/%s)", *listen, runtime.GOOS, runtime.GOARCH)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func metrics(w http.ResponseWriter, _ *http.Request) {
	processes, err := procCount()
	if err != nil {
		http.Error(w, "cannot read /proc", http.StatusServiceUnavailable)
		return
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, "# HELP goqnx_proc_processes Visible numeric process directories in /proc.\n")
	fmt.Fprintf(w, "# TYPE goqnx_proc_processes gauge\ngoqnx_proc_processes %d\n", processes)
	fmt.Fprintf(w, "# HELP goqnx_goroutines Goroutines in the exporter process.\n")
	fmt.Fprintf(w, "# TYPE goqnx_goroutines gauge\ngoqnx_goroutines %d\n", runtime.NumGoroutine())
	fmt.Fprintf(w, "# HELP goqnx_heap_alloc_bytes Live and unswept heap allocations in bytes.\n")
	fmt.Fprintf(w, "# TYPE goqnx_heap_alloc_bytes gauge\ngoqnx_heap_alloc_bytes %d\n", ms.HeapAlloc)
}

func procCount() (int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		if pid, err := strconv.ParseUint(entry.Name(), 10, 32); err == nil && pid > 0 && entry.IsDir() {
			count++
		}
	}
	return count, nil
}
