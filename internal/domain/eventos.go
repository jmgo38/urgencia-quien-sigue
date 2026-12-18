package domain

import "time"

// TipoEvento tipos válidos del kit (R1).
type TipoEvento string

const (
	TipoLlegada         TipoEvento = "llegada"
	TipoTriage          TipoEvento = "triage"
	TipoInicioAtencion  TipoEvento = "inicio_atencion"
	TipoAlta            TipoEvento = "alta"
	TipoHospitalizacion TipoEvento = "hospitalizacion"
)

// Evento es la unidad de entrada del motor.
type Evento struct {
	EventID    string     `json:"event_id"`
	PacienteID string     `json:"paciente_id"`
	Tipo       TipoEvento `json:"tipo"`
	Timestamp  time.Time  `json:"timestamp"`
	Categoria  int        `json:"categoria,omitempty"` // 1–5 en triage
	Box        string     `json:"box,omitempty"`       // en inicio_atencion
}

// TiposValidos conjunto de tipos aceptados.
func TiposValidos() map[TipoEvento]struct{} {
	return map[TipoEvento]struct{}{
		TipoLlegada:         {},
		TipoTriage:          {},
		TipoInicioAtencion:  {},
		TipoAlta:            {},
		TipoHospitalizacion: {},
	}
}

// CategoriaValida retorna true si c está en 1..5.
func CategoriaValida(c int) bool {
	return c >= 1 && c <= 5
}
