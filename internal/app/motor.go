package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
	"github.com/jmgo38/urgencia-quien-sigue/internal/observabilidad"
	"github.com/jmgo38/urgencia-quien-sigue/internal/ports"
)

// Motor casos de uso: procesar eventos, cola, alertas, asignación de box (R1–R7).
type Motor struct {
	Store   ports.EventStore
	Beds    ports.BedsClient
	Clock   ports.Clock
	Alerts  ports.Alerts
	Audit   ports.AuditLog
	Metrics ports.Metrics
	Log     *observabilidad.Logger

	satMu sync.Mutex
	// lastSaturacion para R7: máx. 1 alerta por hora.
	lastSaturacion time.Time
}

// ProcesarEvento aplica un evento con idempotencia y rechazo fuera de orden (R1).
func (m *Motor) ProcesarEvento(ctx context.Context, ev domain.Evento) (domain.ResultadoEvento, error) {
	if ev.EventID == "" {
		res := domain.ResultadoEvento{Resultado: domain.ResultadoRechazado, Motivo: "event_id vacío"}
		m.logEvento(ev, res)
		return res, nil
	}
	if _, ok := domain.TiposValidos()[ev.Tipo]; !ok {
		res := domain.ResultadoEvento{
			EventID:   ev.EventID,
			Resultado: domain.ResultadoRechazado,
			Motivo:    fmt.Sprintf("tipo inválido: %s", ev.Tipo),
		}
		m.logEvento(ev, res)
		return res, nil
	}

	// Claim atómico evita doble procesamiento concurrente del mismo event_id.
	claimed, err := m.Store.ClaimEvent(ctx, ev.EventID)
	if err != nil {
		return domain.ResultadoEvento{}, err
	}
	if !claimed {
		res := domain.ResultadoEvento{
			EventID:   ev.EventID,
			Resultado: domain.ResultadoDuplicado,
			Motivo:    "event_id ya procesado",
		}
		m.logEvento(ev, res)
		return res, nil
	}

	res, err := m.aplicar(ctx, ev)
	if err != nil {
		_ = m.Store.UnclaimEvent(ctx, ev.EventID)
		return domain.ResultadoEvento{}, err
	}

	// Escalamiento + saturación tras cada evento no-duplicado (R4/R7).
	at := ev.Timestamp
	if at.IsZero() {
		at = m.now()
	}
	if err := m.aplicarEscalamientos(ctx, at); err != nil {
		return domain.ResultadoEvento{}, err
	}
	if err := m.chequearSaturacion(ctx, at); err != nil {
		return domain.ResultadoEvento{}, err
	}

	m.logEvento(ev, res)

	return res, nil
}

