//go:build qnx

// Gateway is the network side of the servo example: an HTTP and Prometheus
// front end, written in Go, for a hard real-time controller written in C.
//
// The two processes share nothing but QNX messages. The gateway sends
// requests to the controller's named channel, receives the controller's
// pulses on its own, and runs at the default priority, so nothing it does,
// including garbage collection, can take the processor from the control loop.
//
// It also runs a watchdog goroutine on a thread at a QNX real-time priority,
// to show what a Go thread itself achieves on QNX.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/krishnakumar-101/go-on-qnx/qnx"
)

var (
	addr     = flag.String("addr", ":8080", "HTTP listen address")
	wdPrio   = flag.Int("watchdog-priority", 40, "QNX FIFO priority of the Go watchdog thread; 0 leaves it at the process priority")
	wdPeriod = flag.Duration("watchdog-period", time.Millisecond, "period of the Go watchdog")
)

// latency accumulates wake-up lateness with the controller's bucket bounds.
type latency struct {
	mu        sync.Mutex
	count     uint64
	overruns  uint64
	maxNS     uint64
	sumNS     uint64
	histogram [buckets]uint64
}

func (l *latency) add(ns uint64, overruns int) {
	b := 0
	for b < len(bucketBoundsUS) && ns >= bucketBoundsUS[b]*1000 {
		b++
	}
	l.mu.Lock()
	l.count++
	l.overruns += uint64(overruns)
	l.maxNS = max(l.maxNS, ns)
	l.sumNS += ns
	l.histogram[b]++
	l.mu.Unlock()
}

func (l *latency) reset() {
	l.mu.Lock()
	l.count, l.overruns, l.maxNS, l.sumNS = 0, 0, 0, 0
	l.histogram = [buckets]uint64{}
	l.mu.Unlock()
}

type latencySnapshot struct {
	Count     uint64          `json:"count"`
	Overruns  uint64          `json:"overruns"`
	MaxNS     uint64          `json:"latency_max_ns"`
	SumNS     uint64          `json:"latency_sum_ns"`
	Histogram [buckets]uint64 `json:"histogram"`
	Priority  int             `json:"priority"`
}

func (l *latency) snapshot() latencySnapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	return latencySnapshot{Count: l.count, Overruns: l.overruns, MaxNS: l.maxNS, SumNS: l.sumNS, Histogram: l.histogram, Priority: int(wdActual.Load())}
}

// wdActual is the watchdog thread's QNX priority as the kernel reports it.
var wdActual atomic.Int32

// watchdog wakes on a QNX kernel timer on a thread at a real-time priority
// and records how late each wake-up was.
//
// A Go thread above the process priority needs a second processor. The Go
// runtime waits for its other threads in places by spinning and yielding, and
// on QNX a yield gives way only to threads of equal or higher priority. If
// the process is confined to one CPU, the high-priority thread can therefore
// wait forever for a collector thread that it never lets run. Use
// -watchdog-priority 0 when binding the gateway to a single CPU.
func watchdog(l *latency) {
	if *wdPrio > 0 {
		restore, err := qnx.LockThread(qnx.FIFO, *wdPrio)
		if err != nil {
			log.Fatalf("watchdog: %v", err)
		}
		defer restore()
	} else {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
	}
	if _, prio, err := qnx.ThreadSchedule(); err == nil {
		wdActual.Store(int32(prio))
	}
	tk, err := qnx.NewTicker(*wdPeriod)
	if err != nil {
		log.Fatalf("watchdog: %v", err)
	}
	// Lateness is measured as the controller measures it: the time since
	// the previous wake-up beyond one period, with the period calibrated
	// over the first wake-ups. See control in servoctl.c.
	const calibrate = 500
	cps := qnx.CyclesPerSecond()
	period := uint64(*wdPeriod) * cps / uint64(time.Second)
	var prev, first uint64
	for n := 0; ; n++ {
		overruns, err := tk.Wait()
		if err != nil {
			log.Fatalf("watchdog: %v", err)
		}
		now := qnx.ClockCycles()
		var late uint64
		if prev != 0 {
			if interval := (now - prev) / uint64(1+overruns); interval > period {
				late = (interval - period) * uint64(time.Second) / cps
			}
		} else {
			first = now
		}
		if n == calibrate {
			period = (now - first) / calibrate
		}
		prev = now
		l.add(late, overruns)
	}
}

type event struct {
	Time string `json:"time"`
	Kind string `json:"kind"`
	Step int64  `json:"step"`
}

type eventLog struct {
	mu     sync.Mutex
	recent []event
	counts map[string]uint64
}

func (e *eventLog) add(code int, step int64) {
	kind := eventName(code)
	e.mu.Lock()
	e.recent = append(e.recent, event{time.Now().UTC().Format(time.RFC3339Nano), kind, step})
	if len(e.recent) > 32 {
		e.recent = e.recent[len(e.recent)-32:]
	}
	e.counts[kind]++
	e.mu.Unlock()
}

// garbage keeps the collector busy: the load that a real-time loop must not feel.
var garbage [][]byte

func churn(megabytes int) {
	const chunk = 1 << 10
	for range megabytes * (1 << 20) / chunk {
		garbage = append(garbage, make([]byte, chunk))
		if len(garbage) > 4096 {
			garbage = nil
		}
	}
}

