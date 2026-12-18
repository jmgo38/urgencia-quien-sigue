# Urgencia — quién sigue

Motor de cola, estados y alertas para un servicio de urgencia **ficticio** (desafío de entrevista). Datos 100 % inventados (`PAC-###`, `EV-####`).

## Empezar

```bash
git clone https://github.com/jmgo38/urgencia-quien-sigue.git
cd urgencia-quien-sigue
```

Requisitos: Go 1.22+, `curl` y `python3` (para `demo.sh`). Docker/Compose opcionales.

### Tests y demo local

```bash
go test ./...
./scripts/demo.sh
```

Día completo offline (oráculo 12:00):

```bash
go run ./cmd/cli -corte 2026-12-16T12:00
```

### Docker (API + camas + Prometheus + Grafana)

```bash
docker compose up --build -d
curl -s http://localhost:9080/health
```

| Servicio | URL |
| --- | --- |
| API | http://localhost:9080 |
| Camas | http://localhost:9081 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3001 (`admin` / `admin`) |

Dentro de la red Compose: `api:8080`, `camas-sim:8081` (Prometheus scrapea `api:8080/metrics`). Parar: `docker compose down`.

Cola al corte CA1:

```bash
curl -s 'http://localhost:9080/cola?corte=2026-12-16T11:05'
```

### Railway

Dos servicios (api + camas-sim) desde la misma imagen; ver [deploy/railway.md](deploy/railway.md).  
Antes: `railway login` (el CLI debe estar autenticado; no hay tokens en el repo).

## Docs

| Doc | Contenido |
| --- | --- |
| [docs/problema.md](docs/problema.md) | Contexto y entregables |
| [docs/reglas.md](docs/reglas.md) | R1–R7 y CA1–CA6 |
| [docs/modelo-estados.md](docs/modelo-estados.md) | Estados, cola, escalamiento, alertas |
| [docs/decisiones.md](docs/decisiones.md) | Stack Go, hexagonal, CI, nota prod |
| [data/](data/) | Kit: eventos, oráculos, contrato de camas |

## API (endpoints)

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

Sin Docker:

```bash
go run ./cmd/camas-sim -addr :9081 -seed 42 -rapido
go run ./cmd/api -addr :9080 -camas http://127.0.0.1:9081
```

## Diseño

- Hexagonal ligera: dominio puro + puertos; adaptadores HTTP, memoria, camas, reloj.
- Conector camas: timeout **3 s**, ≤**2** reintentos, backoff+jitter, clave de idempotencia. **Sin circuit breaker.**
- Imagen Docker única con bins `api` y `camas-sim` (multi-stage).
- CI: `.github/workflows/ci.yml` (`go vet`, `go test`, `govulncheck`).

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
