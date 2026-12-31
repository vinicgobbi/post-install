package sessao

import (
	"fmt"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
)

// SelecaoInicial é o que decide os módulos que começam marcados.
type SelecaoInicial struct {
	// Perfil marca os módulos quando não há Modulos.
	Perfil core.Perfil
	// PerfilDado diz se o perfil veio de --perfil (e não é o padrão): com
	// Modulos, ele é ignorado com um aviso.
	PerfilDado bool
	// Modulos são os IDs de --modules, separados por vírgula: só eles
	// ficam marcados.
	Modulos string
	// Pular são os IDs de --skip, separados por vírgula: ficam desmarcados.
	Pular string
}

// Inicial é a seleção inicial já resolvida por SelecionarInicial, que a
// sessão recebe em Config (a zero não marca nada).
type Inicial struct {
	// marcados são os IDs dos módulos que começam marcados.
	marcados []string
	// modulosDados diz se a seleção veio de --modules.
	modulosDados bool
}

// SelecionarInicial resolve, sobre os módulos disponíveis mods, os que
// começam marcados: os do perfil (ou só os de --modules), sem os de --skip.
// É uma função à parte, e não da sessão, para um --modules inválido falhar
// antes de o main criar o log. Um ID que está em conhecidos, mas não em
// mods, só gera aviso; um que não está em lugar nenhum é erro. Devolve os
// avisos na ordem em que aparecem; com erro, só o do --perfil ignorado.
func SelecionarInicial(mods []core.Module, conhecidos []string, p SelecaoInicial) (ini Inicial, avisos []string, err error) {
	if p.Modulos != "" && p.PerfilDado {
		avisos = append(avisos, "Com --modules, o --perfil é ignorado: só os módulos dados ficam marcados.")
	}
	doPerfil := len(avisos)
	ids := make([]string, len(mods))
	for i, m := range mods {
		ids[i] = m.ID
	}
	parse := func(lista string, pular bool) ([]string, error) {
		var out []string
		for _, id := range strings.Split(lista, ",") {
			id = strings.TrimSpace(id)
			if novo := core.IDAtual(id); novo != id {
				avisos = append(avisos, fmt.Sprintf("O módulo %q agora se chama %q; o nome antigo continua valendo.", id, novo))
				id = novo
			}
			switch {
			case id == "":
				continue
			case !slices.Contains(conhecidos, id):
				return nil, fmt.Errorf("módulo desconhecido: %q (veja --list)", id)
			case !slices.Contains(ids, id):
				if novo, ok := core.Substitutos[id]; ok && slices.Contains(ids, novo) {
					if pular {
						avisos = append(avisos, fmt.Sprintf("O módulo %q deu lugar ao %q neste sistema: pulando o %q.", id, novo, novo))
						out = append(out, novo)
					} else {
						avisos = append(avisos, fmt.Sprintf("O módulo %q deu lugar ao %q neste sistema e foi ignorado; para instalar o %q, use --modules %s.", id, novo, novo, novo))
					}
					continue
				}
				avisos = append(avisos, fmt.Sprintf("Módulo %q não está disponível neste sistema: ignorado.", id))
				continue
			}
			out = append(out, id)
		}
		return out, nil
	}
	so, err := parse(p.Modulos, false)
	if err != nil {
		return Inicial{}, avisos[:doPerfil], err
	}
	pular, err := parse(p.Pular, true)
	if err != nil {
		return Inicial{}, avisos[:doPerfil], err
	}
	ini.modulosDados = p.Modulos != ""
	for i, id := range ids {
		marcado := slices.Contains(so, id)
		// Pela flag, e não por len(so): se nenhum ID dado existe neste
		// sistema, nada fica marcado, em vez de o perfil inteiro rodar.
		if !ini.modulosDados {
			marcado = core.NoPerfil(mods[i], p.Perfil)
		}
		if marcado && !slices.Contains(pular, id) {
			ini.marcados = append(ini.marcados, id)
		}
	}
	return ini, avisos, nil
}

// Selecionados são os módulos marcados, na ordem de execução.
func (s *Sessao) Selecionados() []core.Module {
	var out []core.Module
	for i, m := range s.cfg.Modulos {
		if s.sel[i] {
			out = append(out, m)
		}
	}
	return out
}

// Modulos são os módulos disponíveis, marcados ou não, na ordem de execução.
func (s *Sessao) Modulos() []core.Module { return s.cfg.Modulos }

// indice é a posição do módulo id em cfg.Modulos (-1 = não disponível).
func (s *Sessao) indice(id string) int {
	return slices.IndexFunc(s.cfg.Modulos, func(m core.Module) bool { return m.ID == id })
}

// Marcado diz se o módulo id está marcado (falso se não está disponível).
func (s *Sessao) Marcado(id string) bool {
	i := s.indice(id)
	return i >= 0 && s.sel[i]
}

// Marcar marca o módulo id e, recursivamente, as dependências dele.
// Devolve os títulos dos módulos marcados junto.
func (s *Sessao) Marcar(id string) []string {
	i := s.indice(id)
	if i < 0 {
		return nil
	}
	return engine.SelectWithDeps(s.cfg.Modulos, s.sel, i)
}

// Desmarcar desmarca o módulo id e, recursivamente, os marcados que
// dependem dele. Devolve os títulos dos módulos desmarcados junto.
func (s *Sessao) Desmarcar(id string) []string {
	i := s.indice(id)
	if i < 0 {
		return nil
	}
	return engine.DeselectWithDependents(s.cfg.Modulos, s.sel, i)
}

// MarcarTodos marca todos os módulos disponíveis.
func (s *Sessao) MarcarTodos() {
	for i := range s.sel {
		s.sel[i] = true
	}
}

// DesmarcarTodos desmarca todos os módulos.
func (s *Sessao) DesmarcarTodos() { clear(s.sel) }

// completarDependencias marca as dependências que faltam aos módulos
// marcados (a seleção de --modules pode deixá-las de fora) e devolve um
// aviso para cada uma.
func (s *Sessao) completarDependencias() []string {
	return engine.ResolveDeps(s.cfg.Modulos, s.sel)
}
