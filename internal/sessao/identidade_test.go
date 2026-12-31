package sessao_test

import (
	"slices"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sessao"
)

var (
	modGit = []core.Module{{ID: core.IDGit, Title: "Git"}}
	idAna  = core.IdentidadeGit{Nome: "Ana", Email: "ana@exemplo.test"}
)

// comGit é a máquina falsa da ana com as respostas extras do git config, por
// arquivo (relativo à home) e chave.
func comGit(respostas map[string]string) maquina {
	m := maquina{comandos: map[string]string{"getent passwd ana": "ana:x:1000:1000:Ana:/home/ana:/bin/bash\n"}}
	for k, v := range respostas {
		m.comandos["git config --file /home/ana/"+k] = v + "\n"
	}
	return m
}

// A pergunta sugere a identidade do usuário: a do ~/.gitconfig, completada
// pela do XDG; sem o Git ou sem configuração, vem vazia.
func TestIdentidadeGitSugereAAtual(t *testing.T) {
	casos := map[string]struct {
		maquina maquina
		want    core.IdentidadeGit
	}{
		"nenhuma": {maquina{}, core.IdentidadeGit{}},
		"gitconfig": {comGit(map[string]string{
			".gitconfig --get user.name": "Ana", ".gitconfig --get user.email": "ana@exemplo.test",
			".config/git/config --get user.name": "Outra",
		}), idAna},
		"dividida": {comGit(map[string]string{
			".gitconfig --get user.name": "Ana", ".config/git/config --get user.email": "ana@exemplo.test",
		}), idAna},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			s := perguntando(t, cenario{mods: modGit, maquina: c.maquina, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})
			p, ok := s.Proxima()
			if !ok || p.Tipo != sessao.PerguntaIdentidadeGit || p.IdentidadeGit.Atual != c.want {
				t.Errorf("pergunta %v (ok %v) sugerindo %q, queria a da identidade com %q", p.Tipo, ok, p.IdentidadeGit.Atual, c.want)
			}
		})
	}
}

// Uma identidade inválida é recusada e a pergunta continua; a aceita chega às
// escolhas e é a sugestão se o checklist for confirmado de novo.
func TestIdentidadeGitRespondida(t *testing.T) {
	s := perguntando(t, cenario{mods: modGit, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})

	if err := s.Responder(sessao.Resposta{IdentidadeGit: core.IdentidadeGit{Nome: "Ana"}}); err == nil {
		t.Fatal("aceitou o nome sem o e-mail")
	}
	if p, _ := s.Proxima(); p.Tipo != sessao.PerguntaIdentidadeGit {
		t.Fatalf("depois da recusa: pergunta %v, queria a da identidade", p.Tipo)
	}
	if err := s.Responder(sessao.Resposta{IdentidadeGit: idAna}); err != nil {
		t.Fatal(err)
	}
	if got := s.Escolhas().IdentidadeGit; got != idAna {
		t.Errorf("identidade escolhida %q, queria %q", got, idAna)
	}
	if got := s.Contexto(t.Context(), s.Escolhas(), nil).IdentidadeGit; got != idAna {
		t.Errorf("identidade no contexto dos módulos %q, queria %q", got, idAna)
	}

	s.SelecaoConfirmada()
	if p, _ := s.Proxima(); p.IdentidadeGit.Atual != idAna || !s.Escolhas().IdentidadeGit.Vazia() {
		t.Errorf("de novo: sugeriu %q, com a escolha %q; queria só sugerir a resposta", p.IdentidadeGit.Atual, s.Escolhas().IdentidadeGit)
	}
}

// Com o módulo desmarcado, com as flags ou sem terminal, não pergunta.
func TestIdentidadeGitNaoPergunta(t *testing.T) {
	aviso := "Sem terminal interativo e sem --git-name e --git-email: a identidade do Git não será alterada."
	casos := map[string]struct {
		preparo   sessao.Preparo
		desmarcar bool
		want      core.IdentidadeGit
		avisa     bool
	}{
		"desmarcado":   {sessao.Preparo{Usuario: "ana", Interativo: true}, true, core.IdentidadeGit{}, false},
		"flags":        {sessao.Preparo{Usuario: "ana", Interativo: true, IdentidadeGit: idAna}, false, idAna, false},
		"sem terminal": {sessao.Preparo{Usuario: "ana"}, false, core.IdentidadeGit{}, true},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			s := perguntando(t, cenario{mods: modGit, preparo: c.preparo})
			if c.desmarcar {
				s.Desmarcar(core.IDGit)
			}
			var r respondedor
			r.responderTodas(t, s)
			if _, ok := r.pergunta(sessao.PerguntaIdentidadeGit); ok || s.Escolhas().IdentidadeGit != c.want {
				t.Errorf("perguntou %v, identidade %q; queria sem pergunta e %q", ok, s.Escolhas().IdentidadeGit, c.want)
			}
			if got := slices.Contains(textosDe(r.vistos), aviso); got != c.avisa {
				t.Errorf("avisou %v, queria %v: %q", got, c.avisa, textosDe(r.vistos))
			}
		})
	}
}
