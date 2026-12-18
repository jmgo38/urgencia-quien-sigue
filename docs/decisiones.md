# Decisiones técnicas — Urgencia (quién sigue)

Decisiones de diseño para implementar el motor de cola, estados y alertas. Sin código; alineado a `problema.md`, `modelo-estados.md` y `reglas.md` (R1–R7, CA1–CA6).

---

## 1. Stack

- **Lenguaje:** Go (expertise del candidato; tipado estático, tests de tabla nativos, buen fit para servicios HTTP y concurrencia).
- **Módulo estándar:** `net/http` (o router mínimo si hace falta); sin framework web pesado.
- **Sin BDD:** no Gherkin/Cucumber; los Given/When/Then del enunciado se cubren con tablas en `testing` de Go.

---

## 2. Arquitectura: hexagonal ligera

Núcleo de dominio puro (estados, cola, escalamiento, alertas). Los adaptadores entran/salen por **puertos**:

| Puerto | Responsabilidad |
| --- | --- |
| Eventos | Ingesta y validación de eventos (API / feed / tests). |
| Cola / estado | Persistencia en memoria (o repositorio) del paciente, cola y alertas. |
| Camas | Conector HTTP al simulador de asignación de box. |
| Reloj / alertas | Tiempo inyectable (cortes, saturación por hora, timeouts) y emisión de alertas. |

**Por qué hexagonal aquí (y no POD puro):** el problema mezcla reglas de dominio estables (R1–R7) con adaptadores volátiles (HTTP, simulador de camas, reloj). Los puertos permiten:

- Testear CA1–CA6 y eventos desordenados/duplicados sin red.
- Sustituir el conector de camas por un fake con latencia/fallos controlados.
- Inyectar reloj para cortes (`11:05`, `12:00`) sin sleeps reales.

**Alternativa descartada / secundaria — POD puro:** empaquetar por “capacidad” (paquete `cola`, `camas`, `alertas`) sin puertos explícitos. Sirve en un script único, pero acopla dominio a HTTP y al reloj del sistema; dificulta reintentos idempotentes y oráculos temporales. Queda como estilo interno de carpetas solo si no se confunde con el borde hexagonal.

---

## 3. Entrega

| Pieza | Decisión |
| --- | --- |
| API HTTP | Procesar eventos, consultar cola, alertas y estado; suficiente para demo y CA. |
| Simulador de camas | Propio, según contrato del kit (`sistema_camas_simulado.md`): latencia, 503, idempotencia. |
| CLI | Opcional y mínima (p. ej. reprocesar `eventos.jsonl` hasta un corte). Solo si aporta a demos/CI. |
| UI | Fuera de alcance. |
| Auth | Fuera de alcance. |

---

## 4. Conector de camas

Contrato operativo (R5/R6, CA5):

- **Timeout** máximo por intento: **3 s**.
- **Reintentos:** hasta **2** (mismo request lógico).
- **Clave de idempotencia** por paciente: misma clave en cada reintento → sin doble box.
- **Backoff:** exponencial corto con jitter (ej. base **200 ms → 400 ms**, ± jitter).
- Si agota timeout/reintentos sin respuesta útil → estado **`pendiente_de_box`**, **alerta** de fallo, paciente **sigue en cola**.
- **Métricas** de reintentos (conteo, éxito/fallo tras reintento).

---

## 5. Observabilidad

- **Logs:** estructurados **JSON** (event_id, paciente_id, resultado: aceptado / duplicado / rechazado, motivo).
- **OpenTelemetry**
  - **Traces:** spans en *procesar evento* y *asignar box* (incluye reintentos).
  - **Métricas (emisión en el servicio):** el servicio **emite** vía OTel, como “suma si…”, al menos:
    - reintentos de asignación de box;
    - tiempos excedidos (y escalamientos asociados).
  - (Opcional) latencia de asignación.
- **Export / visualización:** **Prometheus** como backend de métricas + **Grafana** para paneles gráficos (alternativa open source a Datadog/Kibana para métricas). **El servicio emite; Grafana solo visualiza** (no genera las métricas).
- Exportador OTel configurable (p. ej. hacia Prometheus); en local puede ir a stdout/noop sin romper tests.

---

## 6. Tests

- **Unitarios tipo tabla** alineados a **CA1–CA6** (oráculos en `ejemplos_aceptacion.json`).
- Casos explícitos de **eventos desordenados** y **duplicados** (R1), además del kit.
- Reloj y puerto de camas **fake** en tests (sin red real salvo smoke opcional del simulador).
- **Sin BDD** (Gherkin/Cucumber): overhead sin valor; el enunciado Given/When/Then se mapea a filas de tabla en Go testing.

---

## 7. CI

GitHub Actions, como mínimo:

1. `go test ./...`
2. Lint (`golangci-lint` o `staticcheck` + `go vet`)
3. `govulncheck` (o equivalente de vulnerabilidades en deps)

Sin desplegar; el workflow valida calidad en cada push/PR.

---

## 8. Seguridad

- Validación estricta de input (tipos de evento, categoría 1–5, IDs, timestamps).
- **Sin secretos en el repo** (el simulador y la API de demo no requieren credenciales).
- **Sin auth:** fuera de alcance del desafío.
- Superficie mínima: solo endpoints necesarios; no exponer datos sensibles (el kit es ficticio).

---

## 9. Suma si…

| Extra | Enfoque |
| --- | --- |
| Registro de cambios de estado | Append-only por paciente (de → a, evento, timestamp, motivo). |
| Métricas | Emisión OTel en el servicio: reintentos de asignación de box + tiempos excedidos; scrape/export a Prometheus; paneles en Grafana (solo visualización). |
| Eventos desordenados | Suite de tablas más allá del kit; rechazos informados sin mutar estado. |

---

## 10. Layout sugerido de paquetes

```
cmd/
  api/              # proceso HTTP principal
  camas-sim/        # simulador de camas (proceso aparte o mismo binario con flag)
  cli/              # opcional: reprocesar feed hasta un corte
internal/
  domain/           # estados, cola, escalamiento, alertas (puro)
  ports/            # interfaces: Eventos, Cola/Estado, Camas, Reloj
  app/              # casos de uso: ProcesarEvento, AsignarBox, ColaAlCorte
  adaptadores/
    httpapi/        # handlers HTTP
    memoria/        # repositorio en memoria
    camas/          # cliente HTTP del conector
    reloj/          # reloj real / fake
  observabilidad/   # logs JSON, OTel
testdata/           # oráculos / fixtures del kit (o symlink a data/)
docs/               # problema, reglas, modelo, decisiones
.github/workflows/  # CI
```

El dominio no importa `adaptadores`; solo al revés (regla hexagonal).

---

## 11. Docker local (puertos host)

`docker-compose.yml` publica API `:9080`, camas `:9081`, Prometheus `:9090`, Grafana `:3001` para evitar choques frecuentes con `:8080`/`:8081`/`:3000` en la máquina del desarrollador. Dentro de la red Compose los servicios siguen en `8080`/`8081`.

---

## 12. Nota producción (fuera de alcance del demo)

El store en memoria basta para el desafío y la demo local. En producción el puerto `EventStore` / audit se sustituiría por un store durable (p. ej. Postgres o un event log) y la ingesta de eventos por un bus (Kafka/NATS/SQS) detrás del mismo puerto de aplicación, sin cambiar las reglas R1–R7. El conector de camas seguiría siendo un adaptador HTTP con timeout, reintentos e idempotencia; sin circuit breaker obligatorio en v1 (la defensa operativa sigue siendo `pendiente_de_box` + alerta + cola intacta).
