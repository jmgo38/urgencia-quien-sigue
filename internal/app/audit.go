package app

import (
	"context"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

func (m *Motor) guardarConAudit(ctx context.Context, prev, next *domain.Paciente, eventID string, at time.Time, motivo string) error {
	if err := m.Store.SavePaciente(ctx, next); err != nil {
		return err
	}
	if m.Audit == nil || next == nil {
		return nil
	}
	var de domain.EstadoPaciente
	if prev != nil {
		if prev.Estado == next.Estado &&
			prev.CategoriaEfectiva == next.CategoriaEfectiva &&
			prev.Escalada == next.Escalada {
			return nil
		}
		de = prev.Estado
	}
	if at.IsZero() {
		at = m.now()
	}
	return m.Audit.AppendCambio(ctx, domain.CambioEstado{
		PacienteID: next.ID,
		De:         de,
		A:          next.Estado,
		EventID:    eventID,
		Timestamp:  at,
		Motivo:     motivo,
	})
}