func (m *Motor) aplicar(ctx context.Context, ev domain.Evento) (domain.ResultadoEvento, error) {
	rechazo := func(motivo string) domain.ResultadoEvento {
		return domain.ResultadoEvento{EventID: ev.EventID, Resultado: domain.ResultadoRechazado, Motivo: motivo}
	}
	ok := domain.ResultadoEvento{EventID: ev.EventID, Resultado: domain.ResultadoAceptado}

	switch ev.Tipo {
	case domain.TipoLlegada:
		p, err := m.Store.GetPaciente(ctx, ev.PacienteID)
		if err != nil {
			return domain.ResultadoEvento{}, err
		}
		if p != nil {
			return rechazo("llegada no aplicable: paciente ya registrado"), nil
		}
		p = &domain.Paciente{
			ID:             ev.PacienteID,
			Estado:         domain.EstadoRegistrado,
			UltimoEventoID: ev.EventID,
		}
		if err := m.guardarConAudit(ctx, nil, p, ev.EventID, ev.Timestamp, "llegada"); err != nil {
			return domain.ResultadoEvento{}, err
		}
		return ok, nil

	case domain.TipoTriage:
		if !domain.CategoriaValida(ev.Categoria) {
			return rechazo("categoría inválida"), nil
		}
		p, err := m.Store.GetPaciente(ctx, ev.PacienteID)
		if err != nil {
			return domain.ResultadoEvento{}, err
		}
		if p == nil || p.Estado != domain.EstadoRegistrado {
			return rechazo("triage no aplicable al estado actual"), nil
		}
		prev := *p
		p.Estado = domain.EstadoEnEspera
		p.CategoriaOriginal = ev.Categoria
		p.CategoriaEfectiva = ev.Categoria
		p.TriageAt = ev.Timestamp
		p.UltimoEventoID = ev.EventID
		if err := m.guardarConAudit(ctx, &prev, p, ev.EventID, ev.Timestamp, "triage"); err != nil {
			return domain.ResultadoEvento{}, err
		}
		return ok, nil

	case domain.TipoInicioAtencion:
		p, err := m.Store.GetPaciente(ctx, ev.PacienteID)
		if err != nil {
			return domain.ResultadoEvento{}, err
		}
		if p == nil || !p.Estado.EnCola() {
			return rechazo("inicio_atencion no aplicable al estado actual"), nil
		}
		box := ev.Box
		if box == "" && m.Beds != nil {
			asig, aerr := m.Beds.Asignar(ctx, ev.PacienteID, claveIdem(ev.PacienteID))
			if aerr != nil {
				if err := m.marcarPendienteBox(ctx, p, ev.EventID, ev.Timestamp, aerr); err != nil {
					return domain.ResultadoEvento{}, err
				}
				return rechazo("sin respuesta útil del conector de camas"), nil
			}
			box = asig.Box
		}
		if box == "" {
			return rechazo("inicio_atencion sin box"), nil
		}
		prev := *p
		p.Estado = domain.EstadoEnAtencion
		p.Box = box
		p.UltimoEventoID = ev.EventID
		if err := m.guardarConAudit(ctx, &prev, p, ev.EventID, ev.Timestamp, "inicio_atencion"); err != nil {
			return domain.ResultadoEvento{}, err
		}
		return ok, nil

	case domain.TipoAlta:
		p, err := m.Store.GetPaciente(ctx, ev.PacienteID)
		if err != nil {
			return domain.ResultadoEvento{}, err
		}
		if p == nil || p.Estado != domain.EstadoEnAtencion {
			return rechazo("alta no aplicable al estado actual"), nil
		}
		prev := *p
		p.Estado = domain.EstadoAlta
		p.UltimoEventoID = ev.EventID
		if err := m.guardarConAudit(ctx, &prev, p, ev.EventID, ev.Timestamp, "alta"); err != nil {
			return domain.ResultadoEvento{}, err
		}
		return ok, nil

	case domain.TipoHospitalizacion:
		p, err := m.Store.GetPaciente(ctx, ev.PacienteID)
		if err != nil {
			return domain.ResultadoEvento{}, err
		}
		if p == nil || p.Estado != domain.EstadoEnAtencion {
			return rechazo("hospitalizacion no aplicable al estado actual"), nil
		}
		prev := *p
		p.Estado = domain.EstadoHospitalizado
		p.UltimoEventoID = ev.EventID
		if err := m.guardarConAudit(ctx, &prev, p, ev.EventID, ev.Timestamp, "hospitalizacion"); err != nil {
			return domain.ResultadoEvento{}, err
		}
		return ok, nil
	}

	return rechazo("tipo no manejado"), nil
}

// IntentarAsignarBox llama al conector; si falla → pendiente_de_box + alerta (R5/R6).
func (m *Motor) IntentarAsignarBox(ctx context.Context, pacienteID string) (ports.AsignacionBox, error) {
	if m.Beds == nil {
		return ports.AsignacionBox{}, fmt.Errorf("beds client no configurado")
	}
	p, err := m.Store.GetPaciente(ctx, pacienteID)
	if err != nil {
		return ports.AsignacionBox{}, err
	}
	if p == nil || !p.Estado.EnCola() {
		return ports.AsignacionBox{}, fmt.Errorf("paciente no está en cola")
	}

	asig, err := m.Beds.Asignar(ctx, pacienteID, claveIdem(pacienteID))
	if err != nil {
		_ = m.marcarPendienteBox(ctx, p, "", m.now(), err)
		return ports.AsignacionBox{}, err
	}

	prev := *p
	p.Estado = domain.EstadoEnAtencion
	p.Box = asig.Box
	if err := m.guardarConAudit(ctx, &prev, p, "", m.now(), "asignacion_box"); err != nil {
		return ports.AsignacionBox{}, err
	}
	return asig, nil
}

