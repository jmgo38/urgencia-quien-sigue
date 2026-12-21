package observabilidad

import (
	"sync"

	"github.com/jmgo38/urgencia-quien-sigue/internal/ports"
)

// Metrics contadores in-process expuestos como Prometheus text en GET /metrics.
// Emite reintentos de asignación de box y tiempos excedidos / escalamientos.
type Metrics struct {
	mu         sync.Mutex
	reintentos int64
	excedidos  int64
}

func NewMetrics() *Metrics { return &Metrics{} }

func (m *Metrics) AddReintentosAsignacion(n int64) {
	if m == nil || n == 0 {
		return
	}
	m.mu.Lock()
	m.reintentos += n
	m.mu.Unlock()
}

func (m *Metrics) IncTiempoExcedido() {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.excedidos++
	m.mu.Unlock()
}

func (m *Metrics) Snapshot() ports.MetricsSnapshot {
	if m == nil {
		return ports.MetricsSnapshot{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return ports.MetricsSnapshot{
		ReintentosAsignacion: m.reintentos,
		TiemposExcedidos:     m.excedidos,
	}
}
