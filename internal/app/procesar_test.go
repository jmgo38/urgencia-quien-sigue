package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/camas"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/memoria"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/reloj"
	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

func newMotor() *app.Motor {
	store := memoria.NewStore()
	return &app.Motor{
		Store:  store,
		Beds:   &camas.Fake{Box: "BOX-1"},
		Clock:  &reloj.Fake{T: time.Date(2026, 12, 16, 11, 5, 0, 0, time.UTC)},
		Alerts: store,
	}
}

func TestProcesarVacio_smoke(t *testing.T) {
	m := newMotor()
	if err := m.ProcesarVacio(context.Background()); err != nil {
		t.Fatalf("ProcesarVacio: %v", err)
	}
}

func TestProcesarEvento_llegadaYDuplicado(t *testing.T) {
	m := newMotor()
	ctx := context.Background()
	ev := domain.Evento{
		EventID:    "EV-1",
		PacienteID: "PAC-1",
		Tipo:       domain.TipoLlegada,
		Timestamp:  time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC),
	}
	r1, err := m.ProcesarEvento(ctx, ev)
	if err != nil {
		t.Fatal(err)
	}
	if r1.Resultado != domain.ResultadoAceptado {
		t.Fatalf("want aceptado got %s (%s)", r1.Resultado, r1.Motivo)
	}
	r2, err := m.ProcesarEvento(ctx, ev)
	if err != nil {
		t.Fatal(err)
	}
	if r2.Resultado != domain.ResultadoDuplicado {
		t.Fatalf("want duplicado got %s", r2.Resultado)
	}
}

func TestIntentarAsignarBox_falloPendienteDeBox(t *testing.T) {
	store := memoria.NewStore()
	fake := &camas.Fake{Err: errors.New("timeout")}
	m := &app.Motor{
		Store:  store,
		Beds:   fake,
		Clock:  &reloj.Fake{T: time.Now().UTC()},
		Alerts: store,
	}
	ctx := context.Background()
	_, _ = m.ProcesarEvento(ctx, domain.Evento{
		EventID: "EV-a", PacienteID: "PAC-x", Tipo: domain.TipoLlegada,
		Timestamp: time.Now().UTC(),
	})
	_, _ = m.ProcesarEvento(ctx, domain.Evento{
		EventID: "EV-b", PacienteID: "PAC-x", Tipo: domain.TipoTriage,
		Categoria: 3, Timestamp: time.Now().UTC(),
	})

	err := m.IntentarAsignarBox(ctx, "PAC-x")
	if err == nil {
		t.Fatal("expected error from beds")
	}
	p, _ := store.GetPaciente(ctx, "PAC-x")
	if p == nil || p.Estado != domain.EstadoPendienteBox {
		t.Fatalf("want pendiente_de_box got %+v", p)
	}
	alerts, _ := store.List(ctx)
	if len(alerts) == 0 {
		t.Fatal("expected fallo_asignacion alert")
	}
}

// Placeholders CA1–CA6 (tablas vacías / pending) — se llenan con oráculos de data/.
func TestCA1_colaCorte1105(t *testing.T) {
	t.Skip("pendiente: oráculo criterios_1_y_2.cola_esperada")
}

func TestCA3_duplicadosYRechazos(t *testing.T) {
	t.Skip("pendiente: oráculo dia_completo hasta 12:00")
}
