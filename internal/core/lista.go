package core

import "fmt"

// Trocar devolve uma cópia da lista com cada módulo de novos no lugar do de
// mesmo ID, na mesma posição. Serve às distribuições derivadas (o Mint e o
// Zorin sobre o Ubuntu): um ID que não esteja na lista é erro de programação,
// e Trocar entra em pânico em vez de deixar o módulo de fora sem aviso.
func Trocar(lista []Module, novos ...Module) []Module {
	out := append([]Module(nil), lista...)
	for _, n := range novos {
		out[indice(out, n.ID)] = n
	}
	return out
}

// Sem devolve uma cópia da lista sem os módulos dos IDs dados, que precisam
// estar nela (veja Trocar).
func Sem(lista []Module, ids ...string) []Module {
	out := append([]Module(nil), lista...)
	for _, id := range ids {
		i := indice(out, id)
		out = append(out[:i], out[i+1:]...)
	}
	return out
}

// Antes devolve uma cópia da lista com os módulos novos logo antes do módulo
// de ID id, que precisa estar nela (veja Trocar).
func Antes(lista []Module, id string, novos ...Module) []Module {
	i := indice(lista, id)
	out := append([]Module(nil), lista[:i]...)
	out = append(out, novos...)
	return append(out, lista[i:]...)
}

func indice(lista []Module, id string) int {
	for i, m := range lista {
		if m.ID == id {
			return i
		}
	}
	panic(fmt.Sprintf("módulo %q não está na lista", id))
}
