package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/camas"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/httpapi"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/memoria"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/reloj"
	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/observabilidad"
)

func main() {
	addr := flag.String("addr", ":8080", "dirección de escucha de la API")
	camasURL := flag.String("camas", "http://127.0.0.1:8081", "URL base del simulador de camas")
	flag.Parse()

	store := memoria.NewStore()
	metrics := observabilidad.NewMetrics()
	beds := camas.NewCliente(*camasURL)
	beds.Metrics = metrics

	motor := &app.Motor{
		Store:   store,
		Beds:    beds,
		Clock:   reloj.Sistema{},
		Alerts:  store,
		Audit:   store,
		Metrics: metrics,
	}

	srv := httpapi.New(motor)
	log.Printf("api escuchando en %s (camas=%s)", *addr, *camasURL)
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}
