// Package sessao reúne o que acontece entre a detecção do sistema e o fim da
// execução: monta o contexto que os módulos recebem, limpa as sobras de uma
// execução interrompida e roda os módulos pelo engine. O main e os testes de
// execução real montam a execução por aqui.
package sessao

import (
	"context"
	"os"
	"slices"

	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/sistema"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Config é o que vale para a sessão inteira, já resolvido pelo main.
type Config struct {
	// Sys é o sistema detectado.
	Sys *sysinfo.Info
	// Distro é a distribuição que reconheceu o sistema: dela vêm o
	// gerenciador de pacotes e o PrepararGrupo.
	Distro core.Distro
	// Log recebe as mensagens da execução.
	Log *runlog.Logger
	// DryRun só simula: os comandos que alteram o sistema não rodam.
	DryRun bool
	// WorkDir é o diretório temporário desta execução.
	WorkDir string
	// Pastas que acompanham o pacote (veja core.Ctx).
	OVPNDir      string
	ClaudeDir    string
	ConfigDir    string
	ConfigLegada bool
	// FailFast interrompe a execução no primeiro módulo com erro.
	FailFast bool
	// Host substitui a máquina real nas consultas (nil = máquina real).
	Host runner.Host
	// Travas reconhece o gerenciador de pacotes ocupado (nil = as do
	// sistema).
	Travas runner.Travas
	// Modulos são os módulos disponíveis nesta distribuição e desktop, na
	// ordem de execução: é sobre eles que a seleção é feita.
	Modulos []core.Module
	// Inicial são os módulos que começam marcados (veja
	// SelecionarInicial).
	Inicial Inicial
	// Preparo decide as perguntas: as respostas vindas por flag e o que
	// foi consultado antes da interface.
	Preparo Preparo
	// Getenv lê as variáveis de ambiente, para sugerir o usuário alvo
	// (nil = as do processo).
	Getenv func(string) string
	// VerificarExtensoes consulta, pelo runner dado (que usa o Host), a
	// versão do GNOME Shell da máquina e as extensões sem versão para ela.
	// Vem de quem conhece o desktop; nil = não há o que verificar. A sessão
	// a chama no máximo uma vez, só quando a pergunta de extensões passa a
	// ser necessária.
	VerificarExtensoes func(r *runner.Runner) (shell string, incompativeis []Extensao, err error)
	// Executavel e Argumentos são a linha de comando desta execução (o
	// caminho do binário e os argumentos, sem ele), para montar os
	// comandos que a repetem ("" = não há como repetir).
	Executavel string
	Argumentos []string
}

// Sessao é uma execução do post-install.
type Sessao struct {
	cfg Config
	// sel diz, para cada módulo de cfg.Modulos, se ele está marcado.
	sel []bool
	// esc são as escolhas das flags e das respostas.
	esc core.Escolhas
	// confirmada diz se a seleção já foi confirmada (veja
	// SelecaoConfirmada).
	confirmada bool
	// avisos são os do que foi decidido sem perguntar, ainda não lidos
	// (veja Avisos).
	avisos []runlog.Entry
	// impedida diz que a execução não pode seguir (veja Impedida).
	impedida bool
	// feitas são as perguntas já respondidas (ou decididas sem perguntar).
	feitas map[TipoPergunta]bool
	// pendente é a pergunta devolvida por Proxima e ainda não respondida.
	pendente *Pergunta
	// extensoes é o resultado da verificação das extensões (nil = ainda
	// não verificadas).
	extensoes *verificacao
	// identidade é a que a pergunta da identidade do Git sugere: a atual do
	// usuário ou, depois de respondida, a resposta (nil = ainda não lida).
	identidade *core.IdentidadeGit
}

// Nova devolve a sessão com a configuração dada, com os módulos de
// cfg.Inicial marcados.
func Nova(cfg Config) *Sessao {
	if cfg.Travas == nil {
		cfg.Travas = pacotes.NovasTravas()
	}
	if cfg.Getenv == nil {
		cfg.Getenv = os.Getenv
	}
	s := &Sessao{cfg: cfg, sel: make([]bool, len(cfg.Modulos)), feitas: map[TipoPergunta]bool{}}
	for i, m := range cfg.Modulos {
		s.sel[i] = slices.Contains(cfg.Inicial.marcados, m.ID)
	}
	p := cfg.Preparo
	s.esc = core.Escolhas{User: p.Usuario, Wallpaper: p.PapelDeParede, ForcarExtensoes: p.ForcarExtensoes, IdentidadeGit: p.IdentidadeGit}
	return s
}

// Contexto monta o Ctx que os módulos mods recebem, com as escolhas esc e
// cancelado junto com ctx.
func (s *Sessao) Contexto(ctx context.Context, esc core.Escolhas, mods []core.Module) *core.Ctx {
	cfg := s.cfg
	return &core.Ctx{
		Runner: &runner.Runner{
			Ctx:     ctx,
			Log:     cfg.Log,
			User:    esc.User,
			DryRun:  cfg.DryRun,
			WorkDir: cfg.WorkDir,
			Host:    cfg.Host,
			Travas:  cfg.Travas,
		},
		Sys:             cfg.Sys,
		Pacotes:         cfg.Distro.Pacotes,
		PrepararGrupo:   cfg.Distro.PrepararGrupo,
		OVPNDir:         cfg.OVPNDir,
		ClaudeDir:       cfg.ClaudeDir,
		Wallpaper:       esc.Wallpaper,
		ConfigDir:       cfg.ConfigDir,
		ConfigLegada:    cfg.ConfigLegada,
		ForcarExtensoes: esc.ForcarExtensoes,
		IdentidadeGit:   esc.IdentidadeGit,
		Selecionados:    mods,
	}
}

// Executar limpa as sobras de uma execução interrompida e roda os módulos
// mods em ordem, enviando os eventos do engine para emit. Bloqueia até o fim
// e devolve o resultado de cada módulo.
func (s *Sessao) Executar(ctx context.Context, esc core.Escolhas, mods []core.Module, emit func(any)) []engine.Result {
	c := s.Contexto(ctx, esc, mods)
	if err := sistema.LimparSobras(c); err != nil {
		c.Log.Warnf("%v", err)
	}
	return engine.Run(ctx, mods, c, engine.Options{FailFast: s.cfg.FailFast}, emit)
}
