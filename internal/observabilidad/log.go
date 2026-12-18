package observabilidad

import (
	"encoding/json"
	"io"
	"os"
	"time"
)

// Logger stub de logs JSON estructurados (event_id, paciente_id, resultado, motivo).
// OTel/Prometheus quedan como extensión posterior (docs/decisiones.md §5).
type Logger struct {
	Out io.Writer
}

func NewLogger() *Logger {
	return &Logger{Out: os.Stdout}
}

type EventLog struct {
	TS         time.Time `json:"ts"`
	EventID    string    `json:"event_id,omitempty"`
	PacienteID string    `json:"paciente_id,omitempty"`
	Resultado  string    `json:"resultado,omitempty"`
	Motivo     string    `json:"motivo,omitempty"`
	Msg        string    `json:"msg,omitempty"`
}

func (l *Logger) Event(e EventLog) {
	if l == nil || l.Out == nil {
		return
	}
	if e.TS.IsZero() {
		e.TS = time.Now().UTC()
	}
	_ = json.NewEncoder(l.Out).Encode(e)
}
