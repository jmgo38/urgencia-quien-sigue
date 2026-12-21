package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/camas"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/memoria"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/reloj"
	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
	"github.com/jmgo38/urgencia-quien-sigue/internal/observabilidad"
)

type oracleFile struct {
	Criterios12 struct {
		Corte        string `json:"corte"`
		ColaEsperada []struct {
			PacienteID        string  `json:"paciente_id"`
			CategoriaEfectiva int     `json:"categoria_efectiva"`
			Escalada          bool    `json:"escalada"`
			Motivo            *string `json:"motivo"`
		} `json:"cola_esperada"`
	} `json:"criterios_1_y_2"`
	DiaCompleto struct {
		Corte              string   `json:"corte"`
		EventosHastaCorte  int      `json:"eventos_hasta_el_corte"`
		Duplicados         int      `json:"duplicados_ignorados"`
		Rechazados         []string `json:"rechazados"`
		ColaEsperada       []struct {
			PacienteID        string `json:"paciente_id"`
			CategoriaEfectiva int    `json:"categoria_efectiva"`
			Escalada          bool   `json:"escalada"`
		} `json:"cola_esperada"`
		AlertasSaturacion []string `json:"alertas_saturacion_a_lo_largo_del_dia"`
	} `json:"dia_completo"`
}

func loadOracle(t *testing.T) oracleFile {
	t.Helper()
	path, err := app.ResolverDataPath("ejemplos_aceptacion.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var o oracleFile
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	return o
}

func loadEventos(t *testing.T) []domain.Evento {
	t.Helper()
	path, err := app.ResolverDataPath("eventos.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	evs, err := app.CargarEventosJSONL(path)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func newMotor() *app.Motor {
	store := memoria.NewStore()
	return &app.Motor{
		Store:   store,
		Beds:    &camas.Fake{Box: "BOX-1"},
		Clock:   &reloj.Fake{T: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)},
		Alerts:  store,
		Audit:   store,
		Metrics: observabilidad.NewMetrics(),
	}
}

func filterPacientes(evs []domain.Evento, ids map[string]struct{}) []domain.Evento {
	out := make([]domain.Evento, 0)
	for _, e := range evs {
		if _, ok := ids[e.PacienteID]; ok {
			out = append(out, e)
		}
	}
	return out
}

func TestCA1_colaCorte1105(t *testing.T) {
	o := loadOracle(t)
	corte, err := domain.ParseFechaHora(o.Criterios12.Corte)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]struct{}{
		"PAC-101": {}, "PAC-102": {}, "PAC-103": {}, "PAC-104": {},
	}
	m := newMotor()
	_, err = m.ProcesarHastaCorte(context.Background(), filterPacientes(loadEventos(t), ids), corte)
	if err != nil {
		t.Fatal(err)
	}
	cola, err := m.ColaAlCorte(context.Background(), corte)
	if err != nil {
		t.Fatal(err)
	}
	want := o.Criterios12.ColaEsperada
	if len(cola) != len(want) {
		t.Fatalf("cola len=%d want %d: %+v", len(cola), len(want), cola)
	}
	for i := range want {
		if cola[i].PacienteID != want[i].PacienteID ||
			cola[i].CategoriaEfectiva != want[i].CategoriaEfectiva ||
			cola[i].Escalada != want[i].Escalada {
			t.Fatalf("[%d] got %+v want %+v", i, cola[i], want[i])
		}
	}
}

// Regresión: un listado con “ahora” (wall clock) no debe dejar escaladas
// persistidas que rompan un corte histórico (CA1 11:05).
func TestColaAlCorte_wallClockNoEnvenenaCA1(t *testing.T) {
	o := loadOracle(t)
	corte, err := domain.ParseFechaHora(o.Criterios12.Corte)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]struct{}{
		"PAC-101": {}, "PAC-102": {}, "PAC-103": {}, "PAC-104": {},
	}
	m := newMotor()
	ctx := context.Background()
	_, err = m.ProcesarHastaCorte(ctx, filterPacientes(loadEventos(t), ids), corte)
	if err != nil {
		t.Fatal(err)
	}
	// Simula GET /cola sin ?corte= (reloj de pared, días después del kit).
	wall := time.Date(2026, 12, 18, 19, 0, 0, 0, time.UTC)
	if _, err := m.ColaAlCorte(ctx, wall); err != nil {
		t.Fatal(err)
	}
	cola, err := m.ColaAlCorte(ctx, corte)
	if err != nil {
		t.Fatal(err)
	}
	want := o.Criterios12.ColaEsperada
	if len(cola) != len(want) {
		t.Fatalf("cola len=%d want %d: %+v", len(cola), len(want), cola)
	}
	for i := range want {
		if cola[i].PacienteID != want[i].PacienteID ||
			cola[i].CategoriaEfectiva != want[i].CategoriaEfectiva ||
			cola[i].Escalada != want[i].Escalada {
			t.Fatalf("[%d] got %+v want %+v", i, cola[i], want[i])
		}
	}
	// Solo PAC-104 escalado a las 11:05.
	for _, e := range cola {
		if e.PacienteID == "PAC-104" {
			if !e.Escalada || e.CategoriaEfectiva != 3 {
				t.Fatalf("PAC-104: %+v", e)
			}
		} else if e.Escalada {
			t.Fatalf("%s no debe estar escalado a las 11:05: %+v", e.PacienteID, e)
		}
	}
}

