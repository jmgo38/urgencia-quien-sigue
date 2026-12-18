package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

// Server handlers HTTP.
type Server struct {
	Motor *app.Motor
	Mux   *http.ServeMux
}

func New(motor *app.Motor) *Server {
	s := &Server{Motor: motor, Mux: http.NewServeMux()}
	s.Mux.HandleFunc("GET /health", s.health)
	s.Mux.HandleFunc("POST /eventos", s.postEventos)
	s.Mux.HandleFunc("POST /eventos/batch", s.postEventos)
	s.Mux.HandleFunc("GET /cola", s.getCola)
	s.Mux.HandleFunc("GET /alertas", s.getAlertas)
	s.Mux.HandleFunc("GET /estado", s.getEstado)
	s.Mux.HandleFunc("POST /asignar-box", s.postAsignarBox)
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

type eventoIn struct {
	EventID    string `json:"event_id"`
	PacienteID string `json:"paciente_id"`
	Tipo       string `json:"tipo"`
	Timestamp  string `json:"timestamp"`
	FechaHora  string `json:"fecha_hora"`
	Categoria  int    `json:"categoria"`
	Box        string `json:"box"`
}

func (e eventoIn) toDomain() (domain.Evento, error) {
	raw := e.FechaHora
	if raw == "" {
		raw = e.Timestamp
	}
	var ts time.Time
	var err error
	if raw != "" {
		ts, err = domain.ParseFechaHora(raw)
		if err != nil {
			return domain.Evento{}, err
		}
	}
	return domain.Evento{
		EventID:    e.EventID,
		PacienteID: e.PacienteID,
		Tipo:       domain.TipoEvento(e.Tipo),
		Timestamp:  ts,
		Categoria:  e.Categoria,
		Box:        e.Box,
	}, nil
}

func (s *Server) postEventos(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body inválido"})
		return
	}
	// Array o objeto único.
	var muchos []eventoIn
	if len(body) > 0 && body[0] == '[' {
		if err := json.Unmarshal(body, &muchos); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json inválido"})
			return
		}
	} else {
		var uno eventoIn
		if err := json.Unmarshal(body, &uno); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json inválido"})
			return
		}
		muchos = []eventoIn{uno}
	}

	resultados := make([]domain.ResultadoEvento, 0, len(muchos))
	for _, raw := range muchos {
		ev, err := raw.toDomain()
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		res, err := s.Motor.ProcesarEvento(r.Context(), ev)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		resultados = append(resultados, res)
	}
	if len(resultados) == 1 {
		writeJSON(w, http.StatusOK, resultados[0])
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"resultados": resultados})
}

func (s *Server) getCola(w http.ResponseWriter, r *http.Request) {
	corte, err := parseCorte(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cola, err := s.Motor.ColaAlCorte(r.Context(), corte)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cola": cola, "corte": corte.Format("2006-01-02T15:04")})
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

func (s *Server) getEstado(w http.ResponseWriter, r *http.Request) {
	corte, err := parseCorte(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	st, err := s.Motor.Estado(r.Context(), corte)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) postAsignarBox(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PacienteID string `json:"paciente_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PacienteID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "paciente_id requerido"})
		return
	}
	asig, err := s.Motor.IntentarAsignarBox(r.Context(), req.PacienteID)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error":  err.Error(),
			"estado": string(domain.EstadoPendienteBox),
		})
		return
	}
	writeJSON(w, http.StatusOK, asig)
}

func parseCorte(r *http.Request) (time.Time, error) {
	q := r.URL.Query().Get("corte")
	if q == "" {
		return time.Now().UTC(), nil
	}
	return domain.ParseFechaHora(q)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
