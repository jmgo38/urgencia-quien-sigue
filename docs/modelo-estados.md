# Modelo de estados (paciente y cola)

Base para el README futuro. Describe estados y transiciones plausibles derivados de los eventos del kit. **No** fija stack ni framework.

## Estados del paciente

Derivados de los tipos de evento en `/cursor/stores/self/uploads/eventos.jsonl` (`llegada`, `triage`, `inicio_atencion`, `alta`, `hospitalizacion`) y de la regla de box (R6):

| Estado | Cómo se alcanza | Notas |
| --- | --- | --- |
| `registrado` | Tras `llegada` | Paciente conocido; aún sin categoría. |
| `en_espera` | Tras `triage` (categoría 1–5) | Entra / permanece en la cola de espera. |
| `pendiente_de_box` | Intento de asignación de box sin respuesta útil (R6) | Sigue contando para la cola; no es atención iniciada. |
| `en_atencion` | Tras `inicio_atencion` (con box) | Sale de la cola de espera. |
| `alta` | Tras evento `alta` | Fin del episodio en urgencia. |
| `hospitalizado` | Tras evento `hospitalizacion` | Fin del episodio en urgencia por ingreso. |

Nombres exactos pueden adaptarse en implementación; el significado operativo debe conservar estas etapas.

## Transiciones válidas vs rechazos

### Válidas (ejemplo de flujo feliz)

```
(sin estado) --llegada--> registrado
registrado --triage--> en_espera
en_espera --inicio_atencion (box OK)--> en_atencion
en_espera --fallo/timeout box--> pendiente_de_box
pendiente_de_box --inicio_atencion (box OK)--> en_atencion
en_atencion --alta--> alta
en_atencion --hospitalizacion--> hospitalizado
```

También es coherente que, tras un box exitoso posterior, `pendiente_de_box` vuelva a resolverse hacia `en_atencion`.

### Rechazos (informar; no mutar estado)

Ejemplos de eventos no aplicables al estado actual (R1):

- `alta` u `hospitalizacion` sin haber pasado por triage / atención según corresponda.
- `inicio_atencion` sin triage previo (paciente aún no `en_espera` / sin categoría).
- `triage` repetido o sobre un paciente ya en atención / cerrado, si el motor trata eso como ilegal.
- Cualquier evento **fuera de orden** respecto al historial ya aceptado del mismo `paciente_id`.

Los `event_id` duplicados no son “rechazo de negocio”: se **ignoran** por idempotencia (R1). El kit marca rechazos explícitos en el oráculo (`EV-9001`, `EV-9003`, `EV-9004`, `EV-0111`).

## Qué entra en la cola de espera

Se ordenan (R3) los pacientes que:

- Están en `en_espera` **o** `pendiente_de_box`, y
- Tienen categoría (tras triage), y
- Aún no tienen `inicio_atencion` aceptado.

No entran: solo `registrado` (sin triage), `en_atencion`, `alta`, `hospitalizado`.

Criterio de orden:

1. Menor **categoría vigente**.
2. A igualdad, mayor **espera** (desde el triage).

## Escalamiento: categoría original vs vigente

- **Categoría original**: la del evento `triage`.
- **Categoría vigente (`categoria_efectiva`)**: la que usa la cola y las reglas de saturación; puede ser una categoría más urgente tras R4.
- **Flag / motivo**: si hubo escalada, `escalada: true` y un motivo registrado (una sola vez). Ejemplo de oráculo: PAC-104, C4→C3 por espera > 2 × 120 min.

R4 aplica solo a C3/C4/C5; una sola subida de una categoría.

## Alertas

| Alerta | Condición | Efecto operativo |
| --- | --- | --- |
| Tiempo excedido / escalamiento | Espera > 2 × objetivo (C3–C5) | Sube 1 categoría una vez; motivo en el registro del paciente (R4). |
| Saturación C3 | ≥ 5 personas con categoría vigente C3 en espera | Alerta; máximo 1 por hora (R7). |
| Fallo asignación box | Timeout/reintentos agotados o sin respuesta del conector | Paciente en `pendiente_de_box`; alerta; permanece en cola (R5/R6). |

## Alcance de este documento

Define el modelo de dominio (estados, cola, escalamiento, alertas) como base del README. La elección de lenguaje, framework o estilo de API queda para una conversación posterior; no se decide aquí.
