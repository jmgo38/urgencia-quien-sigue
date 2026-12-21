package camas

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/ports"
)

const (
	// TimeoutPorIntento máximo por intento HTTP (R5).
	TimeoutPorIntento = 3 * time.Second
	// MaxReintentos reintentos adicionales del mismo request lógico (R5: ≤2).
	MaxReintentos = 2
	backoffBase   = 200 * time.Millisecond
)

// Cliente HTTP hacia el simulador de camas.
// Sin circuit breaker: fallos prolongados → pendiente_de_box en la capa de aplicación.
type Cliente struct {
	BaseURL    string
	HTTPClient *http.Client
	Metrics    ports.Metrics
	// Contadores locales (además de Metrics); seguros para uso concurrente.
	RetriesTotal atomic.Int64
	RetriesOK    atomic.Int64
	RetriesFail  atomic.Int64
}

func NewCliente(baseURL string) *Cliente {
	return &Cliente{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: TimeoutPorIntento,
		},
	}
}

type asignarReq struct {
	PacienteID string `json:"paciente_id"`
	Clave      string `json:"clave"`
}

type asignarResp struct {
	PacienteID string `json:"paciente_id"`
	Box        string `json:"box"`
}

// Asignar llama POST /asignar con timeout 3s, hasta 2 reintentos, misma clave idempotente.
func (c *Cliente) Asignar(ctx context.Context, pacienteID, claveIdempotencia string) (ports.AsignacionBox, error) {
	var lastErr error
	intentos := 1 + MaxReintentos
	retriedThisCall := false

	for i := 0; i < intentos; i++ {
		if i > 0 {
			retriedThisCall = true
			c.RetriesTotal.Add(1)
			if c.Metrics != nil {
				c.Metrics.AddReintentosAsignacion(1)
			}
			if err := sleepBackoff(ctx, i); err != nil {
				if retriedThisCall {
					c.RetriesFail.Add(1)
				}
				return ports.AsignacionBox{}, err
			}
		}

		box, err := c.unIntento(ctx, pacienteID, claveIdempotencia)
		if err == nil {
			if retriedThisCall {
				c.RetriesOK.Add(1)
			}
			return box, nil
		}
		lastErr = err
	}

	if retriedThisCall {
		c.RetriesFail.Add(1)
	}
	return ports.AsignacionBox{}, fmt.Errorf("asignar box agotado tras reintentos: %w", lastErr)
}

func (c *Cliente) unIntento(ctx context.Context, pacienteID, clave string) (ports.AsignacionBox, error) {
	body, err := json.Marshal(asignarReq{PacienteID: pacienteID, Clave: clave})
	if err != nil {
		return ports.AsignacionBox{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/asignar", bytes.NewReader(body))
	if err != nil {
		return ports.AsignacionBox{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return ports.AsignacionBox{}, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return ports.AsignacionBox{}, fmt.Errorf("camas HTTP %d: %s", resp.StatusCode, string(raw))
	}

	var out asignarResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return ports.AsignacionBox{}, fmt.Errorf("decode asignar: %w", err)
	}
	if out.Box == "" {
		return ports.AsignacionBox{}, fmt.Errorf("respuesta sin box")
	}
	return ports.AsignacionBox{PacienteID: out.PacienteID, Box: out.Box}, nil
}

func sleepBackoff(ctx context.Context, intento int) error {
	// intento 1 → ~200ms, intento 2 → ~400ms, ± jitter.
	base := backoffBase * time.Duration(1<<(intento-1))
	jitter := time.Duration(rand.Int63n(int64(base / 2)))
	d := base - base/4 + jitter
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Fake BedsClient en memoria para tests (sin red).
type Fake struct {
	Box     string
	Err     error
	Calls   int
	LastKey string
	Keys    []string
}

func (f *Fake) Asignar(_ context.Context, pacienteID, clave string) (ports.AsignacionBox, error) {
	f.Calls++
	f.LastKey = clave
	f.Keys = append(f.Keys, clave)
	if f.Err != nil {
		return ports.AsignacionBox{}, f.Err
	}
	box := f.Box
	if box == "" {
		box = "BOX-FAKE"
	}
	return ports.AsignacionBox{PacienteID: pacienteID, Box: box}, nil
}
