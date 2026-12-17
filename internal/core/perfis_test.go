package core

import "testing"

func TestNoPerfil(t *testing.T) {
	mods := map[string]Module{
		"atualizacao": {ID: "atualizacao", Grupo: GrupoSistema},
		"papel":       {ID: "papel_parede", Grupo: GrupoDesktop},
		"go":          {ID: "go", Grupo: GrupoDesenvolvimento},
		"tailscale":   {ID: "tailscale", Grupo: GrupoRede},
		"shell":       {ID: "shell", Grupo: GrupoTerminal},
		"deploy":      {ID: "deploy_dev", Grupo: GrupoDesenvolvimento},
	}
	want := map[Perfil][]string{
		PerfilEssencial: {"atualizacao", "papel"},
		PerfilDev:       {"atualizacao", "papel", "go"},
		PerfilCompleto:  {"atualizacao", "papel", "go", "tailscale", "shell", "deploy"},
	}
	for p, ids := range want {
		marcados := map[string]bool{}
		for _, id := range ids {
			marcados[id] = true
		}
		for nome, m := range mods {
			if got := NoPerfil(m, p); got != marcados[nome] {
				t.Errorf("%s no perfil %s = %v", nome, p, got)
			}
		}
	}
}

func TestLerPerfil(t *testing.T) {
	for _, p := range Perfis {
		if got, err := LerPerfil(string(p)); err != nil || got != p {
			t.Errorf("LerPerfil(%q) = %q, %v", p, got, err)
		}
	}
	if _, err := LerPerfil("tudo"); err == nil {
		t.Error("perfil desconhecido aceito")
	}
}
