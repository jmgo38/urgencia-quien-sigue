package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

func TestEventosDesordenados_rechazosSinMutar(t *testing.T) {
	m := newMotor()
	ctx := context.Background()
	ts := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		nombre string
		ev     domain.Evento
	}{
		{
			nombre: "alta_sin_paciente",
			ev:     domain.Evento{EventID: "D-1", PacienteID: "PAC-D1", Tipo: domain.TipoAlta, Timestamp: ts},
		},
		{
			nombre: "inicio_sin_triage",
			ev: domain.Evento{
				EventID: "D-2", PacienteID: "PAC-D2", Tipo: domain.TipoInicioAtencion,
				Timestamp: ts, Box: "BOX-1",
			},
		},
		{
			nombre: "triage_sin_llegada",
			ev: domain.Evento{
				EventID: "D-3", PacienteID: "PAC-D3", Tipo: domain.TipoTriage,
				Timestamp: ts, Categoria: 3,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.nombre, func(t *testing.T) {
			r, err := m.ProcesarEvento(ctx, tt.ev)
			if err != nil {
				t.Fatal(err)
			}
			if r.Resultado != domain.ResultadoRechazado {
				t.Fatalf("want rechazado got %s (%s)", r.Resultado, r.Motivo)
			}
			p, _ := m.Store.GetPaciente(ctx, tt.ev.PacienteID)
			if p != nil && p.Estado == domain.EstadoEnAtencion {
				t.Fatalf("no debe mutar a en_atencion: %+v", p)
			}
		})
	}

	// Secuencia correcta tras rechazos previos de otros pacientes.
	_, err := m.ProcesarEvento(ctx, domain.Evento{
		EventID: "D-OK1", PacienteID: "PAC-OK", Tipo: domain.TipoLlegada, Timestamp: ts,
	})
	if err != nil {
		t.Fatal(err)
	}
	r, err := m.ProcesarEvento(ctx, domain.Evento{
		EventID: "D-OK2", PacienteID: "PAC-OK", Tipo: domain.TipoTriage, Categoria: 2, Timestamp: ts.Add(time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Resultado != domain.ResultadoAceptado {
		t.Fatalf("secuencia válida rechazada: %s", r.Motivo)
	}

	// Segunda llegada del mismo paciente = rechazo (fuera de orden / ya registrado).
	r2, err := m.ProcesarEvento(ctx, domain.Evento{
		EventID: "D-OK3", PacienteID: "PAC-OK", Tipo: domain.TipoLlegada, Timestamp: ts.Add(2 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if r2.Resultado != domain.ResultadoRechazado {
		t.Fatalf("segunda llegada want rechazado got %s", r2.Resultado)
	}
}

func TestEventosDesordenados_feedKitRechazos(t *testing.T) {
	// Los EV-900x del kit deben rechazarse aunque el feed no esté ordenado por tipo.
	m := newMotor()
	ctx := context.Background()
	evs := []domain.Evento{
		{EventID: "EV-9001", PacienteID: "PAC-240", Tipo: domain.TipoAlta, Timestamp: mustTS("2026-12-16T09:00")},
		{EventID: "EV-9003", PacienteID: "PAC-241", Tipo: domain.TipoInicioAtencion, Timestamp: mustTS("2026-12-16T09:20"), Box: "BOX-2"},
		{EventID: "EV-9004", PacienteID: "PAC-242", Tipo: domain.TipoTriage, Timestamp: mustTS("2026-12-16T09:30"), Categoria: 3},
	}
	for _, ev := range evs {
		r, err := m.ProcesarEvento(ctx, ev)
		if err != nil {
			t.Fatal(err)
		}
		if r.Resultado != domain.ResultadoRechazado {
			t.Fatalf("%s want rechazado got %s", ev.EventID, r.Resultado)
		}
	}
}

func mustTS(s string) time.Time {
	t, err := domain.ParseFechaHora(s)
	if err != nil {
		panic(err)
	}
	return t
}