func main() {
	flag.Parse()
	var conn *qnx.Conn
	var err error
	for range 50 {
		if conn, err = qnx.Dial(servoName); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		log.Fatalf("no controller registered as %s: %v", servoName, err)
	}

	// The controller reports events as pulses, which never block it.
	events := &eventLog{counts: map[string]uint64{}}
	listener, err := qnx.Listen(eventsName)
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		log.Fatal(listener.Serve(64, func(m *qnx.Message, _ []byte) {
			if m.IsPulse() {
				events.add(m.Code, m.Value)
				return
			}
			m.Reply(0, nil)
		}))
	}()

	wd := new(latency)
	go watchdog(wd)

	// A Conn may be shared: each Send blocks only its own thread, and the
	// controller's server thread inherits that thread's priority.
	http.HandleFunc("GET /state", func(w http.ResponseWriter, r *http.Request) {
		s, err := getState(conn)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, map[string]any{"controller": s, "go_watchdog": wd.snapshot()})
	})
	http.HandleFunc("POST /target", func(w http.ResponseWriter, r *http.Request) {
		deg, err := strconv.ParseFloat(r.FormValue("deg"), 64)
		if err != nil {
			http.Error(w, "deg must be a number", http.StatusBadRequest)
			return
		}
		clamped, err := setTarget(conn, deg)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, map[string]any{"target_deg": deg, "clamped": clamped})
	})
	http.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		if err := resetStats(conn); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		wd.reset()
		w.WriteHeader(http.StatusNoContent)
	})
	http.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		events.mu.Lock()
		defer events.mu.Unlock()
		writeJSON(w, map[string]any{"counts": events.counts, "recent": events.recent})
	})
	http.HandleFunc("GET /churn", func(w http.ResponseWriter, r *http.Request) {
		mb, _ := strconv.Atoi(r.FormValue("mb"))
		churn(min(max(mb, 1), 256))
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		writeJSON(w, map[string]any{"gc_cycles": m.NumGC, "gc_pause_total_ns": m.PauseTotalNs})
	})
	http.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		s, err := getState(conn)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# HELP servo_position_degrees Axis position.\n# TYPE servo_position_degrees gauge\nservo_position_degrees %g\n", s.Position)
		fmt.Fprintf(w, "# HELP servo_target_degrees Commanded position.\n# TYPE servo_target_degrees gauge\nservo_target_degrees %g\n", s.Target)
		fmt.Fprintf(w, "# HELP servo_control_steps_total Control steps since the controller started.\n# TYPE servo_control_steps_total counter\nservo_control_steps_total %d\n", s.Steps)
		fmt.Fprintf(w, "# HELP servo_control_priority QNX priority of the control thread.\n# TYPE servo_control_priority gauge\nservo_control_priority %d\n", s.Priority)
		writeHistogram(w, "servo_wake_latency_seconds", "Lateness of control-loop wake-ups (C, QNX kernel timer).", s.Histogram, s.LatencySumNS)
		fmt.Fprintf(w, "# HELP servo_wake_latency_max_seconds Worst control-loop wake-up since the last reset.\n# TYPE servo_wake_latency_max_seconds gauge\nservo_wake_latency_max_seconds %g\n", float64(s.LatencyMaxNS)/1e9)
		fmt.Fprintf(w, "# HELP servo_missed_periods_total Timer periods the control loop missed entirely.\n# TYPE servo_missed_periods_total counter\nservo_missed_periods_total %d\n", s.Overruns)
		g := wd.snapshot()
		writeHistogram(w, "gateway_watchdog_latency_seconds", "Lateness of the Go watchdog thread's wake-ups.", g.Histogram, g.SumNS)
		fmt.Fprintf(w, "# HELP gateway_watchdog_latency_max_seconds Worst Go watchdog wake-up since the last reset.\n# TYPE gateway_watchdog_latency_max_seconds gauge\ngateway_watchdog_latency_max_seconds %g\n", float64(g.MaxNS)/1e9)
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Fprintf(w, "# HELP gateway_gc_cycles_total Completed Go garbage collections.\n# TYPE gateway_gc_cycles_total counter\ngateway_gc_cycles_total %d\n", m.NumGC)
		fmt.Fprintf(w, "# HELP gateway_gc_pause_seconds_total Total Go stop-the-world pause time.\n# TYPE gateway_gc_pause_seconds_total counter\ngateway_gc_pause_seconds_total %g\n", float64(m.PauseTotalNs)/1e9)
		events.mu.Lock()
		fmt.Fprintf(w, "# HELP servo_events_total Pulses received from the controller.\n# TYPE servo_events_total counter\n")
		for _, kind := range []string{"settled", "clamped"} {
			fmt.Fprintf(w, "servo_events_total{kind=%q} %d\n", kind, events.counts[kind])
		}
		events.mu.Unlock()
	})

	log.Printf("gateway: %s/%s, %d CPUs, controller %q, listening on %s", runtime.GOOS, runtime.GOARCH, qnx.NumCPU(), servoName, *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeHistogram(w http.ResponseWriter, name, help string, h [buckets]uint64, sumNS uint64) {
	fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s histogram\n", name, help, name)
	var total uint64
	for i, n := range h {
		total += n
		if i < len(bucketBoundsUS) {
			fmt.Fprintf(w, "%s_bucket{le=\"%g\"} %d\n", name, float64(bucketBoundsUS[i])/1e6, total)
		}
	}
	fmt.Fprintf(w, "%s_bucket{le=\"+Inf\"} %d\n%s_sum %g\n%s_count %d\n", name, total, name, float64(sumNS)/1e9, name, total)
}
