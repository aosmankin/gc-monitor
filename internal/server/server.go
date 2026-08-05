package server

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	"time"
)

type Server struct {
	logger    *log.Logger
	startedAt time.Time

	mu        sync.RWMutex
	gcPercent int
}

func New(logger *log.Logger, gcPercent int) http.Handler {
	s := &Server{
		logger:    logger,
		startedAt: time.Now(),
		gcPercent: gcPercent,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.index)
	mux.HandleFunc("GET /metrics", s.metrics)
	mux.HandleFunc("GET /gc-percent", s.getGCPercent)
	mux.HandleFunc("POST /gc-percent", s.setGCPercent)
	mux.Handle("GET /debug/pprof/", http.DefaultServeMux)

	return mux
}

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "gcmon")
	fmt.Fprintln(w, "GET  /metrics")
	fmt.Fprintln(w, "GET  /gc-percent")
	fmt.Fprintln(w, "POST /gc-percent?value=100")
	fmt.Fprintln(w, "GET  /debug/pprof/")
}

func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	s.mu.RLock()
	gcPercent := s.gcPercent
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	gauge(w, "gcmon_memory_alloc_bytes", "Heap memory currently in use.", mem.Alloc)
	counter(w, "gcmon_memory_total_alloc_bytes", "Bytes allocated since process start.", mem.TotalAlloc)
	gauge(w, "gcmon_memory_sys_bytes", "Memory obtained from the operating system.", mem.Sys)
	gauge(w, "gcmon_heap_objects", "Number of allocated heap objects.", mem.HeapObjects)
	counter(w, "gcmon_mallocs_total", "Total number of heap allocations.", mem.Mallocs)
	counter(w, "gcmon_frees_total", "Total number of heap frees.", mem.Frees)
	counter(w, "gcmon_gc_cycles_total", "Completed garbage collection cycles.", uint64(mem.NumGC))

	fmt.Fprintln(w, "# HELP gcmon_gc_pause_seconds_total Total GC pause time in seconds.")
	fmt.Fprintln(w, "# TYPE gcmon_gc_pause_seconds_total counter")
	fmt.Fprintf(w, "gcmon_gc_pause_seconds_total %.6f\n", float64(mem.PauseTotalNs)/float64(time.Second))

	fmt.Fprintln(w, "# HELP gcmon_gc_last_time_seconds Unix time of the last completed GC cycle. Zero means GC has not run yet.")
	fmt.Fprintln(w, "# TYPE gcmon_gc_last_time_seconds gauge")
	fmt.Fprintf(w, "gcmon_gc_last_time_seconds %.3f\n", float64(mem.LastGC)/1e9)

	fmt.Fprintln(w, "# HELP gcmon_gc_percent Last GOGC value set by gcmon.")
	fmt.Fprintln(w, "# TYPE gcmon_gc_percent gauge")
	fmt.Fprintf(w, "gcmon_gc_percent %d\n", gcPercent)

	fmt.Fprintln(w, "# HELP gcmon_uptime_seconds Process uptime in seconds.")
	fmt.Fprintln(w, "# TYPE gcmon_uptime_seconds gauge")
	fmt.Fprintf(w, "gcmon_uptime_seconds %.3f\n", time.Since(s.startedAt).Seconds())
}

func gauge(w http.ResponseWriter, name, help string, value uint64) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s gauge\n", name)
	fmt.Fprintf(w, "%s %d\n", name, value)
}

func counter(w http.ResponseWriter, name, help string, value uint64) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s counter\n", name)
	fmt.Fprintf(w, "%s %d\n", name, value)
}

func (s *Server) getGCPercent(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	value := s.gcPercent
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "%d\n", value)
}

func (s *Server) setGCPercent(w http.ResponseWriter, r *http.Request) {
	value, err := strconv.Atoi(r.URL.Query().Get("value"))
	if err != nil || value < -1 {
		http.Error(w, "value must be an integer greater than or equal to -1", http.StatusBadRequest)
		return
	}

	previous := debug.SetGCPercent(value)

	s.mu.Lock()
	s.gcPercent = value
	s.mu.Unlock()

	s.logger.Printf("gc percent changed: %d -> %d", previous, value)
	fmt.Fprintf(w, "gc percent: %d\n", value)
}
