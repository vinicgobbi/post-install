// Package modules contém as etapas da pós-instalação. Cada módulo pertence a
// um grupo e é autocontido (configura o próprio repositório, se precisar);
// a ordem de execução é a ordem da lista em All. O Run de cada módulo é o
// caminho do Ubuntu (e do Zorin OS); a variante do Fedora fica no campo
// Fedora, as do Linux Mint (Cinnamon) e do Zorin OS nos campos Mint e Zorin,
// a do CachyOS no campo Arch, a do Fedora Silverblue no campo Silverblue, a
// do KDE Plasma (CachyOS e Fedora KDE) no campo KDE, e Disponiveis devolve a
// lista já adaptada à distribuição detectada.
package modules

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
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
// que já funcionam igual (só usam c.install, que escolhe o apt ou o dnf, o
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
	// módulo passa a depender do módulo camadas, e o c.install no host só
	// confere se os pacotes já estão lá.
	Camadas         []string
	PrepararCamadas func(c *Ctx) error
	// Box roda o módulo dentro da distrobox de desenvolvimento (que é um
	// Fedora: sem Run próprio, vale o da variante do Fedora), e ele passa a
	// depender do módulo box_dev.
	Box bool
}

// Para devolve o módulo como ele roda na família dada, e se está disponível
// nela.
func (m Module) Para(f sysinfo.Familia) (Module, bool) {
	switch f {
	case sysinfo.Ubuntu, "":
		return m, m.Run != nil
	case sysinfo.Fedora:
		return m.aplicar(m.Fedora)
	case sysinfo.FedoraAtomico:
		return m.paraSilverblue()
	case sysinfo.Arch:
		return m.aplicar(m.Arch)
	}
	return Module{}, false
}

// paraSilverblue aplica a variante do Silverblue por cima da do Fedora (ou
// do módulo, se não houver a do Fedora). Com Camadas, o módulo passa a
// depender do camadas; com Box, do box_dev, e o Run roda dentro da box.
func (m Module) paraSilverblue() (Module, bool) {
	v := m.Silverblue
	if v == nil || v.Indisponivel {
		return Module{}, false
	}
	base := m
	if m.Fedora != nil && !m.Fedora.Indisponivel {
		base, _ = m.aplicar(m.Fedora)
	}
	out, _ := base.aplicar(v)
	if out.Run == nil {
		return Module{}, false
	}
	out.Deps = slices.Clone(out.Deps)
	if len(v.Camadas) > 0 || v.PrepararCamadas != nil {
		out.Deps = append(out.Deps, "camadas")
	}
	if v.Box {
		out.Deps = append(out.Deps, "box_dev")
		run := out.Run
		out.Run = func(c *Ctx) error { return run(c.naBox()) }
	}
	return out, true
}

// ParaSistema é o Para da família do sistema e, no Linux Mint e no Zorin
// OS, com a variante deles por cima (sem ela, vale o módulo do Ubuntu); com o
// KDE Plasma (CachyOS e Fedora KDE), a variante do KDE por cima da da
// família.
func (m Module) ParaSistema(sys *sysinfo.Info) (Module, bool) {
	if sys.Desktop == sysinfo.KDE && m.KDE != nil {
		return m.aplicar(m.KDE)
	}
	if sys.Mint() && m.Mint != nil {
		return m.aplicar(m.Mint)
	}
	if sys.ID == sysinfo.IDZorin && m.Zorin != nil {
		return m.aplicar(m.Zorin)
	}
	return m.Para(sys.Familia)
}

// aplicar devolve o módulo com a variante v (nil = indisponível).
func (m Module) aplicar(v *Variante) (Module, bool) {
	if v == nil || v.Indisponivel {
		return Module{}, false
	}
	out := m
	out.Fedora, out.Mint, out.Zorin, out.Arch, out.KDE, out.Silverblue = nil, nil, nil, nil, nil, nil
	if v.Camadas != nil {
		out.Camadas = v.Camadas
	}
	if v.PrepararCamadas != nil {
		out.PrepararCamadas = v.PrepararCamadas
	}
	if v.Run != nil {
		out.Run = v.Run
	}
	if v.Title != "" {
		out.Title = v.Title
	}
	if v.Desc != "" {
		out.Desc = v.Desc
	}
	if v.Deps != nil {
		out.Deps = v.Deps
	}
	return out, true
}

