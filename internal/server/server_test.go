package server

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"runtime/debug"
	"strings"
	"testing"
)

func TestMetrics(t *testing.T) {
	handler := New(log.New(io.Discard, "", 0), 100)
	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	body := response.Body.String()
	for _, metric := range []string{
		"gcmon_memory_alloc_bytes",
		"gcmon_mallocs_total",
		"gcmon_gc_cycles_total",
		"gcmon_gc_last_time_seconds",
	} {
		if !strings.Contains(body, metric) {
			t.Errorf("metric %q not found", metric)
		}
	}
}

func TestSetGCPercent(t *testing.T) {
	old := debug.SetGCPercent(100)
	t.Cleanup(func() { debug.SetGCPercent(old) })

	handler := New(log.New(io.Discard, "", 0), 100)

	setRequest := httptest.NewRequest(http.MethodPost, "/gc-percent?value=80", nil)
	setResponse := httptest.NewRecorder()
	handler.ServeHTTP(setResponse, setRequest)

	if setResponse.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", setResponse.Code)
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/gc-percent", nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, getRequest)

	if strings.TrimSpace(getResponse.Body.String()) != "80" {
		t.Fatalf("unexpected GC percent: %q", getResponse.Body.String())
	}
}

func TestSetGCPercentBadValue(t *testing.T) {
	handler := New(log.New(io.Discard, "", 0), 100)
	request := httptest.NewRequest(http.MethodPost, "/gc-percent?value=bad", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", response.Code)
	}
}

func TestPprofIsAvailable(t *testing.T) {
	handler := New(log.New(io.Discard, "", 0), 100)
	request := httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", response.Code)
	}
}
