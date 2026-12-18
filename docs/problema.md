# Urgencia — quién sigue y a quién se le pasó el tiempo

## Problema / contexto

En un servicio de urgencia ficticio llegan eventos de pacientes (llegada, triage, inicio de atención, alta, hospitalización). El motor debe decidir **quién sigue** en la cola de espera y **a quién se le pasó el tiempo** objetivo según su categoría de triage, tolerando duplicados y eventos fuera de orden.

Los datos del kit son 100 % ficticios (códigos `PAC-###`, `EV-####`); no corresponden a personas ni registros reales. La jornada de referencia del kit es el 2026-12-16, de 06:00 a 18:00.

## Quién lo usa

- **Jefe de turno**: necesita la cola ordenada, alertas de tiempo excedido y de saturación.
- **Triage**: asigna categoría (C1–C5); el motor usa esa categoría (y la vigente tras escalamiento) para ordenar y medir espera.
- **Sistema de camas simulado**: API ficticia de asignación de box; el conector la llama al iniciar atención y debe tolerar latencia y fallos.

## Historias de usuario

1. Como jefe de turno, quiero ver la cola de espera ordenada por urgencia y tiempo de espera, para saber a quién llamar a continuación.
2. Como jefe de turno, quiero que un paciente C3/C4/C5 que lleva más del doble del tiempo objetivo suba una categoría (una sola vez) con el motivo registrado, para no dejarlo atrasado.
3. Como operador del sistema, quiero que eventos duplicados se ignoren y los fuera de orden se rechacen con aviso, para no corromper el estado del paciente.
4. Como sistema, quiero asignar box vía el conector con timeout, reintentos e idempotencia; si no hay respuesta, dejar al paciente pendiente de box, alertar y mantenerlo en cola.
5. Como jefe de turno, quiero una alerta de saturación cuando hay ≥5 personas en C3 esperando, como máximo una por hora.

## Qué entregas

- API, librería o servicio que procese el flujo de eventos y mantenga cola, estados y alertas.
- Simulador del sistema de camas según el contrato del kit.
- Pruebas de aceptación (CA) alineadas a los oráculos del kit.
- README con modelo de estados, decisiones de diseño y uso de IA (si aplica).

## Suma si…

- Registro auditable de cambios de estado del paciente.
- Pruebas con eventos desordenados (además de los del kit).
- Métricas de reintentos del conector y de tiempos excedidos.

## Fuera de alcance

- UI / interfaz gráfica.
- Integración con camas o sistemas clínicos reales.
- Autenticación / autorización.

## Kit de datos (uploads)

Referencia bajo `/cursor/stores/self/uploads/`:

| Archivo | Rol |
| --- | --- |
| `/cursor/stores/self/uploads/eventos.jsonl` | 311 eventos (12 h); tipos: llegada, triage (categoría 1–5), inicio_atencion (box), alta, hospitalizacion; hay `event_id` repetidos y tres fuera de orden a propósito. |
| `/cursor/stores/self/uploads/tiempos_objetivo.json` | Minutos máximos triage → inicio de atención por categoría (C1–C5). |
| `/cursor/stores/self/uploads/sistema_camas_simulado.md` | Contrato de la API ficticia de asignación de box (latencia, fallos, clave de idempotencia). |
| `/cursor/stores/self/uploads/ejemplos_aceptacion.json` | Oráculos: cola CA1/CA2 a las 11:05; al corte 12:00 cola, duplicados, rechazos y alertas de saturación del día. |
| `/cursor/stores/self/uploads/LEEME.txt` | Descripción del kit y notas de uso («esperando en C3» = categoría vigente tras escalamiento). |
