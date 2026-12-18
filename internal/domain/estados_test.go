package domain

import "testing"

func TestEstadoEnCola(t *testing.T) {
	tests := []struct {
		nombre string
		estado EstadoPaciente
		want   bool
	}{
		{"registrado", EstadoRegistrado, false},
		{"en_espera", EstadoEnEspera, true},
		{"pendiente_de_box", EstadoPendienteBox, true},
		{"en_atencion", EstadoEnAtencion, false},
		{"alta", EstadoAlta, false},
		{"hospitalizado", EstadoHospitalizado, false},
	}
	for _, tt := range tests {
		t.Run(tt.nombre, func(t *testing.T) {
			if got := tt.estado.EnCola(); got != tt.want {
				t.Fatalf("EnCola()=%v want %v", got, tt.want)
			}
		})
	}
}

func TestCategoriaValida(t *testing.T) {
	tests := []struct {
		c    int
		want bool
	}{
		{0, false},
		{1, true},
		{5, true},
		{6, false},
	}
	for _, tt := range tests {
		if got := CategoriaValida(tt.c); got != tt.want {
			t.Fatalf("CategoriaValida(%d)=%v want %v", tt.c, got, tt.want)
		}
	}
}
