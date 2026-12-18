# Urgencia — quién sigue

Motor de cola, estados y alertas para un servicio de urgencia **ficticio** (desafío de entrevista). Datos 100 % inventados (`PAC-###`, `EV-####`).

## Cómo probar (un solo camino)

```bash
# Tests (incluye CA1–CA6 + eventos desordenados)
go test ./...

# Demo CA1: levanta sim+API propios (:18081/:18080), carga PAC-101..104, muestra cola 11:05
./scripts/demo.sh
```

Día completo offline (oráculo 12:00, sin HTTP):

```bash
go run ./cmd/cli -corte 2026-12-16T12:00
```

## Docs

| Doc | Contenido |
| --- | --- |
| [docs/problema.md](docs/problema.md) | Contexto y entregables |
| [docs/reglas.md](docs/reglas.md) | R1–R7 y CA1–CA6 |
| [docs/modelo-estados.md](docs/modelo-estados.md) | Estados, cola, escalamiento, alertas |
| [docs/decisiones.md](docs/decisiones.md) | Stack Go, hexagonal, conector, CI, observabilidad |
| [data/](data/) | Kit: eventos, oráculos, contrato de camas |

## Requisitos

- Go 1.22+
- `curl` y `python3` (solo para `./scripts/demo.sh`)

## Servicios manuales

```bash
go run ./cmd/camas-sim -addr :8081 -seed 42 -rapido
go run ./cmd/api -addr :8080 -camas http://127.0.0.1:8081
```

| Método | Ruta | Uso |
| --- | --- | --- |
| GET | `/health` | Liveness |
| POST | `/eventos` | Uno o array JSON (`fecha_hora` o `timestamp`) |
| GET | `/cola?corte=YYYY-MM-DDTHH:MM` | Cola ordenada (`espera_minutos`) |
| GET | `/alertas` | Alertas emitidas |
| GET | `/estado?corte=` | Cola + alertas + cambios + métricas |
| GET | `/cambios?paciente_id=` | Registro de cambios de estado |
| GET | `/metrics` | Prometheus text (reintentos + tiempos excedidos) |
| POST | `/asignar-box` | Asignación vía conector (R5/R6) |

### Métricas y Grafana

El servicio **emite** contadores en `GET /metrics` (formato Prometheus):

- `urgencia_asignacion_reintentos_total`
- `urgencia_tiempos_excedidos_total`

Prometheus puede scrapear `:8080/metrics`; Grafana solo visualiza (no genera métricas). En local basta `curl /metrics` sin stack OTel.

## Diseño

- Hexagonal ligera: dominio puro + puertos; adaptadores HTTP, memoria, camas, reloj.
- Conector camas: timeout **3 s**, ≤**2** reintentos, backoff+jitter, clave de idempotencia. **Sin circuit breaker.**

### Defensa: ¿camas caídas 2 h en un turno de noche?

Sin circuit breaker. Tras timeout/reintentos el paciente queda en `pendiente_de_box`, se emite alerta de fallo y **sigue en la cola** (R6). La cola y el resto del turno no dependen de camas. Cuando camas vuelve, se puede reintentar asignación con la misma clave idempotente.

## Uso de IA

Se usó asistencia de IA (Cursor) para scaffolding hexagonal, conector/sim, cableado de CA contra el kit y scripts de demo/CI, partiendo de `docs/` y `data/`. Las reglas R1–R7 y oráculos del kit son la fuente de verdad; la revisión humana valida el comportamiento.

## Layout

```
cmd/api/              API HTTP
cmd/camas-sim/        Simulador POST /asignar, GET /estado
cmd/cli/              Reprocesar feed hasta un corte
scripts/demo.sh       Demo CA1 en un comando
internal/domain/      Estados, eventos, cola, tiempos
internal/ports/       EventStore, BedsClient, Clock, Alerts, Audit, Metrics
internal/app/         Motor (R1–R7) + tests CA
internal/adaptadores/ httpapi, memoria, camas, reloj
internal/observabilidad/  logs JSON + métricas stub
data/                 Kit del desafío
docs/                 Problema, reglas, modelo, decisiones
.github/workflows/    CI (vet, test, govulncheck)
```

## CI

GitHub Actions (`.github/workflows/ci.yml`): `go vet`, `go test ./...`, `govulncheck`.
