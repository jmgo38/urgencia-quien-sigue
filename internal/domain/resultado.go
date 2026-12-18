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
	EventID  string
	Resultado ResultadoProceso
	Motivo   string
}
