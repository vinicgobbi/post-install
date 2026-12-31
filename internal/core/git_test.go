package core

import "testing"

func TestConferirIdentidadeGit(t *testing.T) {
	casos := map[IdentidadeGit]bool{
		{}: true,
		{Nome: "Ana D'Ávila", Email: "ana@exemplo.test"}: true,
		{Nome: "ana", Email: "ana@localhost"}:            true,
		{Nome: "Ana"}:                                    false,
		{Email: "ana@exemplo.test"}:                      false,
		{Nome: "Ana", Email: "ana"}:                      false,
		{Nome: "Ana", Email: "@exemplo.test"}:            false,
		{Nome: "Ana", Email: "ana@"}:                     false,
		{Nome: "Ana", Email: "a@b@c"}:                    false,
		{Nome: "Ana", Email: "ana maria@exemplo.test"}:   false,
		{Nome: "Ana <x>", Email: "ana@exemplo.test"}:     false,
		{Nome: "Ana\nx", Email: "ana@exemplo.test"}:      false,
	}
	for id, vale := range casos {
		if err := id.Conferir(); (err == nil) != vale {
			t.Errorf("Conferir(%q) = %v, queria válida = %v", id, err, vale)
		}
	}
}
