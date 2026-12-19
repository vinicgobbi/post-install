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

// SelecionarInicial marca os módulos do perfil (ou só os de --modules) e
// desmarca os de --skip. Um ID que existe, mas não nesta distribuição, só
// gera aviso; um que não existe em lugar nenhum é erro. Devolve os avisos
// na ordem em que aparecem; com erro, só o do --perfil ignorado.
func (s *Sessao) SelecionarInicial(p SelecaoInicial) (avisos []string, err error) {
	all := s.cfg.Modulos
	if p.Modulos != "" && p.PerfilDado {
		avisos = append(avisos, "Com --modules, o --perfil é ignorado: só os módulos dados ficam marcados.")
	}
	doPerfil := len(avisos)
	ids := make([]string, len(all))
	for i, m := range all {
		ids[i] = m.ID
	}
	parse := func(lista string) ([]string, error) {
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
			case !slices.Contains(s.cfg.Conhecidos, id):
				return nil, fmt.Errorf("módulo desconhecido: %q (veja --list)", id)
			case !slices.Contains(ids, id):
				avisos = append(avisos, fmt.Sprintf("Módulo %q não está disponível nesta distribuição: ignorado.", id))
				continue
			}
			out = append(out, id)
		}
		return out, nil
	}
	so, err := parse(p.Modulos)
	if err != nil {
		return avisos[:doPerfil], err
	}
	pular, err := parse(p.Pular)
	if err != nil {
		return avisos[:doPerfil], err
	}
	s.modulosDados = p.Modulos != ""
	for i, id := range ids {
		marcado := slices.Contains(so, id)
		if len(so) == 0 {
			marcado = core.NoPerfil(all[i], p.Perfil)
		}
		s.sel[i] = marcado && !slices.Contains(pular, id)
	}
	return avisos, nil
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
