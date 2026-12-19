// Package sessao reúne o que acontece entre a detecção do sistema e o fim da
// execução: monta o contexto que os módulos recebem, limpa as sobras de uma
// execução interrompida e roda os módulos pelo engine. O main e os testes de
// execução real montam a execução por aqui.
package sessao

import (
	"context"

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
	// Conhecidos são os IDs dos módulos de todas as distribuições: um ID
	// de --modules ou --skip que está aqui, mas não em Modulos, só gera
	// aviso; um que não está em lugar nenhum é erro.
	Conhecidos []string
}

// Sessao é uma execução do post-install.
type Sessao struct {
	cfg Config
	// sel diz, para cada módulo de cfg.Modulos, se ele está marcado.
	sel []bool
}

// Nova devolve a sessão com a configuração dada.
func Nova(cfg Config) *Sessao {
	if cfg.Travas == nil {
		cfg.Travas = pacotes.NovasTravas()
	}
	return &Sessao{cfg: cfg, sel: make([]bool, len(cfg.Modulos))}
}

// Preparar entrega o log e o diretório de trabalho, que o main só cria
// depois da seleção inicial (um --modules inválido não deixa log), no lugar
// dos de Config.
func (s *Sessao) Preparar(log *runlog.Logger, workDir string) {
	s.cfg.Log, s.cfg.WorkDir = log, workDir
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
