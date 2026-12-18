package domain

import "time"

// TipoAlerta tipos de alerta del dominio (R4, R6, R7).
type TipoAlerta string

const (
	AlertaTiempoExcedido   TipoAlerta = "tiempo_excedido"
	AlertaFalloAsignacion  TipoAlerta = "fallo_asignacion_box"
	AlertaSaturacionC3     TipoAlerta = "saturacion_c3"
)

// Alerta emisión registrada.
type Alerta struct {
	Tipo       TipoAlerta
	PacienteID string
	Mensaje    string
	Timestamp  time.Time
}
