package domain

// ResultadoProceso clasificación del procesamiento de un evento (observabilidad).
type ResultadoProceso string

const (
	ResultadoAceptado  ResultadoProceso = "aceptado"
	ResultadoDuplicado ResultadoProceso = "duplicado"
	ResultadoRechazado ResultadoProceso = "rechazado"
)

// ResultadoEvento salida de ProcesarEvento.
type ResultadoEvento struct {
	EventID   string           `json:"event_id"`
	Resultado ResultadoProceso `json:"resultado"`
	Motivo    string           `json:"motivo,omitempty"`
}

// ResumenProceso agregados tras procesar un lote hasta un corte.
type ResumenProceso struct {
	EventosHastaElCorte int      `json:"eventos_hasta_el_corte"`
	Aceptados           int      `json:"aceptados"`
	DuplicadosIgnorados int      `json:"duplicados_ignorados"`
	Rechazados          []string `json:"rechazados"`
}
