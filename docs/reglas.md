# Reglas operativas (R1–R7) y criterios de aceptación (CA1–CA6)

Documento operativo. Los oráculos numéricos viven en el kit; aquí se describe el comportamiento esperado y el cruce con los archivos de uploads.

## R1 — Eventos válidos, idempotencia y orden

- Solo se aceptan tipos válidos del kit: `llegada`, `triage` (con categoría 1–5), `inicio_atencion` (con box), `alta`, `hospitalizacion`.
- **Idempotencia por `event_id`**: si llega un `event_id` ya procesado, se ignora (no se reaplica). En el oráculo del corte 12:00 hay `duplicados_ignorados: 5` (`/cursor/stores/self/uploads/ejemplos_aceptacion.json`).
- **Fuera de orden**: si un evento no es aplicable al estado actual del paciente (p. ej. alta sin triage previo, o secuencia imposible), se **rechaza** y se **informa** (lista de rechazos). Oráculo: `rechazados` = `EV-9001`, `EV-9003`, `EV-9004`, `EV-0111` al procesar hasta `2026-12-16T12:00`.
- El stream de `/cursor/stores/self/uploads/eventos.jsonl` **no** viene ordenado por llegada al sistema: el motor debe ser tolerante.

## R2 — Tiempos objetivo (triage → inicio de atención)

Unidad: minutos desde el triage hasta el inicio de atención. Fuente: `/cursor/stores/self/uploads/tiempos_objetivo.json`.

| Categoría | Objetivo (min) |
| --- | ---: |
| C1 | 0 |
| C2 | 10 |
| C3 | 60 |
| C4 | 120 |
| C5 | 240 |

## R3 — Orden de la cola de espera

1. Menor categoría vigente primero (C1 antes que C2, …).
2. A igualdad de categoría: mayor tiempo de espera primero.

La cola esperada de CA1/CA2 (corte 11:05, solo PAC-101…PAC-104) y la del día completo (corte 12:00) están en `/cursor/stores/self/uploads/ejemplos_aceptacion.json`.

## R4 — Escalamiento por tiempo excedido (×2)

- Aplica a pacientes en **C3, C4 o C5** en espera.
- Si la espera (desde triage) es **> 2 × objetivo** de su categoría (R2), sube **1 categoría** (p. ej. C4 → C3).
- Solo **una vez** por paciente.
- Debe quedar registrado el **motivo** (flag de escalada + texto).
- Ejemplo de oráculo (PAC-104 en CA1/CA2): `categoria_efectiva: 3`, `escalada: true`, motivo `escalada de C4 a C3: espera 245 min > 2 x 120 min`.
- «Esperando en C3» (p. ej. saturación R7) se mide con la **categoría vigente** después del escalamiento (`LEEME.txt`).

## R5 — Conector de camas

Contrato y comportamiento del simulador: `/cursor/stores/self/uploads/sistema_camas_simulado.md`.

- El conector espera como máximo **3 s**, reintenta como máximo **2** veces y usa una **clave de idempotencia** por paciente (misma clave en cada reintento → mismo box, sin doble asignación).
- El sistema simulado: latencia **0–6 s**, falla HTTP 503 **1 de cada 5**; `POST /asignar` con `paciente_id` + `clave`; `GET /estado` para verificar asignaciones.
- Recomendado en el kit: semilla reproducible y modo rápido (esperas ÷ 10) para pruebas.

## R6 — Sin respuesta del conector

Si no hay respuesta útil tras timeout/reintentos:

- El paciente queda **pendiente de box**.
- Se emite **alerta** de fallo de asignación.
- El paciente **sigue en la cola** de espera (no se da por atendido).

## R7 — Alerta de saturación C3

- Si hay **≥ 5** personas con categoría vigente **C3** esperando → alerta de saturación.
- Como máximo **1 alerta por hora**.
- Marcas de tiempo esperadas a lo largo del día: campo `alertas_saturacion_a_lo_largo_del_dia` en `/cursor/stores/self/uploads/ejemplos_aceptacion.json`.

---

## Tabla CA1–CA6 (dado / cuando / entonces)

| CA | Dado | Cuando | Entonces |
| --- | --- | --- | --- |
| **CA1** | Eventos de PAC-101, PAC-102, PAC-103 y PAC-104 hasta el corte `2026-12-16T11:05` | Se calcula la cola de espera | Orden: PAC-103 (C2), PAC-104 (C3 escalada), PAC-101 (C3), PAC-102 (C4) — oráculo `criterios_1_y_2.cola_esperada` |
| **CA2** | Mismo corte y pacientes que CA1; PAC-104 con espera 245 min desde triage C4 | Se aplica R4 | PAC-104 aparece con `categoria_efectiva: 3`, `escalada: true` y motivo de escalada C4→C3 (> 2 × 120 min) |
| **CA3** | Stream de eventos del kit hasta `2026-12-16T12:00` | Se procesan todos los eventos hasta el corte | `eventos_hasta_el_corte: 161`; `duplicados_ignorados: 5`; rechazados `EV-9001`, `EV-9003`, `EV-9004`, `EV-0111` (R1) |
| **CA4** | Mismo procesamiento que CA3 | Se materializa la cola al corte 12:00 | Coincide con `dia_completo.cola_esperada` (categoría efectiva y flag `escalada` por paciente) |
| **CA5** | Conector según R5/R6 y simulador del kit | Se solicita asignación de box (timeout 3 s, ≤2 reintentos, clave idempotente); ante fallo o sin respuesta | No hay doble box; si no hay respuesta → estado `pendiente_de_box`, alerta, paciente permanece en cola |
| **CA6** | Pacientes en espera con categoría vigente C3 | En algún instante hay ≥ 5 en C3 esperando | Se emite alerta de saturación, máx. 1 por hora; marcas del día en `alertas_saturacion_a_lo_largo_del_dia` |

### Nota sobre oráculos y tiempos

- Oráculos de cola, duplicados, rechazos y saturación: `/cursor/stores/self/uploads/ejemplos_aceptacion.json`.
- Tiempos objetivo por categoría: `/cursor/stores/self/uploads/tiempos_objetivo.json`.
- Contrato del simulador de camas: `/cursor/stores/self/uploads/sistema_camas_simulado.md`.
