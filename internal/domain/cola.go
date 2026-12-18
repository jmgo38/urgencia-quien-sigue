package domain

import "sort"

// OrdenarCola aplica R3: menor categoría efectiva; a igualdad, mayor espera.
func OrdenarCola(entradas []EntradaCola) {
	sort.SliceStable(entradas, func(i, j int) bool {
		a, b := entradas[i], entradas[j]
		if a.CategoriaEfectiva != b.CategoriaEfectiva {
			return a.CategoriaEfectiva < b.CategoriaEfectiva
		}
		if a.EsperaMinutos != b.EsperaMinutos {
			return a.EsperaMinutos > b.EsperaMinutos
		}
		return a.PacienteID < b.PacienteID
	})
}
