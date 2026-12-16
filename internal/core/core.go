// Package core tem os tipos que os módulos, as distribuições e a interface
// compartilham: o módulo, o contexto de execução e as escolhas do usuário.
// Não sabe em qual distribuição está.
//
// Por enquanto ainda guarda a Variante, que junta as distribuições num
// módulo só; ela sai quando cada distribuição passar a montar a própria
// lista de módulos.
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
	GrupoGNOME           = "GNOME e aparência"
	GrupoFinalizacao     = "Finalização"
)

type Module struct {
	ID    string
	Grupo string
	Title string
	Desc  string
	// Deps são IDs de módulos que precisam rodar antes deste.
	Deps []string
	// Run é o caminho do Ubuntu (nil = indisponível nele, como o módulo
	// camadas, que só existe no Silverblue).
	Run func(c *Ctx) error
	// Camadas são os pacotes RPM que o módulo precisa no host do Silverblue,
	// e PrepararCamadas grava o que eles precisam antes (ex.: o .repo do
	// Tailscale); o módulo camadas junta os de todos os módulos marcados
	// numa transação só do rpm-ostree. Vêm da variante do Silverblue.
	Camadas         []string
	PrepararCamadas func(c *Ctx) error
	// Fedora é a variante do Fedora Workstation (nil = indisponível nele).
	Fedora *Variante
	// Mint é a variante do Linux Mint com Cinnamon, que é da família Ubuntu:
	// nil = igual ao Ubuntu; Indisponivel = some no Mint.
	Mint *Variante
	// Zorin é a variante do Zorin OS (GNOME, família Ubuntu), como a do Mint.
	Zorin *Variante
	// Arch é a variante da família Arch (CachyOS) — nil = indisponível nela,
	// como a do Fedora.
	Arch *Variante
	// KDE é a variante do KDE Plasma (CachyOS e Fedora KDE), por cima da da
	// família (nil = igual à da família; Indisponivel = some no KDE). Ela só
	// usa o que é igual nas duas distribuições (pacotes de mesmo nome).
	KDE *Variante
	// Silverblue é a variante do Fedora Silverblue (nil = indisponível nele),
	// aplicada por cima da do Fedora: o que ela não define vem da variante
	// do Fedora (veja paraSilverblue).
	Silverblue *Variante
}

// Variante é como o módulo trabalha numa distribuição que não o Ubuntu.
// Title e Desc vazios e Deps nil herdam os do módulo (Deps vazio, mas não
// nil, tira as dependências). Run nil reaproveita o do Ubuntu, para módulos
// que já funcionam igual (só usam install, que escolhe o apt ou o dnf, o
// mise, o curl...).
type Variante struct {
	Title string
	Desc  string
	Deps  []string
	Run   func(c *Ctx) error
	// Indisponivel tira o módulo da distribuição (ex.: as extensões do GNOME
	// no Mint, que usa o Cinnamon).
	Indisponivel bool

	// Só no Silverblue:

	// Camadas e PrepararCamadas: veja os campos de mesmo nome em Module. O
	// módulo passa a depender do módulo camadas, e o install no host só
	// confere se os pacotes já estão lá.
	Camadas         []string
	PrepararCamadas func(c *Ctx) error
	// Box roda o módulo dentro da distrobox de desenvolvimento (que é um
	// Fedora: sem Run próprio, vale o da variante do Fedora), e ele passa a
	// depender do módulo box_dev.
	Box bool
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
	// GNOMEDir guarda extensoes.txt, extensoes.dconf e atalhos.dconf.
	GNOMEDir string
	// ForcarExtensoes são as extensões sem versão compatível que o usuário
	// pediu para instalar mesmo assim.
	ForcarExtensoes []string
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
}
