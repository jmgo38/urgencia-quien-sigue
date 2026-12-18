# Urgencia — quién sigue

Motor de cola, estados y alertas para un servicio de urgencia **ficticio** (desafío de entrevista). Datos 100 % inventados (`PAC-###`, `EV-####`).

## Cómo probar (demo en 2 comandos)

```bash
go test ./...
./scripts/demo.sh
```

Día completo offline (oráculo 12:00):

```bash
go run ./cmd/cli -corte 2026-12-16T12:00
```

## Docker

Stack local: API, simulador de camas, Prometheus (scrape `api:8080/metrics`) y Grafana (dashboard mínimo).

```bash
docker compose up --build -d
# API http://localhost:18080  |  camas :18081  |  Prometheus :19090  |  Grafana :13000 (admin/admin)
curl -s http://localhost:18080/health
curl -s http://localhost:18080/metrics
```

Puertos host `18xxx`/`13xxx`/`19xxx` evitan choques con otros stacks en `:8080`/`:8081`/`:3000`. Dentro de la red Compose siguen siendo `api:8080` y `camas-sim:8081` (Prometheus scrapea `api:8080/metrics`).

Dashboard aprovisionado: **Urgencia — métricas** (reintentos de asignación + tiempos excedidos). Grafana solo visualiza; las métricas las emite la API.

Parar: `docker compose down`.

## GitHub

El módulo es `github.com/jmgo38/urgencia-quien-sigue`. CI en `.github/workflows/ci.yml` (`go vet`, `go test`, `govulncheck`).

Para publicar (cuando el mantenedor lo pida):

1. Crear el repo remoto en GitHub (nombre sugerido: `urgencia-quien-sigue`, visibilidad a criterio del candidato).
2. `git remote add origin git@github.com:jmgo38/urgencia-quien-sigue.git`
3. `git push -u origin main`

Este checkout **no** incluye remote ni push hasta que se indique explícitamente.

## Docs

| Doc | Contenido |
| --- | --- |
| [docs/problema.md](docs/problema.md) | Contexto y entregables |
| [docs/reglas.md](docs/reglas.md) | R1–R7 y CA1–CA6 |
| [docs/modelo-estados.md](docs/modelo-estados.md) | Estados, cola, escalamiento, alertas |
| [docs/decisiones.md](docs/decisiones.md) | Stack Go, hexagonal, CI, nota prod (bus/store) |
| [data/](data/) | Kit: eventos, oráculos, contrato de camas |

## Requisitos

- Go 1.22+ (local)
- Docker / Compose (opcional, para el stack de métricas)
- `curl` y `python3` (solo para `./scripts/demo.sh`)

## Servicios manuales (sin Docker)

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
| GET | `/metrics` | Prometheus text |
| POST | `/asignar-box` | Asignación vía conector (R5/R6) |

Contadores: `urgencia_asignacion_reintentos_total`, `urgencia_tiempos_excedidos_total`.

## Diseño

- Hexagonal ligera: dominio puro + puertos; adaptadores HTTP, memoria, camas, reloj.
- Conector camas: timeout **3 s**, ≤**2** reintentos, backoff+jitter, clave de idempotencia. **Sin circuit breaker.**
- Imagen Docker única con bins `api` y `camas-sim` (multi-stage).

### Defensa: ¿camas caídas 2 h en un turno de noche?

Sin circuit breaker. Tras timeout/reintentos el paciente queda en `pendiente_de_box`, se emite alerta de fallo y **sigue en la cola** (R6). La cola y el resto del turno no dependen de camas. Cuando camas vuelve, se puede reintentar con la misma clave idempotente.

## Uso de IA

Se usó asistencia de IA (Cursor) para scaffolding hexagonal, conector/sim, cableado de CA, demo/CI/Docker y documentación, partiendo de `docs/` y `data/`. Las reglas R1–R7 y oráculos del kit son la fuente de verdad; la revisión humana valida el comportamiento.

## Layout

```
cmd/api|camas-sim|cli/
scripts/demo.sh
deploy/                 Prometheus + Grafana provisioning
Dockerfile              multi-stage (api + camas-sim)
docker-compose.yml
internal/{domain,ports,app,adaptadores,observabilidad}/
data/  docs/
.github/workflows/ci.yml
```

## CI

GitHub Actions: `go vet`, `go test ./...`, `govulncheck`.
