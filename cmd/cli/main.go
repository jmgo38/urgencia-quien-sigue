// CLI: reprocesa el feed de eventos hasta un corte y muestra cola / resumen.
//
//	go run ./cmd/cli -corte 2026-12-16T11:05 -pacientes PAC-101,PAC-102,PAC-103,PAC-104
//	go run ./cmd/cli -corte 2026-12-16T12:00
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/camas"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/memoria"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/reloj"
	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
	"github.com/jmgo38/urgencia-quien-sigue/internal/observabilidad"
)

func main() {
	corteStr := flag.String("corte", "2026-12-16T12:00", "corte temporal (YYYY-MM-DDTHH:MM)")
	eventosPath := flag.String("eventos", "", "ruta a eventos.jsonl (default: data/eventos.jsonl)")
	pacientes := flag.String("pacientes", "", "filtro opcional CSV de paciente_id (p.ej. CA1)")
	flag.Parse()

	corte, err := domain.ParseFechaHora(*corteStr)
	if err != nil {
		fatal(err)
	}
	path := *eventosPath
	if path == "" {
		path, err = app.ResolverDataPath("eventos.jsonl")
		if err != nil {
			fatal(err)
		}
	}
	evs, err := app.CargarEventosJSONL(path)
	if err != nil {
		fatal(err)
	}
	if *pacientes != "" {
		set := map[string]struct{}{}
		for _, p := range strings.Split(*pacientes, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				set[p] = struct{}{}
			}
		}
		filtrados := make([]domain.Evento, 0)
		for _, e := range evs {
			if _, ok := set[e.PacienteID]; ok {
				filtrados = append(filtrados, e)
			}
		}
		evs = filtrados
	}

	store := memoria.NewStore()
	metrics := observabilidad.NewMetrics()
	motor := &app.Motor{
		Store:   store,
		Beds:    &camas.Fake{Box: "BOX-CLI"},
		Clock:   &reloj.Fake{T: corte},
		Alerts:  store,
		Audit:   store,
		Metrics: metrics,
	}

	res, err := motor.ProcesarHastaCorte(context.Background(), evs, corte)
	if err != nil {
		fatal(err)
	}
	cola, err := motor.ColaAlCorte(context.Background(), corte)
	if err != nil {
		fatal(err)
	}

	out := map[string]any{
		"corte":                  corte.Format("2006-01-02T15:04"),
		"eventos_hasta_el_corte": res.EventosHastaElCorte,
		"aceptados":              res.Aceptados,
		"duplicados_ignorados":   res.DuplicadosIgnorados,
		"rechazados":             res.Rechazados,
		"cola":                   cola,
		"metricas":               metrics.Snapshot(),
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "cli: %v\n", err)
	os.Exit(1)
}