func (m *Motor) marcarPendienteBox(ctx context.Context, p *domain.Paciente, eventID string, at time.Time, cause error) error {
	if p == nil || !p.Estado.EnCola() {
		return nil
	}
	if p.Estado == domain.EstadoPendienteBox {
		// Ya pendiente: solo alerta.
	} else {
		prev := *p
		p.Estado = domain.EstadoPendienteBox
		if err := m.guardarConAudit(ctx, &prev, p, eventID, at, "fallo_asignacion_box"); err != nil {
			return err
		}
	}
	if m.Alerts != nil {
		_ = m.Alerts.Emit(ctx, domain.Alerta{
			Tipo:       domain.AlertaFalloAsignacion,
			PacienteID: p.ID,
			Mensaje:    "sin respuesta útil del conector de camas tras timeout/reintentos",
			Timestamp:  at,
		})
	}
	_ = cause
	return nil
}

// ColaAlCorte materializa cola ordenada (R3) con escalamiento proyectado al corte (R4).
// No muta el store: la categoría efectiva y el flag escalada se recalculan respecto a `corte`
// desde la categoría original + triage, para que un listado con wall-clock no envenene
// consultas posteriores con otro corte (p. ej. CA1 a las 11:05).
func (m *Motor) ColaAlCorte(ctx context.Context, corte time.Time) ([]domain.EntradaCola, error) {
	ps, err := m.Store.ListEnCola(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.EntradaCola, 0, len(ps))
	for _, p := range ps {
		if p.CategoriaOriginal == 0 && p.CategoriaEfectiva == 0 {
			continue
		}
		cat := p.CategoriaOriginal
		if cat == 0 {
			cat = p.CategoriaEfectiva
		}
		eff, esc, motivo := domain.EvaluarEscalamiento(cat, false, p.TriageAt, corte)
		espera := domain.EsperaMinutos(p.TriageAt, corte)
		out = append(out, domain.EntradaCola{
			PacienteID:        p.ID,
			CategoriaEfectiva: eff,
			Escalada:          esc,
			Motivo:            motivo,
			EsperaMinutos:     espera,
			Estado:            p.Estado,
		})
	}
	domain.OrdenarCola(out)
	return out, nil
}

// ProcesarHastaCorte procesa eventos con timestamp <= corte (orden de llegada del feed).
func (m *Motor) ProcesarHastaCorte(ctx context.Context, eventos []domain.Evento, corte time.Time) (domain.ResumenProceso, error) {
	resumen := domain.ResumenProceso{Rechazados: make([]string, 0)}
	for _, ev := range eventos {
		if ev.Timestamp.After(corte) {
			continue
		}
		resumen.EventosHastaElCorte++
		r, err := m.ProcesarEvento(ctx, ev)
		if err != nil {
			return resumen, err
		}
		switch r.Resultado {
		case domain.ResultadoAceptado:
			resumen.Aceptados++
		case domain.ResultadoDuplicado:
			resumen.DuplicadosIgnorados++
		case domain.ResultadoRechazado:
			resumen.Rechazados = append(resumen.Rechazados, r.EventID)
		}
	}
	// Asegura escalamientos al instante del corte (sin evento exacto).
	if err := m.aplicarEscalamientos(ctx, corte); err != nil {
		return resumen, err
	}
	return resumen, nil
}

