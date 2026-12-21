package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/camas"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/httpapi"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/memoria"
	"github.com/jmgo38/urgencia-quien-sigue/internal/adaptadores/reloj"
	"github.com/jmgo38/urgencia-quien-sigue/internal/app"
	"github.com/jmgo38/urgencia-quien-sigue/internal/observabilidad"
)

func main() {
	addrFlag := flag.String("addr", "", "dirección de escucha (default :8080 o $PORT)")
	camasFlag := flag.String("camas", "", "URL base del simulador de camas (default $CAMAS_URL o http://127.0.0.1:8081)")
	flag.Parse()

	addr := listenAddr(*addrFlag, "8080")
	camasURL := firstNonEmpty(*camasFlag, os.Getenv("CAMAS_URL"), "http://127.0.0.1:8081")

	store := memoria.NewStore()
	metrics := observabilidad.NewMetrics()
	logger := observabilidad.NewLogger()
	beds := camas.NewCliente(camasURL)
	beds.Metrics = metrics

	motor := &app.Motor{
		Store:   store,
		Beds:    beds,
		Clock:   reloj.Sistema{},
		Alerts:  store,
		Audit:   store,
		Metrics: metrics,
		Log:     logger,
	}

	srv := httpapi.New(motor)
	log.Printf("api escuchando en %s (camas=%s)", addr, camasURL)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
