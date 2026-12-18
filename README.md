# Urgencia — quién sigue

Motor de cola, estados y alertas para un servicio de urgencia ficticio (desafío de entrevista).

## Docs

| Doc | Contenido |
| --- | --- |
| [docs/problema.md](docs/problema.md) | Contexto y entregables |
| [docs/reglas.md](docs/reglas.md) | R1–R7 y CA1–CA6 |
| [docs/modelo-estados.md](docs/modelo-estados.md) | Estados, cola, escalamiento, alertas |
| [docs/decisiones.md](docs/decisiones.md) | Stack Go, hexagonal, conector, CI |
| [data/](data/) | Kit: eventos, oráculos, contrato de camas |

## Requisitos

- Go 1.22+

## Cómo correr

```bash
# Simulador de camas (puerto 8081)
go run ./cmd/camas-sim -addr :8081 -seed 42 -rapido

# API (puerto 8080)
go run ./cmd/api -addr :8080 -camas http://127.0.0.1:8081
```

Health:

```bash
curl -s http://127.0.0.1:8080/health
```

Endpoints mínimos: `GET /health`, `POST /eventos`, `GET /cola`, `GET /alertas`.

## Tests

```bash
go test ./...
```

Las tablas CA1–CA6 están esqueletadas (`t.Skip`) hasta cablear oráculos de `data/ejemplos_aceptacion.json`.

## Diseño breve

- Hexagonal ligera: `internal/domain` + `ports` + `app`; adaptadores en `internal/adaptadores/`.
- Conector de camas: timeout 3 s, ≤2 reintentos, backoff+jitter, clave de idempotencia. **Sin circuit breaker.**
- Si camas no responde (incluso caídas ~2 h): estado `pendiente_de_box`, alerta, paciente **sigue en cola**.

## Uso de IA

Placeholder: se usó asistencia de IA para scaffolding (layout, stubs, CI) a partir de `docs/` y `data/`. La lógica de aceptación CA1–CA6 y el refinamiento del dominio quedan a cargo del candidato.

## Layout

```
cmd/api/            API HTTP
cmd/camas-sim/      Simulador POST /asignar, GET /estado
internal/domain/    Estados, eventos, alertas
internal/ports/     EventStore, BedsClient, Clock, Alerts, Queue
internal/app/       Casos de uso (mínimos)
internal/adaptadores/{httpapi,memoria,camas,reloj}/
data/               Kit del desafío
docs/               Problema, reglas, modelo, decisiones
```