// Disponiveis devolve os módulos disponíveis na distribuição, já adaptados
// a ela, na ordem de All. No Ubuntu é a própria All.
func Disponiveis(sys *sysinfo.Info) []Module {
	var out []Module
	for _, m := range All() {
		if mm, ok := m.ParaSistema(sys); ok {
			out = append(out, mm)
		}
	}
	return out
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

	// host é o Ctx do host, num Ctx que trabalha dentro da box (naBox).
	host *Ctx
}

// prazoLimpeza limita os comandos de c.limpeza(), que não param com o
// cancelamento.
const prazoLimpeza = time.Minute

// limpeza devolve uma cópia de c cujos comandos não são interrompidos pelo
// cancelamento da execução (Ctrl+C ou sinal), mas têm prazo de prazoLimpeza.
// É para os passos que desfazem uma alteração deixada pela metade, como
// voltar o plasmashell. Chame cancel ao terminar.
func (c *Ctx) limpeza() (*Ctx, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Runner.Ctx), prazoLimpeza)
	r := *c.Runner
	r.Ctx = ctx
	cl := *c
	cl.Runner = &r
	return &cl, cancel
}

// dirBackupUsuario é onde ficam, no home do usuário alvo, as cópias da
// configuração dele que a execução substitui (dumps do dconf, arquivos do
// Plasma). Expandido pelo shell do c.AsUser.
func dirBackupUsuario() string {
	return `"$HOME/.local/share/post-install/backups/` + runner.Marca + `"`
}

// backupDconf devolve o trecho de script (para c.AsUser, com set -e) que
// guarda o dump de um caminho do dconf antes de ele ser alterado. Só a
// primeira cópia da execução fica, que é a do estado original. Para
// restaurar: dconf reset -f <caminho> e dconf load <caminho> < <arquivo>.
func backupDconf(caminho string) string {
	nome := strings.Trim(strings.ReplaceAll(caminho, "/", "_"), "_") + ".dconf"
	d := dirBackupUsuario()
	return "mkdir -p " + d + "\n" +
		"[ -e " + d + "/" + nome + " ] || dconf dump " + shQuote(caminho) + " > " + d + "/" + nome + "\n"
}

// backupArquivoUsuario é backupDconf para um arquivo do usuário (se existir).
func backupArquivoUsuario(arquivo string) string {
	d := dirBackupUsuario()
	destino := d + "/" + filepath.Base(arquivo)
	return "if [ -f " + shQuote(arquivo) + " ] && [ ! -e " + destino + " ]; then mkdir -p " + d + " && cp -p " + shQuote(arquivo) + " " + destino + "; fi\n"
}

// Escolhas é o que o usuário decide antes da execução (na TUI ou no modo
// texto).
type Escolhas struct {
	User            string
	Wallpaper       string
	ForcarExtensoes []string
}

// All devolve todos os módulos, na ordem de execução (agrupados por Grupo).
func All() []Module {
	return []Module{
		// Sistema. No Silverblue, as camadas vêm antes da atualização: o
		// --apply-live não aplica por cima de um deployment com base nova.
		mirrors,
		camadas,
		atualizacao,
		boxDev,
		// Terminal. O shell vem antes dos módulos que escrevem no ~/.zshrc
		// (mise, node, ruby): o instalador do Oh My Zsh troca o arquivo.
		ferramentas,
		shell,
		// Aplicativos
		firefoxThunderbird,
		chrome,
		bitwarden,
		removerLibreoffice,
		flatpaks,
		flatpaksJogos,
		appimages,
		solaar,
		// Desenvolvimento
		gitGCM,
		podman,
		vscode,
		golang,
		mise,
		node,
		phpSQLServer,
		rust,
		ruby,
		claudeCode,
		deployDev,
		// Rede e virtualização
		tailscale,
		firewall,
		ovpn,
		virtManager,
		// GNOME e aparência
		temasYaru,
		papelParede,
		extensoesGnome,
		atalhosGnome,
		nautilus,
		// Depois de tudo instalado: organiza o que existir na máquina.
		appsGnome,
		// Finalização
		limpeza,
	}
}

// ---- Helpers de pacotes ----

// fedora diz se o sistema é da família Fedora, inclusive o Silverblue (sem
// Sys, vale o Ubuntu).
func (c *Ctx) fedora() bool {
	return c.Sys != nil && (c.Sys.Familia == sysinfo.Fedora || c.Sys.Familia == sysinfo.FedoraAtomico)
}

