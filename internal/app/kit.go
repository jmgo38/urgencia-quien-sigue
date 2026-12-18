package app

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

// EventoKit forma JSONL del kit (fecha_hora en lugar de timestamp).
type EventoKit struct {
	EventID    string `json:"event_id"`
	PacienteID string `json:"paciente_id"`
	Tipo       string `json:"tipo"`
	FechaHora  string `json:"fecha_hora"`
	Categoria  int    `json:"categoria"`
	Box        string `json:"box"`
}

// CargarEventosJSONL lee data/eventos.jsonl (u otra ruta).
func CargarEventosJSONL(path string) ([]domain.Evento, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := make([]domain.Evento, 0, 320)
	sc := bufio.NewScanner(f)
	// líneas pueden ser largas; default basta para este kit
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var raw EventoKit
		if err := json.Unmarshal(line, &raw); err != nil {
			return nil, fmt.Errorf("jsonl: %w", err)
		}
		ts, err := domain.ParseFechaHora(raw.FechaHora)
		if err != nil {
			return nil, fmt.Errorf("event %s: %w", raw.EventID, err)
		}
		out = append(out, domain.Evento{
			EventID:    raw.EventID,
			PacienteID: raw.PacienteID,
			Tipo:       domain.TipoEvento(raw.Tipo),
			Timestamp:  ts,
			Categoria:  raw.Categoria,
			Box:        raw.Box,
		})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// ResolverDataPath busca data/ relativo al cwd o a padres (tests / binarios).
func ResolverDataPath(nombre string) (string, error) {
	candidates := []string{
		filepath.Join("data", nombre),
		filepath.Join("..", "data", nombre),
		filepath.Join("..", "..", "data", nombre),
		filepath.Join("..", "..", "..", "data", nombre),
		filepath.Join("..", "..", "..", "..", "data", nombre),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs, nil
		}
	}
	return "", fmt.Errorf("no se encontró data/%s", nombre)
}
