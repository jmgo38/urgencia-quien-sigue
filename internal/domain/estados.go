package domain

// EstadoPaciente es el ciclo de vida operativo del paciente en urgencia.
// Ver docs/modelo-estados.md.
type EstadoPaciente string

const (
	EstadoRegistrado     EstadoPaciente = "registrado"
	EstadoEnEspera       EstadoPaciente = "en_espera"
	EstadoPendienteBox   EstadoPaciente = "pendiente_de_box"
	EstadoEnAtencion     EstadoPaciente = "en_atencion"
	EstadoAlta           EstadoPaciente = "alta"
	EstadoHospitalizado  EstadoPaciente = "hospitalizado"
)

// EnCola indica si el paciente forma parte de la cola de espera (R3).
func (e EstadoPaciente) EnCola() bool {
	return e == EstadoEnEspera || e == EstadoPendienteBox
}