// atomico diz se o Ctx trabalha no host do Silverblue (dentro da box, a
// família é a do Fedora).
func (c *Ctx) atomico() bool { return c.Sys != nil && c.Sys.Familia == sysinfo.FedoraAtomico }

// arch diz se o sistema é da família Arch (CachyOS).
func (c *Ctx) arch() bool { return c.Sys != nil && c.Sys.Familia == sysinfo.Arch }

// kde diz se o desktop é o KDE Plasma (CachyOS ou Fedora KDE).
func (c *Ctx) kde() bool { return c.Sys != nil && c.Sys.Desktop == sysinfo.KDE }

// mint diz se o sistema é o Linux Mint (com Cinnamon).
func (c *Ctx) mint() bool { return c.Sys != nil && c.Sys.Mint() }

// install instala pacotes de forma não interativa, com o apt no Ubuntu, o
// dnf no Fedora e o pacman no Arch (só dos repositórios oficiais; o AUR é
// com instalarAUR). Os nomes são os da distribuição: cada variante passa os
// seus. Também aceita o caminho de um .deb/.rpm baixado.
func (c *Ctx) install(pkgs ...string) error {
	return c.installEnv(nil, pkgs...)
}

func (c *Ctx) installEnv(env []string, pkgs ...string) error {
	if c.atomico() {
		return c.conferirCamadas(pkgs...)
	}
	if c.arch() {
		return c.RunEnv(env, "pacman", append([]string{"-S", "--needed", "--noconfirm"}, pkgs...)...)
	}
	if c.fedora() {
		return c.RunEnv(env, "dnf", append([]string{"install", "-y"}, pkgs...)...)
	}
	return c.RunEnv(env, "apt", append([]string{"install", "-y"}, pkgs...)...)
}

// pacoteInstalado consulta o gerenciador de pacotes (dpkg, rpm ou pacman).
func (c *Ctx) pacoteInstalado(pkg string) bool {
	if c.arch() {
		return c.Probe("pacman", "-Q", pkg)
	}
	if c.fedora() {
		return c.Probe("rpm", "-q", pkg)
	}
	return c.Probe("dpkg", "-s", pkg)
}

// sudoersAUR é o sudoers que as versões anteriores criavam durante a
// instalação do AUR (o pacman sem senha para o usuário, para o paru). Não é
// mais criado, mas pode ter sobrado de uma execução interrompida: veja
// LimparSobras.
const sudoersAUR = "/etc/sudoers.d/90-post-install-aur"

// instalarAUR instala pacotes do AUR, na ordem dada (as dependências do AUR
// antes de quem depende delas), sem dar ao usuário nenhum poder de root:
//
//  1. o PKGBUILD é clonado como o usuário, no commit fixado em pins.go (o PR
//     do pins.yml que atualiza o commit é a revisão do PKGBUILD);
//  2. as dependências de compilação e de execução do .SRCINFO que faltarem
//     são instaladas como root, dos repositórios oficiais;
//  3. o makepkg compila como o usuário (ele não roda como root), sem -s;
//  4. os pacotes gerados são copiados para o diretório de trabalho do root e
//     instalados de lá com o pacman -U.
func (c *Ctx) instalarAUR(pkgs ...string) error {
	if err := c.install("base-devel", "git"); err != nil {
		return err
	}
	for _, p := range pkgs {
		if err := c.instalarPacoteAUR(p); err != nil {
			return errorf("%s (AUR): %w", p, err)
		}
	}
	return nil
}

func (c *Ctx) instalarPacoteAUR(pkg string) error {
	pin, ok := pinsAUR[pkg]
	if !ok {
		return errorf("sem commit fixado em pins.go")
	}
	dir := c.Temp("aur-" + pkg)
	src := dir + "/src"
	c.Log.Infof("Instalando %s do AUR (PKGBUILD no commit %s, compilado como %s)...", pkg, pin.commit[:7], c.User)
	err := step(
		// Só o usuário entra na pasta da compilação.
		func() error { return c.Run("install", "-d", "-m", "0700", "-o", c.User, dir) },
		func() error { return c.AsUser("set -e\n" + clonarFixado(pin.repo, pin.commit, shQuote(src))) },
		func() error {
			if c.versaoAURInstalada(pkg, src+"/.SRCINFO") {
				c.Log.Infof("%s já está instalado na versão do commit fixado.", pkg)
				return errJaInstalado
			}
			return nil
		},
		func() error { return c.dependenciasAUR(pkg, src+"/.SRCINFO") },
		func() error {
			return c.AsUser("set -e\ncd " + shQuote(src) + "\nmakepkg --noconfirm --nocheck\nmakepkg --packagelist > " + shQuote(dir+"/pacotes") + "\n")
		},
		func() error { return c.instalarPacotesAUR(pkg, dir+"/pacotes") },
	)
	if errors.Is(err, errJaInstalado) {
		return nil
	}
	return err
}