func TestCA2_escalamientoPAC104(t *testing.T) {
	o := loadOracle(t)
	corte, err := domain.ParseFechaHora(o.Criterios12.Corte)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]struct{}{
		"PAC-101": {}, "PAC-102": {}, "PAC-103": {}, "PAC-104": {},
	}
	m := newMotor()
	_, err = m.ProcesarHastaCorte(context.Background(), filterPacientes(loadEventos(t), ids), corte)
	if err != nil {
		t.Fatal(err)
	}
	cola, err := m.ColaAlCorte(context.Background(), corte)
	if err != nil {
		t.Fatal(err)
	}
	var got *domain.EntradaCola
	for i := range cola {
		if cola[i].PacienteID == "PAC-104" {
			got = &cola[i]
			break
		}
	}
	if got == nil {
		t.Fatal("PAC-104 no está en cola")
	}
	if got.CategoriaEfectiva != 3 || !got.Escalada {
		t.Fatalf("PAC-104 efectiva=%d escalada=%v", got.CategoriaEfectiva, got.Escalada)
	}
	wantMotivo := "escalada de C4 a C3: espera 245 min > 2 x 120 min"
	if got.Motivo != wantMotivo {
		t.Fatalf("motivo=%q want %q", got.Motivo, wantMotivo)
	}
}

func TestCA3_duplicadosYRechazos(t *testing.T) {
	o := loadOracle(t)
	corte, err := domain.ParseFechaHora(o.DiaCompleto.Corte)
	if err != nil {
		t.Fatal(err)
	}
	m := newMotor()
	res, err := m.ProcesarHastaCorte(context.Background(), loadEventos(t), corte)
	if err != nil {
		t.Fatal(err)
	}
	if res.EventosHastaElCorte != o.DiaCompleto.EventosHastaCorte {
		t.Fatalf("eventos=%d want %d", res.EventosHastaElCorte, o.DiaCompleto.EventosHastaCorte)
	}
	if res.DuplicadosIgnorados != o.DiaCompleto.Duplicados {
		t.Fatalf("duplicados=%d want %d", res.DuplicadosIgnorados, o.DiaCompleto.Duplicados)
	}
	if len(res.Rechazados) != len(o.DiaCompleto.Rechazados) {
		t.Fatalf("rechazados=%v want %v", res.Rechazados, o.DiaCompleto.Rechazados)
	}
	for i := range o.DiaCompleto.Rechazados {
		if res.Rechazados[i] != o.DiaCompleto.Rechazados[i] {
			t.Fatalf("rechazados[%d]=%s want %s", i, res.Rechazados[i], o.DiaCompleto.Rechazados[i])
		}
	}
}

func TestCA4_colaCorte1200(t *testing.T) {
	o := loadOracle(t)
	corte, err := domain.ParseFechaHora(o.DiaCompleto.Corte)
	if err != nil {
		t.Fatal(err)
	}
	m := newMotor()
	_, err = m.ProcesarHastaCorte(context.Background(), loadEventos(t), corte)
	if err != nil {
		t.Fatal(err)
	}
	cola, err := m.ColaAlCorte(context.Background(), corte)
	if err != nil {
		t.Fatal(err)
	}
	want := o.DiaCompleto.ColaEsperada
	if len(cola) != len(want) {
		t.Fatalf("cola len=%d want %d", len(cola), len(want))
	}
	for i := range want {
		if cola[i].PacienteID != want[i].PacienteID ||
			cola[i].CategoriaEfectiva != want[i].CategoriaEfectiva ||
			cola[i].Escalada != want[i].Escalada {
			t.Fatalf("[%d] got %s C%d esc=%v want %s C%d esc=%v",
				i, cola[i].PacienteID, cola[i].CategoriaEfectiva, cola[i].Escalada,
				want[i].PacienteID, want[i].CategoriaEfectiva, want[i].Escalada)
		}
	}
}

