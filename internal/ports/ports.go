package ports

import (
	"context"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

// EventStore persiste eventos procesados (idempotencia por event_id) y estado.
type EventStore interface {
	// Seen retorna true si event_id ya fue procesado.
	Seen(ctx context.Context, eventID string) (bool, error)
	// MarkSeen marca event_id como procesado (idempotencia).
	MarkSeen(ctx context.Context, eventID string) error
	// GetPaciente obtiene el paciente o nil si no existe.
	GetPaciente(ctx context.Context, pacienteID string) (*domain.Paciente, error)
	SavePaciente(ctx context.Context, p *domain.Paciente) error
	ListEnCola(ctx context.Context) ([]domain.Paciente, error)
}

// Queue proyección de cola de espera ordenada (R3). Al corte se materializa desde EventStore.
type Queue interface {
	ColaAlCorte(ctx context.Context, corte time.Time) ([]domain.EntradaCola, error)
}

// AsignacionBox resultado de una asignación exitosa.
type AsignacionBox struct {
	PacienteID string
	Box        string
}

// BedsClient conector al sistema de camas (R5/R6).
// Contrato operativo: timeout 3s por intento, ≤2 reintentos, clave de idempotencia.
// Sin circuit breaker: si camas cae horas, el paciente queda pendiente_de_box y en cola.
type BedsClient interface {
	Asignar(ctx context.Context, pacienteID, claveIdempotencia string) (AsignacionBox, error)
}

// Clock tiempo inyectable para cortes y saturación.
type Clock interface {
	Now() time.Time
}

// Alerts emisión de alertas de dominio.
type Alerts interface {
	Emit(ctx context.Context, a domain.Alerta) error
	List(ctx context.Context) ([]domain.Alerta, error)
}
