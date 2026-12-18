package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

// Server handlers HTTP mínimos.
type Server struct {
	Motor *app.Motor
	Mux   *http.ServeMux
}

func New(motor *app.Motor) *Server {
	s := &Server{Motor: motor, Mux: http.NewServeMux()}
	s.Mux.HandleFunc("GET /health", s.health)
	s.Mux.HandleFunc("POST /eventos", s.postEvento)
	s.Mux.HandleFunc("GET /cola", s.getCola)
	s.Mux.HandleFunc("GET /alertas", s.getAlertas)
	return s
}

func (s *Server) Handler() http.Handler { return s.Mux }

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.Motor.ProcesarVacio(r.Context()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "error", "motivo": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) postEvento(w http.ResponseWriter, r *http.Request) {
	var raw struct {
		EventID    string `json:"event_id"`
		PacienteID string `json:"paciente_id"`
		Tipo       string `json:"tipo"`
		Timestamp  string `json:"timestamp"`
		Categoria  int    `json:"categoria"`
		Box        string `json:"box"`
	}
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json inválido"})
		return
	}
	ts, err := time.Parse(time.RFC3339, raw.Timestamp)
	if err != nil && raw.Timestamp != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "timestamp inválido (RFC3339)"})
		return
	}
	ev := domain.Evento{
		EventID:    raw.EventID,
		PacienteID: raw.PacienteID,
		Tipo:       domain.TipoEvento(raw.Tipo),
		Timestamp:  ts,
		Categoria:  raw.Categoria,
		Box:        raw.Box,
	}
	res, err := s.Motor.ProcesarEvento(r.Context(), ev)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) getCola(w http.ResponseWriter, r *http.Request) {
	corte := time.Now().UTC()
	if q := r.URL.Query().Get("corte"); q != "" {
		t, err := time.Parse(time.RFC3339, q)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "corte inválido (RFC3339)"})
			return
		}
		corte = t
	}
	cola, err := s.Motor.ColaAlCorte(r.Context(), corte)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cola": cola, "corte": corte})
}

func (s *Server) getAlertas(w http.ResponseWriter, r *http.Request) {
	if s.Motor.Alerts == nil {
		writeJSON(w, http.StatusOK, map[string]any{"alertas": []any{}})
		return
	}
	list, err := s.Motor.Alerts.List(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alertas": list})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