// errJaInstalado interrompe os passos do AUR quando não há o que compilar.
var errJaInstalado = errors.New("já instalado")

// versaoAURInstalada diz se o pacote já está instalado exatamente na versão
// do .SRCINFO (epoch:pkgver-pkgrel), para a reexecução não recompilar.
func (c *Ctx) versaoAURInstalada(pkg, srcinfo string) bool {
	if c.DryRun {
		return false
	}
	b, err := c.ReadFile(srcinfo)
	if err != nil {
		return false
	}
	out, err := c.Output("pacman", "-Q", pkg)
	if err != nil {
		return false
	}
	campos := strings.Fields(out)
	return len(campos) == 2 && campos[1] == versaoSRCINFO(string(b))
}

// versaoSRCINFO monta a versão do pacote como o pacman a mostra.
func versaoSRCINFO(conteudo string) string {
	kv := map[string]string{}
	for _, linha := range strings.Split(conteudo, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(linha), " = "); ok {
			if _, visto := kv[k]; !visto {
				kv[k] = v
			}
		}
	}
	v := kv["pkgver"] + "-" + kv["pkgrel"]
	if e := kv["epoch"]; e != "" && e != "0" {
		v = e + ":" + v
	}
	return v
}

// dependenciasAUR instala, dos repositórios oficiais, as dependências do
// .SRCINFO que ainda não estão satisfeitas (pacman -T). As do AUR já devem
// ter sido instaladas antes, pela ordem passada a instalarAUR.
func (c *Ctx) dependenciasAUR(pkg, srcinfo string) error {
	if c.DryRun {
		c.Log.Infof("[dry-run] instalar as dependências de %s que faltarem (pacman -S --needed --asdeps)", srcinfo)
		return nil
	}
	b, err := c.ReadFile(srcinfo)
	if err != nil {
		return err
	}
	deps, err := depsSRCINFO(string(b))
	if err != nil || len(deps) == 0 {
		return err
	}
	// O -T lista as que faltam (e sai com 127 se faltar alguma).
	out, _ := c.Output("pacman", append([]string{"-T"}, deps...)...)
	faltam := strings.Fields(out)
	if len(faltam) == 0 {
		return nil
	}
	c.Log.Infof("Instalando as dependências de %s: %s", pkg, strings.Join(faltam, " "))
	return c.Run("pacman", append([]string{"-S", "--needed", "--noconfirm", "--asdeps"}, faltam...)...)
}

// reNomePacote é o que um nome de dependência pode ter: o .SRCINFO vem de
// uma pasta do usuário, e um nome começando com "-" viraria opção do pacman.
var reNomePacote = regexp.MustCompile(`^[A-Za-z0-9@_+][A-Za-z0-9@._+-]*$`)

// depsSRCINFO devolve as dependências de execução e de compilação (sem as
// de teste: o makepkg roda com --nocheck) do .SRCINFO, para x86_64, sem as
// restrições de versão.
func depsSRCINFO(conteudo string) ([]string, error) {
	var out []string
	for _, linha := range strings.Split(conteudo, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(linha), " = ")
		if !ok {
			continue
		}
		switch k {
		case "depends", "makedepends", "depends_x86_64", "makedepends_x86_64":
		default:
			continue
		}
		nome := v
		if i := strings.IndexAny(v, "<>="); i >= 0 {
			nome = v[:i]
		}
		if !reNomePacote.MatchString(nome) {
			return nil, errorf("dependência inválida no .SRCINFO: %q", v)
		}
		if !slices.Contains(out, nome) {
			out = append(out, nome)
		}
	}
	return out, nil
}

