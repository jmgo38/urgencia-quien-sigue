package domain

import (
	"fmt"
	"time"
)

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

// EsperaMinutos minutos enteros desde triage hasta now.
func EsperaMinutos(triageAt, now time.Time) int {
	if triageAt.IsZero() || now.Before(triageAt) {
		return 0
	}
	return int(now.Sub(triageAt) / time.Minute)
}

// EvaluarEscalamiento aplica R4: una subida de categoría si espera > 2×objetivo (C3–C5).
// Retorna (efectiva, escalada, motivo). Si yaEscalada, no vuelve a subir.
func EvaluarEscalamiento(catOriginal int, yaEscalada bool, triageAt, now time.Time) (efectiva int, escalada bool, motivo string) {
	efectiva = catOriginal
	if yaEscalada {
		// Ya subió una vez: efectiva es original-1.
		if catOriginal >= 2 {
			return catOriginal - 1, true, ""
		}
		return catOriginal, true, ""
	}
	umbral := UmbralEscalamientoMinutos(catOriginal)
	if umbral < 0 {
		return catOriginal, false, ""
	}
	espera := EsperaMinutos(triageAt, now)
	if espera > umbral {
		efectiva = catOriginal - 1
		obj := TiemposObjetivo[catOriginal]
		motivo = fmt.Sprintf("escalada de C%d a C%d: espera %d min > 2 x %d min", catOriginal, efectiva, espera, obj)
		return efectiva, true, motivo
	}
	return catOriginal, false, ""
}
