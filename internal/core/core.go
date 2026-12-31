// Package core tem os tipos que os módulos, as distribuições e a interface
// compartilham: o módulo, o contexto de execução e as escolhas do usuário.
// Não sabe em qual distribuição está: cada distribuição monta a própria
// lista de módulos (veja Distro).
package core

import (
	"context"
	"time"

	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Grupos, na ordem em que aparecem na interface e rodam.
const (
	GrupoSistema         = "Sistema"
	GrupoTerminal        = "Terminal"
	GrupoAplicativos     = "Aplicativos"
	GrupoDesenvolvimento = "Desenvolvimento"
	GrupoRede            = "Rede e virtualização"
	GrupoDesktop         = "Desktop e aparência"
	GrupoFinalizacao     = "Finalização"
)

// Module é uma etapa da pós-instalação, já como roda na distribuição e no
// desktop da lista em que está.
type Module struct {
	ID    string
	Grupo string
	Title string
	Desc  string
	// Deps são IDs de módulos que precisam rodar antes deste.
	Deps []string
	Run  func(c *Ctx) error
	// Disponivel, se houver, diz se o módulo funciona no sistema (versão,
	// arquitetura); se não, ele nem aparece (veja Distro.ModulosPara).
	Disponivel func(sys *sysinfo.Info) bool
	// Camadas são os pacotes RPM que o módulo precisa no host do Silverblue,
	// e PrepararCamadas grava o que eles precisam antes (ex.: o .repo do
	// Tailscale); o módulo camadas junta os de todos os módulos marcados
	// numa transação só do rpm-ostree.
	Camadas         []string
	PrepararCamadas func(c *Ctx) error
}

// Ctx é o que cada módulo recebe para trabalhar.
type Ctx struct {
	*runner.Runner
	Sys     *sysinfo.Info
	OVPNDir string
	// ClaudeDir guarda a configuração do Claude Code copiada para ~/.claude.
	ClaudeDir string
	// Wallpaper é o caminho da imagem escolhida (vazio = não alterar).
	Wallpaper string
	// ConfigDir é a pasta dos arquivos de configuração dos desktops (veja
	// config.go); ConfigLegada diz que ela é a GNOME/ das versões até a
	// 4.0.0, com os nomes antigos.
	ConfigDir    string
	ConfigLegada bool
	// ForcarExtensoes são as extensões sem versão compatível que o usuário
	// pediu para instalar mesmo assim.
	ForcarExtensoes []string
	// IdentidadeGit é o nome e o e-mail dos commits do usuário (vazia = não
	// alterar).
	IdentidadeGit IdentidadeGit
	// Selecionados são os módulos desta execução (o camadas junta os pacotes
	// deles).
	Selecionados []Module

	// Pacotes é o gerenciador de pacotes da distribuição (no Silverblue, o
	// do host, que só confere; na box, o dnf dela).
	Pacotes Pacotes

	// PrepararGrupo, se não for nil, roda antes de o usuário entrar num
	// grupo do sistema (no Silverblue, os grupos da imagem ficam em
	// /usr/lib/group, e o usermod só enxerga os de /etc/group).
	PrepararGrupo func(c *Ctx, grupo string) error

	// host é o Ctx do host, num Ctx que trabalha dentro da box (NaBox).
	host *Ctx
}

// Pacotes é o gerenciador de pacotes de uma distribuição. Recebe o Ctx em
// cada chamada porque o mesmo gerenciador serve ao Ctx do host e a cópias
// dele (a da limpeza, a de dentro da box).
type Pacotes interface {
	// Instalar instala os pacotes pelos nomes da distribuição (ou o caminho
	// de um .deb/.rpm baixado), com as variáveis de ambiente extras env.
	Instalar(c *Ctx, env []string, pkgs ...string) error
	// Instalado diz se o pacote está instalado.
	Instalado(c *Ctx, pkg string) bool
}

// prazoLimpeza limita os comandos de c.Limpeza(), que não param com o
// cancelamento.
const prazoLimpeza = time.Minute

// Limpeza devolve uma cópia de c cujos comandos não são interrompidos pelo
// cancelamento da execução (Ctrl+C ou sinal), mas têm prazo de prazoLimpeza.
// É para os passos que desfazem uma alteração deixada pela metade, como
// voltar o plasmashell. Chame cancel ao terminar.
func (c *Ctx) Limpeza() (*Ctx, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Runner.Ctx), prazoLimpeza)
	r := *c.Runner
	r.Ctx = ctx
	cl := *c
	cl.Runner = &r
	return &cl, cancel
}

// NaBox devolve uma cópia de c que trabalha dentro da distrobox nome, vista
// como um sistema da família dada (a da imagem da box), com o gerenciador de
// pacotes dela. Num Ctx que já está na box, devolve o próprio.
func (c *Ctx) NaBox(nome string, familia sysinfo.Familia, pacotes Pacotes) *Ctx {
	if c.host != nil {
		return c
	}
	cc := *c
	cc.Runner = c.Runner.NaBox(nome)
	cc.Pacotes = pacotes
	cc.PrepararGrupo = nil
	if c.Sys != nil {
		sys := *c.Sys
		sys.Familia = familia
		cc.Sys = &sys
	}
	cc.host = c
	return &cc
}

// NoHost devolve o Ctx do host (o próprio, fora da box).
func (c *Ctx) NoHost() *Ctx {
	if c.host != nil {
		return c.host
	}
	return c
}

// Escolhas é o que o usuário decide antes da execução (na TUI ou no modo
// texto).
type Escolhas struct {
	User            string
	Wallpaper       string
	ForcarExtensoes []string
	IdentidadeGit   IdentidadeGit
}

// ExtensaoIncompativel é uma extensão do GNOME sem versão compatível com o
// GNOME Shell da máquina, como a pergunta de extensões a mostra. Fica aqui
// para quem conhece o desktop entregá-la à sessão sem que uma importe a
// outra.
type ExtensaoIncompativel struct {
	// UUID identifica a extensão.
	UUID string
	// MaiorShell é a maior versão do GNOME Shell que ela suporta.
	MaiorShell string
}
