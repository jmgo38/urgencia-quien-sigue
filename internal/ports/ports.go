package ports

import (
	"context"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

// EventStore persiste eventos procesados (idempotencia por event_id) y estado.
type EventStore interface {
	Seen(ctx context.Context, eventID string) (bool, error)
	MarkSeen(ctx context.Context, eventID string) error
	GetPaciente(ctx context.Context, pacienteID string) (*domain.Paciente, error)
	SavePaciente(ctx context.Context, p *domain.Paciente) error
	ListEnCola(ctx context.Context) ([]domain.Paciente, error)
	ListPacientes(ctx context.Context) ([]domain.Paciente, error)
}

// AuditLog registro append-only de cambios de estado.
type AuditLog interface {
	AppendCambio(ctx context.Context, c domain.CambioEstado) error
	ListCambios(ctx context.Context, pacienteID string) ([]domain.CambioEstado, error)
}

// AsignacionBox resultado de una asignación exitosa.
type AsignacionBox struct {
	PacienteID string
	Box        string
}

// BedsClient conector al sistema de camas (R5/R6).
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

// Metrics contadores mínimos (OTel stubs).
type Metrics interface {
	AddReintentosAsignacion(n int64)
	IncTiempoExcedido()
	Snapshot() MetricsSnapshot
}

// MetricsSnapshot valores actuales de contadores.
type MetricsSnapshot struct {
	ReintentosAsignacion int64 `json:"reintentos_asignacion"`
	TiemposExcedidos     int64 `json:"tiempos_excedidos"`
}
