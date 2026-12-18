package domain

import "time"

// Paciente estado agregado de un episodio en urgencia.
type Paciente struct {
	ID                 string
	Estado             EstadoPaciente
	CategoriaOriginal  int
	CategoriaEfectiva  int
	Escalada           bool
	MotivoEscalada     string
	TriageAt           time.Time
	Box                string
	UltimoEventoID     string
}

// EntradaCola proyección ordenable para la cola de espera (R3).
type EntradaCola struct {
	PacienteID        string
	CategoriaEfectiva int
	Escalada          bool
	EsperaDesdeTriage time.Duration
	Estado            EstadoPaciente
}