func (m *Motor) aplicarEscalamientos(ctx context.Context, now time.Time) error {
	ps, err := m.Store.ListEnCola(ctx)
	if err != nil {
		return err
	}
	for i := range ps {
		p := ps[i]
		if p.TriageAt.IsZero() || p.CategoriaOriginal == 0 {
			continue
		}
		if p.Escalada {
			// Mantener efectiva ya persistida.
			continue
		}
		eff, esc, motivo := domain.EvaluarEscalamiento(p.CategoriaOriginal, false, p.TriageAt, now)
		if !esc {
			continue
		}
		prev := p
		p.CategoriaEfectiva = eff
		p.Escalada = true
		p.MotivoEscalada = motivo
		if err := m.guardarConAudit(ctx, &prev, &p, "", now, motivo); err != nil {
			return err
		}
		if m.Metrics != nil {
			m.Metrics.IncTiempoExcedido()
		}
		if m.Alerts != nil {
			_ = m.Alerts.Emit(ctx, domain.Alerta{
				Tipo:       domain.AlertaTiempoExcedido,
				PacienteID: p.ID,
				Mensaje:    motivo,
				Timestamp:  now,
			})
		}
	}
	return nil
}

func (m *Motor) chequearSaturacion(ctx context.Context, now time.Time) error {
	ps, err := m.Store.ListEnCola(ctx)
	if err != nil {
		return err
	}
	n := 0
	for _, p := range ps {
		eff := p.CategoriaEfectiva
		if !p.Escalada {
			eff, _, _ = domain.EvaluarEscalamiento(p.CategoriaOriginal, false, p.TriageAt, now)
		}
		if eff == 3 {
			n++
		}
	}
	if n < 5 {
		return nil
	}
	m.satMu.Lock()
	defer m.satMu.Unlock()
	if !m.lastSaturacion.IsZero() && now.Sub(m.lastSaturacion) < time.Hour {
		return nil
	}
	m.lastSaturacion = now
	if m.Alerts != nil {
		_ = m.Alerts.Emit(ctx, domain.Alerta{
			Tipo:      domain.AlertaSaturacionC3,
			Mensaje:   fmt.Sprintf("saturación C3: %d pacientes en espera con categoría vigente C3", n),
			Timestamp: now,
		})
	}
	return nil
}

func (m *Motor) logEvento(ev domain.Evento, res domain.ResultadoEvento) {
	if m.Log == nil {
		return
	}
	m.Log.Event(observabilidad.EventLog{
		EventID:    res.EventID,
		PacienteID: ev.PacienteID,
		Resultado:  string(res.Resultado),
		Motivo:     res.Motivo,
		Msg:        "procesar_evento",
	})
}

func (m *Motor) now() time.Time {
	if m.Clock != nil {
		return m.Clock.Now()
	}
	return time.Now().UTC()
}

// ProcesarVacio camino feliz mínimo (health).
func (m *Motor) ProcesarVacio(ctx context.Context) error {
	_, err := m.Store.ListEnCola(ctx)
	return err
}

func claveIdem(pacienteID string) string {
	return "idem-" + pacienteID
}

// EstadoSnapshot resumen para GET /estado.
type EstadoSnapshot struct {
	Cola     []domain.EntradaCola      `json:"cola"`
	Alertas  []domain.Alerta           `json:"alertas"`
	Cambios  []domain.CambioEstado     `json:"cambios"`
	Metricas ports.MetricsSnapshot     `json:"metricas"`
}

func (m *Motor) Estado(ctx context.Context, corte time.Time) (EstadoSnapshot, error) {
	cola, err := m.ColaAlCorte(ctx, corte)
	if err != nil {
		return EstadoSnapshot{}, err
	}
	var alertas []domain.Alerta
	if m.Alerts != nil {
		alertas, err = m.Alerts.List(ctx)
		if err != nil {
			return EstadoSnapshot{}, err
		}
	}
	var cambios []domain.CambioEstado
	if m.Audit != nil {
		cambios, err = m.Audit.ListCambios(ctx, "")
		if err != nil {
			return EstadoSnapshot{}, err
		}
	}
	var met ports.MetricsSnapshot
	if m.Metrics != nil {
		met = m.Metrics.Snapshot()
	}
	return EstadoSnapshot{Cola: cola, Alertas: alertas, Cambios: cambios, Metricas: met}, nil
}

// ListCambios expone el audit log (filtro opcional por paciente).
func (m *Motor) ListCambios(ctx context.Context, pacienteID string) ([]domain.CambioEstado, error) {
	if m.Audit == nil {
		return nil, nil
	}
	return m.Audit.ListCambios(ctx, pacienteID)
}