// instalarPacotesAUR instala os pacotes que o makepkg gerou (a lista do
// --packagelist, sem o de símbolos de depuração). Eles estão numa pasta do
// usuário: são copiados antes, sem seguir links, para o diretório de trabalho
// do root, e o pacman instala as cópias.
func (c *Ctx) instalarPacotesAUR(pkg, lista string) error {
	if c.DryRun {
		c.Log.Infof("[dry-run] pacman -U --noconfirm <pacotes de %s, copiados para %s>", lista, c.WorkDir)
		return nil
	}
	b, err := c.ReadFile(lista)
	if err != nil {
		return err
	}
	var copias []string
	for _, p := range strings.Fields(string(b)) {
		base := filepath.Base(p)
		if !strings.HasPrefix(base, pkg+"-") || strings.HasPrefix(base, pkg+"-debug-") {
			continue
		}
		copia := c.Temp("pacote-" + base)
		if err := c.CopiarArquivo(p, copia, 0o644); err != nil {
			return err
		}
		copias = append(copias, copia)
	}
	if len(copias) == 0 {
		return errorf("o makepkg não gerou o pacote %s", pkg)
	}
	return c.Run("pacman", append([]string{"-U", "--noconfirm"}, copias...)...)
}

// sobras são arquivos que o programa cria só durante um passo e remove no
// fim dele, mas que ficam para trás se a execução morrer no meio (terminal
// fechado, SIGKILL, queda de energia): o defer não roda.
var sobras = []struct{ caminho, motivo string }{
	{sudoersAUR, "liberava o pacman sem senha para o usuário durante a instalação do AUR"},
}

// LimparSobras remove, no início de cada execução, o que uma execução
// anterior interrompida pode ter deixado no sistema. Vale em toda
// distribuição: a máquina pode ter rodado uma versão anterior, e o que sobrou
// não depende de qual módulo vai rodar agora.
func LimparSobras(c *Ctx) error {
	for _, s := range sobras {
		if !c.FileExists(s.caminho) {
			continue
		}
		c.Log.Warnf("Removendo %s, que sobrou de uma execução interrompida (%s).", s.caminho, s.motivo)
		if err := c.RemoveAll(s.caminho); err != nil {
			return errorf("não foi possível remover %s: %w", s.caminho, err)
		}
	}
	return nil
}

// garantir instala pkg se o comando bin ainda não existir (ex.: o curl, que
// não vem no Ubuntu Desktop e os instaladores oficiais usam).
func (c *Ctx) garantir(bin, pkg string) error {
	if c.Exists(bin) {
		return nil
	}
	return c.install(pkg)
}

// Fingerprints das chaves primárias que assinam cada repositório. As chaves
// são baixadas dos sites oficiais e conferidas contra estes valores antes de
// serem instaladas, para um download adulterado não virar repositório
// confiável do sistema.
const (
	fprMicrosoft = "BC528686B50D79E339D3721CEB3E94ADBE1229CF"
	// O keyring do GitHub CLI traz a chave atual e a anterior (expirada).
	fprGitHubCLI    = "7F38BBB59D064DBCB3D84D725612B36462313325"
	fprGitHubCLIOld = "2C6106201985B60E6C7AC87323F3D4EA75716059"
	fprTailscale    = "2596A99EAAB33821893C0A79458CA832957F5868"
	// Google Linux Packages Signing Authority (Chrome).
	fprGoogle = "EB4C1BFD4F042F6DDDCCEC917721F63BD38B4796"
	// Chave de 2025 da Microsoft, que assina os repositórios do RHEL 10 e do
	// Ubuntu 26.04 (packages.microsoft.com/keys/microsoft-2025.asc; o
	// fingerprint também está em learn.microsoft.com/linux/packages e é o da
	// chave no packages-microsoft-prod.deb do 26.04).
	fprMicrosoft2025 = "AA86F75E427A19DD33346403EE4D7792F748182B"
	// mise releases <release@mise.jdx.dev> (mise.jdx.dev/gpg-key.pub, o
	// mesmo fingerprint publicado no keys.openpgp.org).
	fprMise = "24853EC9F655CE80B48E6C3A8B81C9D17413A06D"
	// Anthropic Claude Code Release Signing <security@anthropic.com>
	// (downloads.claude.ai/keys/claude-code.asc; o fingerprint está em
	// code.claude.com/docs/en/setup).
	fprClaudeCode = "31DDDE24DDFAB679F42D7BD2BAA929FF1A7ECACE"
)

// instalarChaveAPT baixa uma chave para /etc/apt/keyrings (ou outro destino)
// só depois de conferir o fingerprint.
func instalarChaveAPT(c *Ctx, url, destino string, fprs ...string) error {
	tmp := c.Temp(filepath.Base(destino))
	return step(
		func() error { return c.Download(url, tmp) },
		func() error { return c.VerifyKey(tmp, fprs...) },
		func() error { return c.Run("install", "-D", "-m", "0644", tmp, destino) },
	)
}

