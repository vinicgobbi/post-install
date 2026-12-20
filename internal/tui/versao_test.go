package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// naoTestada é o Ubuntu 26.10, mais novo que as versões testadas.
func naoTestada() *sysinfo.Info {
	return &sysinfo.Info{PrettyName: "Ubuntu 26.10", NaoTestada: true, Testadas: []string{"22.04", "24.04", "26.04"}}
}

// comVersao é a configuração da TUI no sistema sys, numa sessão nova com o
// preparo p (o usuário "ana" e o terminal são preenchidos).
func comVersao(sys *sysinfo.Info, dry bool, p sessao.Preparo) Config {
	p.Usuario, p.Interativo = "ana", true
	s := sessaoCom(sys, dry, []core.Module{{ID: "a", Title: "A"}}, p)
	return Config{Sys: sys, Version: "v3.1.0", DryRun: dry, Sessao: s}
}

func TestTelaVersao(t *testing.T) {
	// O padrão é sair.
	m := New(comVersao(naoTestada(), false, sessao.Preparo{}))
	if m.state != stateVersao {
		t.Fatalf("estado inicial = %v, esperado a tela de versão", m.state)
	}
	if m.viewVersao() == "" {
		t.Error("tela vazia")
	}
	if _, cmd := tecla(m, tea.KeyEnter); cmd == nil {
		t.Error("enter em 'Sair' não saiu")
	}

	// Continuar segue para a tela que viria sem a pergunta.
	m, _ = tecla(m, tea.KeyDown)
	m, _ = tecla(m, tea.KeyEnter)
	if m.state != stateSelect {
		t.Errorf("depois de continuar: estado %v, esperado o checklist", m.state)
	}

	// Sem pergunta: no dry-run, com --allow-untested-version e em versão testada.
	for nome, cfg := range map[string]Config{
		"dry-run": comVersao(naoTestada(), true, sessao.Preparo{}),
		"aceita":  comVersao(naoTestada(), false, sessao.Preparo{VersaoAceita: true}),
		"testada": comVersao(&sysinfo.Info{}, false, sessao.Preparo{}),
	} {
		if m := New(cfg); m.state == stateVersao {
			t.Errorf("%s: não deveria perguntar", nome)
		}
	}

	// Com versão nova do post-install, a oferta de atualização vem antes, e
	// ignorá-la leva à pergunta da versão.
	cfg := comVersao(naoTestada(), false, sessao.Preparo{Versao: "v3.1.0", NovaVersao: "v3.2.0"})
	cfg.UpdateVersion, cfg.ApplyUpdate = "v3.2.0", func() error { return nil }
	m = New(cfg)
	if m.state != stateAtualizacao {
		t.Fatalf("estado inicial = %v, esperado a tela de atualização", m.state)
	}
	m, _ = tecla(m, tea.KeyDown)
	m, _ = tecla(m, tea.KeyEnter)
	if m.state != stateVersao {
		t.Errorf("depois de ignorar a atualização: estado %v, esperado a tela de versão", m.state)
	}
}
