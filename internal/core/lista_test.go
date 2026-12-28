package core

import (
	"slices"
	"testing"
)

func ids(lista []Module) []string {
	var out []string
	for _, m := range lista {
		out = append(out, m.ID)
	}
	return out
}

func TestTrocarESem(t *testing.T) {
	base := []Module{{ID: "a"}, {ID: "b", Title: "antigo"}, {ID: "c"}}
	trocada := Trocar(base, Module{ID: "b", Title: "novo"})
	if trocada[1].Title != "novo" || base[1].Title != "antigo" {
		t.Errorf("Trocar = %+v, base = %+v", trocada, base)
	}
	if got := ids(Sem(base, "a", "c")); !slices.Equal(got, []string{"b"}) {
		t.Errorf("Sem = %v", got)
	}
	if got := ids(base); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Sem mexeu na base: %v", got)
	}
}

func TestAntes(t *testing.T) {
	base := []Module{{ID: "a"}, {ID: "b"}}
	if got := ids(Antes(base, "b", Module{ID: "x"}, Module{ID: "y"})); !slices.Equal(got, []string{"a", "x", "y", "b"}) {
		t.Errorf("Antes = %v", got)
	}
	if got := ids(base); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Antes mexeu na base: %v", got)
	}
}

// Um ID que não está na lista (renomeado na base, por exemplo) não pode
// sumir sem aviso.
func TestTrocarIDAusente(t *testing.T) {
	for nome, f := range map[string]func(){
		"Trocar": func() { Trocar([]Module{{ID: "a"}}, Module{ID: "x"}) },
		"Sem":    func() { Sem([]Module{{ID: "a"}}, "x") },
		"Antes":  func() { Antes([]Module{{ID: "a"}}, "x", Module{ID: "y"}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s não acusou o ID ausente", nome)
				}
			}()
			f()
		}()
	}
}
