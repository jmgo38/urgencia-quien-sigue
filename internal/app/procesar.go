package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
	"github.com/jmgo38/urgencia-quien-sigue/internal/ports"
)

// Motor casos de uso mínimos: procesar eventos y consultar cola/alertas/health.
// La lógica completa de cola/CA se implementará en iteraciones siguientes;
// aquí hay un camino feliz mínimo + defensa R6 (pendiente_de_box).
type Motor struct {
	Store  ports.EventStore
	Beds   ports.BedsClient
	Clock  ports.Clock
	Alerts ports.Alerts
}

// ProcesarEvento aplica un evento con idempotencia básica (R1 stub).
func (m *Motor) ProcesarEvento(ctx context.Context, ev domain.Evento) (domain.ResultadoEvento, error) {
	if ev.EventID == "" {
		return domain.ResultadoEvento{Resultado: domain.ResultadoRechazado, Motivo: "event_id vacío"}, nil
	}
	if _, ok := domain.TiposValidos()[ev.Tipo]; !ok {
		return domain.ResultadoEvento{
			EventID:   ev.EventID,
			Resultado: domain.ResultadoRechazado,
			Motivo:    fmt.Sprintf("tipo inválido: %s", ev.Tipo),
		}, nil
	}

	seen, err := m.Store.Seen(ctx, ev.EventID)
	if err != nil {
		return domain.ResultadoEvento{}, err
	}
	if seen {
		return domain.ResultadoEvento{
			EventID:   ev.EventID,
			Resultado: domain.ResultadoDuplicado,
			Motivo:    "event_id ya procesado",
		}, nil
	}

	switch ev.Tipo {
	case domain.TipoLlegada:
		p, err := m.Store.GetPaciente(ctx, ev.PacienteID)
		if err != nil {
			return domain.ResultadoEvento{}, err
		}
		if p != nil {
			_ = m.Store.MarkSeen(ctx, ev.EventID)
			return domain.ResultadoEvento{
				EventID:   ev.EventID,
				Resultado: domain.ResultadoRechazado,
				Motivo:    "paciente ya registrado",
			}, nil
		}
		p = &domain.Paciente{
			ID:             ev.PacienteID,
			Estado:         domain.EstadoRegistrado,
			UltimoEventoID: ev.EventID,
		}
		if err := m.Store.SavePaciente(ctx, p); err != nil {
			return domain.ResultadoEvento{}, err
		}

	case domain.TipoTriage:
		if !domain.CategoriaValida(ev.Categoria) {
			return domain.ResultadoEvento{
				EventID:   ev.EventID,
				Resultado: domain.ResultadoRechazado,
				Motivo:    "categoría inválida",
			}, nil
		}
		p, err := m.Store.GetPaciente(ctx, ev.PacienteID)
		if err != nil {
			return domain.ResultadoEvento{}, err
		}
		if p == nil || p.Estado != domain.EstadoRegistrado {
			_ = m.Store.MarkSeen(ctx, ev.EventID)
			return domain.ResultadoEvento{
				EventID:   ev.EventID,
				Resultado: domain.ResultadoRechazado,
				Motivo:    "triage no aplicable al estado actual",
			}, nil
		}
		p.Estado = domain.EstadoEnEspera
		p.CategoriaOriginal = ev.Categoria
		p.CategoriaEfectiva = ev.Categoria
		p.TriageAt = ev.Timestamp
		p.UltimoEventoID = ev.EventID
		if err := m.Store.SavePaciente(ctx, p); err != nil {
			return domain.ResultadoEvento{}, err
		}

	default:
		// Stub: otros tipos se marcan vistos pero aún no mutan (lógica CA pendiente).
		// Evita romper el camino vacío / health; no implementa cola completa.
	}

	if err := m.Store.MarkSeen(ctx, ev.EventID); err != nil {
		return domain.ResultadoEvento{}, err
	}
	return domain.ResultadoEvento{
		EventID:   ev.EventID,
		Resultado: domain.ResultadoAceptado,
	}, nil
}

// IntentarAsignarBox llama al conector; si falla → pendiente_de_box + alerta (R6).
// Defensa mental: camas caídas 2h → paciente permanece en cola, no se pierde.
func (m *Motor) IntentarAsignarBox(ctx context.Context, pacienteID string) error {
	if m.Beds == nil {
		return fmt.Errorf("beds client no configurado")
	}
	clave := "idem-" + pacienteID
	_, err := m.Beds.Asignar(ctx, pacienteID, clave)
	if err != nil {
		p, gerr := m.Store.GetPaciente(ctx, pacienteID)
		if gerr != nil {
			return gerr
		}
		if p != nil && p.Estado.EnCola() {
			p.Estado = domain.EstadoPendienteBox
			_ = m.Store.SavePaciente(ctx, p)
		}
		if m.Alerts != nil {
			_ = m.Alerts.Emit(ctx, domain.Alerta{
				Tipo:       domain.AlertaFalloAsignacion,
				PacienteID: pacienteID,
				Mensaje:    "sin respuesta útil del conector de camas tras timeout/reintentos",
				Timestamp:  m.now(),
			})
		}
		return err
	}
	return nil
}

// ColaAlCorte proyección mínima (sin orden R3 completo aún): pacientes en cola.
func (m *Motor) ColaAlCorte(ctx context.Context, _ time.Time) ([]domain.EntradaCola, error) {
	ps, err := m.Store.ListEnCola(ctx)
	if err != nil {
		return nil, err
	}
	now := m.now()
	out := make([]domain.EntradaCola, 0, len(ps))
	for _, p := range ps {
		var espera time.Duration
		if !p.TriageAt.IsZero() {
			espera = now.Sub(p.TriageAt)
		}
		out = append(out, domain.EntradaCola{
			PacienteID:        p.ID,
			CategoriaEfectiva: p.CategoriaEfectiva,
			Escalada:          p.Escalada,
			EsperaDesdeTriage: espera,
			Estado:            p.Estado,
		})
	}
	return out, nil
}

func (m *Motor) now() time.Time {
	if m.Clock != nil {
		return m.Clock.Now()
	}
	return time.Now().UTC()
}

// ProcesarVacio camino feliz mínimo: sin eventos, sin error.
func (m *Motor) ProcesarVacio(ctx context.Context) error {
	_, err := m.Store.ListEnCola(ctx)
	return err
}