// chavesRPM é onde as chaves dos repositórios RPM ficam, como no Fedora.
const chavesRPM = "/etc/pki/rpm-gpg"

// instalarChaveRPM baixa a chave de um repositório RPM para chavesRPM, só
// depois de conferir o fingerprint. O dnf a importa sozinho na primeira
// instalação pelo repositório (gpgkey do .repo, veja repoRPM). Não usa
// "rpm --import": ele pode ler só a primeira chave de um arquivo com várias
// (ex.: o do GitHub CLI, em que a primeira é a antiga, expirada).
func instalarChaveRPM(c *Ctx, url, nome string, fprs ...string) (string, error) {
	destino := filepath.Join(chavesRPM, nome)
	tmp := c.Temp(nome)
	return destino, step(
		func() error { return c.Download(url, tmp) },
		func() error { return c.VerifyKey(tmp, fprs...) },
		func() error { return c.Run("install", "-D", "-m", "0644", tmp, destino) },
	)
}

// repoRPM grava /etc/yum.repos.d/<nome>.repo, com a assinatura dos pacotes
// conferida pela chave local (gpgkey=file://...). O nome é o mesmo arquivo
// das instruções oficiais de cada repositório, para quem já o configurou à
// mão não ficar com o repositório duplicado. extras são linhas a mais (ex.:
// "repo_gpgcheck=1").
func repoRPM(c *Ctx, nome, titulo, baseurl, chave string, extras ...string) error {
	return c.WriteFile("/etc/yum.repos.d/"+nome+".repo", conteudoRepoRPM(nome, titulo, baseurl, chave, extras...), 0o644)
}

func conteudoRepoRPM(nome, titulo, baseurl, chave string, extras ...string) string {
	s := "[" + nome + "]\n" +
		"name=" + titulo + "\n" +
		"baseurl=" + baseurl + "\n" +
		"enabled=1\n" +
		"gpgcheck=1\n" +
		"gpgkey=file://" + chave + "\n"
	for _, e := range extras {
		s += e + "\n"
	}
	return s
}

func (c *Ctx) ensureFlathub() error {
	return c.Run("flatpak", "remote-add", "--if-not-exists", "flathub", "https://flathub.org/repo/flathub.flatpakrepo")
}

// ensureFlathubFedora: o Fedora pode trazer o Flathub já cadastrado, mas
// desativado ou filtrado (só alguns apps); o remote-modify o deixa completo.
func (c *Ctx) ensureFlathubFedora() error {
	return step(c.ensureFlathub, func() error {
		return c.Run("flatpak", "remote-modify", "--enable", "--no-filter", "flathub")
	})
}

// garantirFlathub cadastra o Flathub (no Fedora, também o ativa e tira o
// filtro).
func (c *Ctx) garantirFlathub() error {
	if c.fedora() {
		return c.ensureFlathubFedora()
	}
	return c.ensureFlathub()
}

func (c *Ctx) flatpakInstall(apps ...string) error {
	if len(apps) == 0 {
		return nil
	}
	return c.Run("flatpak", append([]string{"install", "-y", "flathub"}, apps...)...)
}

// addUserToGroup adiciona o usuário alvo a um grupo, se o grupo existir.
func (c *Ctx) addUserToGroup(group string) error {
	if !c.Probe("getent", "group", group) {
		return nil
	}
	if c.atomico() {
		if err := copiarGrupoDoSistema(c, group); err != nil {
			return err
		}
	}
	return c.Run("usermod", "-aG", group, c.User)
}

// step encadeia passos, parando no primeiro erro (como o "set -e" do bash).
func step(fns ...func() error) error {
	for _, fn := range fns {
		if err := fn(); err != nil {
			return err
		}
	}
	return nil
}

func errorf(format string, a ...any) error { return fmt.Errorf(format, a...) }

// arquivos é o acesso de leitura à máquina usado pelos leitores de
// configuração e de .desktop. O *runner.Runner implementa (com Host nil, lê
// a máquina real; nos testes, um Host falso).
type arquivos interface {
	ReadFile(path string) ([]byte, error)
	Stat(path string) (fs.FileInfo, error)
	WalkDir(root string, fn fs.WalkDirFunc) error
	LookPath(name string) (string, error)
}

// maquinaReal lê a máquina real, para quem roda fora de um módulo (ex.: a
// verificação de extensões antes da interface).
var maquinaReal arquivos = &runner.Runner{}
