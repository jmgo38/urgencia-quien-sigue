package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/camas"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/memoria"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/reloj"
	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/observabilidad"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	store := memoria.NewStore()
	m := &app.Motor{
		Store:   store,
		Beds:    &camas.Fake{Box: "BOX-T"},
		Clock:   &reloj.Fake{T: time.Date(2026, 12, 16, 11, 0, 0, 0, time.UTC)},
		Alerts:  store,
		Audit:   store,
		Metrics: observabilidad.NewMetrics(),
	}
	return New(m)
}

func TestHealth(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestPostEventoYCola(t *testing.T) {
	srv := testServer(t)
	body := []byte(`{"event_id":"E1","paciente_id":"PAC-1","tipo":"llegada","timestamp":"2026-12-16T10:00"}`)
	req := httptest.NewRequest(http.MethodPost, "/eventos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("post status=%d body=%s", rr.Code, rr.Body.String())
	}

	triage := []byte(`{"event_id":"E2","paciente_id":"PAC-1","tipo":"triage","categoria":3,"timestamp":"2026-12-16T10:05"}`)
	req = httptest.NewRequest(http.MethodPost, "/eventos", bytes.NewReader(triage))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("triage status=%d body=%s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/cola?corte=2026-12-16T11:00", nil)
	rr = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("cola status=%d body=%s", rr.Code, rr.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	cola, ok := out["cola"].([]any)
	if !ok || len(cola) != 1 {
		t.Fatalf("cola=%v", out["cola"])
	}
}

func TestMetricsPrometheusText(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d", rr.Code)
	}
	body := rr.Body.String()
	if !bytes.Contains([]byte(body), []byte("urgencia_asignacion_reintentos_total")) {
		t.Fatalf("metrics body=%s", body)
	}
}
