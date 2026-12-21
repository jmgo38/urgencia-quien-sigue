// Simulador del sistema de camas según data/sistema_camas_simulado.md.
//
//	POST /asignar {"paciente_id","clave"} → {"paciente_id","box"}
//	GET  /estado  → lista de asignaciones
//
// Latencia 0–6s (÷10 en -rapido), 503 1 de cada 5, idempotencia por clave.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func main() {
	addrFlag := flag.String("addr", "", "dirección de escucha (default :8081 o $PORT)")
	seed := flag.Int64("seed", 42, "semilla reproducible")
	rapido := flag.Bool("rapido", false, "modo rápido: esperas ÷ 10")
	flag.Parse()

	addr := listenAddr(*addrFlag, "8081")
	sim := newSim(*seed, *rapido)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /asignar", sim.asignar)
	mux.HandleFunc("GET /estado", sim.estado)

	log.Printf("camas-sim escuchando en %s (seed=%d rapido=%v)", addr, *seed, *rapido)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func listenAddr(flagVal, defaultPort string) string {
	if flagVal != "" {
		return flagVal
	}
	if p := os.Getenv("PORT"); p != "" {
		if strings.HasPrefix(p, ":") {
			return p
		}
		return ":" + p
	}
	return ":" + defaultPort
}

type sim struct {
	mu      sync.Mutex
	rng     *rand.Rand
	rapido  bool
	byClave map[string]asignacion // idempotencia
	byPac   map[string]string     // paciente → box (anti doble box)
	seq     int
}

type asignacion struct {
	PacienteID string `json:"paciente_id"`
	Box        string `json:"box"`
	Clave      string `json:"clave"`
}

func newSim(seed int64, rapido bool) *sim {
	return &sim{
		rng:     rand.New(rand.NewSource(seed)),
		rapido:  rapido,
		byClave: make(map[string]asignacion),
		byPac:   make(map[string]string),
	}
}

func (s *sim) asignar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PacienteID string `json:"paciente_id"`
		Clave      string `json:"clave"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PacienteID == "" || req.Clave == "" {
		http.Error(w, `{"error":"paciente_id y clave requeridos"}`, http.StatusBadRequest)
		return
	}

	// Latencia 0–6s (÷10 en rápido). rng solo bajo mutex.
	s.mu.Lock()
	maxMs := 6000
	if s.rapido {
		maxMs = 600
	}
	delay := time.Duration(s.rng.Intn(maxMs+1)) * time.Millisecond
	s.mu.Unlock()

	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-r.Context().Done():
		return
	case <-timer.C:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Idempotencia: misma clave → mismo box, sin nueva asignación.
	if prev, ok := s.byClave[req.Clave]; ok {
		writeJSON(w, http.StatusOK, asignacion{
			PacienteID: prev.PacienteID,
			Box:        prev.Box,
			Clave:      req.Clave,
		})
		return
	}

	// 503 1 de cada 5 (antes de asignar).
	if s.rng.Intn(5) == 0 {
		http.Error(w, `{"error":"servicio temporalmente no disponible"}`, http.StatusServiceUnavailable)
		return
	}

	s.seq++
	box := fmt.Sprintf("BOX-%d", s.seq)
	a := asignacion{PacienteID: req.PacienteID, Box: box, Clave: req.Clave}
	s.byClave[req.Clave] = a
	s.byPac[req.PacienteID] = box
	writeJSON(w, http.StatusOK, a)
}

func (s *sim) estado(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]asignacion, 0, len(s.byClave))
	for _, a := range s.byClave {
		list = append(list, a)
	}
	writeJSON(w, http.StatusOK, map[string]any{"asignaciones": list})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
