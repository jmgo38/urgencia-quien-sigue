package domain

// TiemposObjetivo minutos triage → inicio de atención por categoría (R2).
// Fuente: data/tiempos_objetivo.json.
var TiemposObjetivo = map[int]int{
	1: 0,
	2: 10,
	3: 60,
	4: 120,
	5: 240,
}

// UmbralEscalamientoMinutos retorna 2 × objetivo para C3–C5 (R4).
// Para C1/C2 retorna -1 (no aplica escalamiento).
func UmbralEscalamientoMinutos(categoria int) int {
	obj, ok := TiemposObjetivo[categoria]
	if !ok || categoria < 3 || categoria > 5 {
		return -1
	}
	return 2 * obj
}