func TestCA5_falloBoxPendiente(t *testing.T) {
	// Cliente HTTP real contra httptest que siempre responde 503 (R5/R6).
	var calls atomic.Int32
	var mu sync.Mutex
	var claves []string
	srvHTTP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Clave string `json:"clave"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		claves = append(claves, req.Clave)
		mu.Unlock()
		calls.Add(1)
		http.Error(w, `{"error":"servicio temporalmente no disponible"}`, http.StatusServiceUnavailable)
	}))
	defer srvHTTP.Close()

	cliente := camas.NewCliente(srvHTTP.URL)
	cliente.HTTPClient.Timeout = 200 * time.Millisecond

	store := memoria.NewStore()
	m := &app.Motor{
		Store:  store,
		Beds:   cliente,
		Clock:  &reloj.Fake{T: time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)},
		Alerts: store,
		Audit:  store,
	}
	ctx := context.Background()
	ts := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	if _, err := m.ProcesarEvento(ctx, domain.Evento{EventID: "E1", PacienteID: "PAC-X", Tipo: domain.TipoLlegada, Timestamp: ts}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ProcesarEvento(ctx, domain.Evento{EventID: "E2", PacienteID: "PAC-X", Tipo: domain.TipoTriage, Categoria: 3, Timestamp: ts.Add(5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	_, err := m.IntentarAsignarBox(ctx, "PAC-X")
	if err == nil {
		t.Fatal("expected beds error")
	}
	p, _ := store.GetPaciente(ctx, "PAC-X")
	if p == nil || p.Estado != domain.EstadoPendienteBox {
		t.Fatalf("want pendiente_de_box got %+v", p)
	}
	cola, _ := m.ColaAlCorte(ctx, ts.Add(time.Hour))
	found := false
	for _, e := range cola {
		if e.PacienteID == "PAC-X" {
			found = true
		}
	}
	if !found {
		t.Fatal("paciente debe permanecer en cola")
	}
	alerts, _ := store.List(ctx)
	ok := false
	for _, a := range alerts {
		if a.Tipo == domain.AlertaFalloAsignacion {
			ok = true
		}
	}
	if !ok {
		t.Fatal("falta alerta fallo_asignacion_box")
	}
	wantCalls := 1 + camas.MaxReintentos
	if int(calls.Load()) != wantCalls {
		t.Fatalf("http calls=%d want %d", calls.Load(), wantCalls)
	}
	if cliente.RetriesFail.Load() != 1 || cliente.RetriesTotal.Load() != int64(camas.MaxReintentos) {
		t.Fatalf("retries total=%d fail=%d", cliente.RetriesTotal.Load(), cliente.RetriesFail.Load())
	}
	mu.Lock()
	defer mu.Unlock()
	for _, k := range claves {
		if k != "idem-PAC-X" {
			t.Fatalf("clave=%s want idem-PAC-X", k)
		}
	}
}

func TestCA6_saturacionC3(t *testing.T) {
	o := loadOracle(t)
	// Procesar todo el día (hasta última alerta 18:14).
	corte, err := domain.ParseFechaHora("2026-12-16T18:14")
	if err != nil {
		t.Fatal(err)
	}
	m := newMotor()
	_, err = m.ProcesarHastaCorte(context.Background(), loadEventos(t), corte)
	if err != nil {
		t.Fatal(err)
	}
	alerts, err := m.Alerts.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0)
	for _, a := range alerts {
		if a.Tipo == domain.AlertaSaturacionC3 {
			got = append(got, a.Timestamp.Format("2006-01-02T15:04"))
		}
	}
	want := o.DiaCompleto.AlertasSaturacion
	if len(got) != len(want) {
		t.Fatalf("alertas=%v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("[%d] got %s want %s", i, got[i], want[i])
		}
	}
}

func TestProcesarVacio_smoke(t *testing.T) {
	m := newMotor()
	if err := m.ProcesarVacio(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestAuditYMetricas(t *testing.T) {
	m := newMotor()
	ctx := context.Background()
	ts := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	_, _ = m.ProcesarEvento(ctx, domain.Evento{EventID: "A1", PacienteID: "PAC-A", Tipo: domain.TipoLlegada, Timestamp: ts})
	_, _ = m.ProcesarEvento(ctx, domain.Evento{EventID: "A2", PacienteID: "PAC-A", Tipo: domain.TipoTriage, Categoria: 4, Timestamp: ts})
	// Persistencia de escalada/métricas ocurre al procesar hasta un corte (no al solo listar).
	corte := ts.Add(241 * time.Minute)
	if _, err := m.ProcesarHastaCorte(ctx, nil, corte); err != nil {
		t.Fatal(err)
	}
	cola, err := m.ColaAlCorte(ctx, corte)
	if err != nil {
		t.Fatal(err)
	}
	if len(cola) != 1 || !cola[0].Escalada || cola[0].CategoriaEfectiva != 3 {
		t.Fatalf("proyección cola: %+v", cola)
	}
	cambios, err := m.Audit.ListCambios(ctx, "PAC-A")
	if err != nil {
		t.Fatal(err)
	}
	if len(cambios) < 2 {
		t.Fatalf("audit cambios=%d", len(cambios))
	}
	if m.Metrics.Snapshot().TiemposExcedidos < 1 {
		t.Fatal("métrica tiempos excedidos esperada")
	}
}

func TestTiemposObjetivoJSON(t *testing.T) {
	path, err := app.ResolverDataPath("tiempos_objetivo.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Objetivo map[string]int `json:"objetivo"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	want := map[int]int{1: 0, 2: 10, 3: 60, 4: 120, 5: 240}
	for cat, v := range want {
		key := "C" + string(rune('0'+cat))
		if doc.Objetivo[key] != v {
			t.Fatalf("json %s=%d want %d (%s)", key, doc.Objetivo[key], v, filepath.Base(path))
		}
		if domain.TiemposObjetivo[cat] != v {
			t.Fatalf("TiemposObjetivo[%d]=%d want %d", cat, domain.TiemposObjetivo[cat], v)
		}
	}
}
