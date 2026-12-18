#!/usr/bin/env bash
# Demo CA1: levanta sim+API propios, carga PAC-101..104 y muestra la cola a las 11:05.
# Puertos por defecto 18080/18081 para no chocar con instancias viejas en :8080.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

API_ADDR="${API_ADDR:-:18080}"
CAMAS_ADDR="${CAMAS_ADDR:-:18081}"
API_URL="${API_URL:-http://127.0.0.1${API_ADDR}}"
CAMAS_URL="${CAMAS_URL:-http://127.0.0.1${CAMAS_ADDR}}"

cleanup() {
  if [[ -n "${API_PID:-}" ]]; then kill "$API_PID" 2>/dev/null || true; fi
  if [[ -n "${CAMAS_PID:-}" ]]; then kill "$CAMAS_PID" 2>/dev/null || true; fi
}
trap cleanup EXIT

wait_http() {
  local url="$1" name="$2" n=0
  until curl -sf "$url" >/dev/null 2>&1; do
    n=$((n + 1))
    if [[ $n -gt 60 ]]; then
      echo "timeout esperando $name ($url)" >&2
      exit 1
    fi
    sleep 0.25
  done
}

echo ">> camas-sim $CAMAS_ADDR"
go run ./cmd/camas-sim -addr "$CAMAS_ADDR" -seed 42 -rapido >/tmp/urgencia-camas-demo.log 2>&1 &
CAMAS_PID=$!
wait_http "$CAMAS_URL/estado" "camas-sim"

echo ">> api $API_ADDR"
go run ./cmd/api -addr "$API_ADDR" -camas "$CAMAS_URL" >/tmp/urgencia-api-demo.log 2>&1 &
API_PID=$!
wait_http "$API_URL/health" "api"

echo ">> cargando eventos CA1 (PAC-101..104)"
curl -sf -X POST "$API_URL/eventos" -H 'Content-Type: application/json' -d '[
  {"event_id":"EV-0021","paciente_id":"PAC-104","tipo":"llegada","fecha_hora":"2026-12-16T06:55"},
  {"event_id":"EV-0024","paciente_id":"PAC-104","tipo":"triage","fecha_hora":"2026-12-16T07:00","categoria":4},
  {"event_id":"EV-0103","paciente_id":"PAC-101","tipo":"llegada","fecha_hora":"2026-12-16T09:55"},
  {"event_id":"EV-0106","paciente_id":"PAC-101","tipo":"triage","fecha_hora":"2026-12-16T10:00","categoria":3},
  {"event_id":"EV-0107","paciente_id":"PAC-102","tipo":"llegada","fecha_hora":"2026-12-16T10:00"},
  {"event_id":"EV-0109","paciente_id":"PAC-102","tipo":"triage","fecha_hora":"2026-12-16T10:05","categoria":4},
  {"event_id":"EV-0115","paciente_id":"PAC-103","tipo":"llegada","fecha_hora":"2026-12-16T10:15"},
  {"event_id":"EV-0119","paciente_id":"PAC-103","tipo":"triage","fecha_hora":"2026-12-16T10:20","categoria":2}
]' >/dev/null

echo ">> cola al corte 11:05"
curl -sf "$API_URL/cola?corte=2026-12-16T11:05" | python3 -m json.tool

echo
echo ">> métricas Prometheus"
curl -sf "$API_URL/metrics"
echo
echo ">> cambios (audit)"
curl -sf "$API_URL/cambios?paciente_id=PAC-104" | python3 -m json.tool

echo
echo "Demo CA1 OK."
echo "Día completo offline: go run ./cmd/cli -corte 2026-12-16T12:00"
