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
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Para devolve o módulo como ele roda na família dada, e se está disponível
// nela.
func para(m Module, f sysinfo.Familia) (Module, bool) {
	switch f {
	case sysinfo.Ubuntu, "":
		return m, m.Run != nil
	case sysinfo.Fedora:
		return aplicar(m, m.Fedora)
	case sysinfo.FedoraAtomico:
		return paraSilverblue(m)
	case sysinfo.Arch:
		return aplicar(m, m.Arch)
	}
	return Module{}, false
}

// paraSilverblue aplica a variante do Silverblue por cima da do Fedora (ou
// do módulo, se não houver a do Fedora). Com Camadas, o módulo passa a
// depender do camadas; com Box, do box_dev, e o Run roda dentro da box.
func paraSilverblue(m Module) (Module, bool) {
	v := m.Silverblue
	if v == nil || v.Indisponivel {
		return Module{}, false
	}
	base := m
	if m.Fedora != nil && !m.Fedora.Indisponivel {
		base, _ = aplicar(m, m.Fedora)
	}
	out, _ := aplicar(base, v)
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
		out.Run = func(c *Ctx) error { return run(naBox(c)) }
	}
	return out, true
}

// ParaSistema é o Para da família do sistema e, no Linux Mint e no Zorin
// OS, com a variante deles por cima (sem ela, vale o módulo do Ubuntu); com o
// KDE Plasma (CachyOS e Fedora KDE), a variante do KDE por cima da da
// família.
func paraSistema(m Module, sys *sysinfo.Info) (Module, bool) {
	if sys.Desktop == sysinfo.KDE && m.KDE != nil {
		return aplicar(m, m.KDE)
	}
	if sys.Mint() && m.Mint != nil {
		return aplicar(m, m.Mint)
	}
	if sys.ID == sysinfo.IDZorin && m.Zorin != nil {
		return aplicar(m, m.Zorin)
	}
	return para(m, sys.Familia)
}

// aplicar devolve o módulo com a variante v (nil = indisponível).
func aplicar(m Module, v *Variante) (Module, bool) {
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
		if mm, ok := paraSistema(m, sys); ok {
			out = append(out, mm)
		}
	}
	return out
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
func ehFedora(c *Ctx) bool {
	return c.Sys != nil && (c.Sys.Familia == sysinfo.Fedora || c.Sys.Familia == sysinfo.FedoraAtomico)
}

// atomico diz se o Ctx trabalha no host do Silverblue (dentro da box, a
// família é a do Fedora).
func ehAtomico(c *Ctx) bool { return c.Sys != nil && c.Sys.Familia == sysinfo.FedoraAtomico }

// arch diz se o sistema é da família Arch (CachyOS).
func ehArch(c *Ctx) bool { return c.Sys != nil && c.Sys.Familia == sysinfo.Arch }

// kde diz se o desktop é o KDE Plasma (CachyOS ou Fedora KDE).
func ehKDE(c *Ctx) bool { return c.Sys != nil && c.Sys.Desktop == sysinfo.KDE }

// mint diz se o sistema é o Linux Mint (com Cinnamon).
func ehMint(c *Ctx) bool { return c.Sys != nil && c.Sys.Mint() }

// install instala pacotes de forma não interativa, com o apt no Ubuntu, o
// dnf no Fedora e o pacman no Arch (só dos repositórios oficiais; o AUR é
// com instalarAUR). Os nomes são os da distribuição: cada variante passa os
// seus. Também aceita o caminho de um .deb/.rpm baixado.
func install(c *Ctx, pkgs ...string) error {
	return installEnv(c, nil, pkgs...)
}

func installEnv(c *Ctx, env []string, pkgs ...string) error {
	return c.Pacotes.Instalar(c, env, pkgs...)
}

// pacoteInstalado consulta o gerenciador de pacotes (dpkg, rpm ou pacman).
func pacoteInstalado(c *Ctx, pkg string) bool { return c.Pacotes.Instalado(c, pkg) }

// instalarAUR instala pacotes do AUR, na ordem dada, com os PKGBUILDs nos
// commits fixados em pins.go (veja repo.InstalarAUR).
func instalarAUR(c *Ctx, pkgs ...string) error { return repo.InstalarAUR(c, pinsAUR, pkgs...) }

// sudoersAUR é o sudoers que as versões anteriores criavam durante a
// instalação do AUR (o pacman sem senha para o usuário, para o paru). Não é
// mais criado, mas pode ter sobrado de uma execução interrompida: veja
// LimparSobras.
const sudoersAUR = "/etc/sudoers.d/90-post-install-aur"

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
func garantir(c *Ctx, bin, pkg string) error {
	if c.Exists(bin) {
		return nil
	}
	return install(c, pkg)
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

func ensureFlathub(c *Ctx) error {
	return c.Run("flatpak", "remote-add", "--if-not-exists", "flathub", "https://flathub.org/repo/flathub.flatpakrepo")
}

// ensureFlathubFedora: o Fedora pode trazer o Flathub já cadastrado, mas
// desativado ou filtrado (só alguns apps); o remote-modify o deixa completo.
func ensureFlathubFedora(c *Ctx) error {
	return step(func() error { return ensureFlathub(c) }, func() error {
		return c.Run("flatpak", "remote-modify", "--enable", "--no-filter", "flathub")
	})
}

// garantirFlathub cadastra o Flathub (no Fedora, também o ativa e tira o
// filtro).
func garantirFlathub(c *Ctx) error {
	if ehFedora(c) {
		return ensureFlathubFedora(c)
	}
	return ensureFlathub(c)
}

func flatpakInstall(c *Ctx, apps ...string) error {
	if len(apps) == 0 {
		return nil
	}
	return c.Run("flatpak", append([]string{"install", "-y", "flathub"}, apps...)...)
}

// addUserToGroup adiciona o usuário alvo a um grupo, se o grupo existir.
func addUserToGroup(c *Ctx, group string) error {
	if !c.Probe("getent", "group", group) {
		return nil
	}
	if ehAtomico(c) {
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
