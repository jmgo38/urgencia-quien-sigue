package domain

import "time"

// Paciente estado agregado de un episodio en urgencia.
type Paciente struct {
	ID                string
	Estado            EstadoPaciente
	CategoriaOriginal int
	CategoriaEfectiva int
	Escalada          bool
	MotivoEscalada    string
	TriageAt          time.Time
	Box               string
	UltimoEventoID    string
}

// EntradaCola proyección ordenable para la cola de espera (R3).
type EntradaCola struct {
	PacienteID         string         `json:"paciente_id"`
	CategoriaEfectiva  int            `json:"categoria_efectiva"`
	Escalada           bool           `json:"escalada"`
	Motivo             string         `json:"motivo,omitempty"`
	EsperaDesdeTriage  time.Duration  `json:"espera_desde_triage"`
	EsperaMinutos      int            `json:"espera_minutos"`
	Estado             EstadoPaciente `json:"estado"`
}

// CambioEstado registro auditable de transición (suma si…).
type CambioEstado struct {
	PacienteID string         `json:"paciente_id"`
	De         EstadoPaciente `json:"de"`
	A          EstadoPaciente `json:"a"`
	EventID    string         `json:"event_id,omitempty"`
	Timestamp  time.Time      `json:"timestamp"`
	Motivo     string         `json:"motivo,omitempty"`
}
