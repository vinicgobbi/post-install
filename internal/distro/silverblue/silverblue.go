package silverblue

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Camadas instala no host, numa transação só do rpm-ostree, os pacotes que
// os módulos marcados precisam (o campo Camadas de cada um).
func Camadas() core.Module {
	return core.Module{
		ID:    "camadas",
		Grupo: core.GrupoSistema,
		Title: "Pacotes do host (rpm-ostree)",
		Desc:  "Instala no host, numa transação só do rpm-ostree, os pacotes que os módulos marcados precisam fora da box e dos Flatpaks (ex.: Tailscale, distrobox, extensões do Nautilus), aplicados na hora (--apply-live)",
		Run:   aplicarCamadas,
	}
}

// BoxDev cria a distrobox de desenvolvimento, onde rodam os módulos de
// terminal e de desenvolvimento.
func BoxDev() core.Module {
	return core.Module{
		ID:      "box_dev",
		Grupo:   core.GrupoSistema,
		Title:   "Distrobox de desenvolvimento",
		Desc:    "Cria a distrobox \"" + NomeBox + "\" (Fedora, mesma versão do host) com home própria em ~/" + HomeBox + ", a pasta de projetos no mesmo caminho do host e o ~/.ssh só para leitura; as ferramentas de terminal e de desenvolvimento são instaladas nela",
		Run:     criarBoxDev,
		Camadas: []string{"distrobox"},
	}
}

// aplicarCamadas grava o que os módulos marcados precisam antes (ex.: o .repo
// do Tailscale) e instala os pacotes de todos eles que ainda faltam no host.
// O --apply-live aplica a transação no sistema em uso, para os módulos
// seguintes já encontrarem os pacotes; o --idempotent não falha com pacotes
// já pedidos numa execução anterior.
func aplicarCamadas(c *core.Ctx) error {
	var pkgs []string
	for _, m := range c.Selecionados {
		if m.PrepararCamadas != nil {
			if err := m.PrepararCamadas(c); err != nil {
				return fmt.Errorf("preparando os pacotes de '%s': %w", m.Title, err)
			}
		}
		for _, p := range m.Camadas {
			if !slices.Contains(pkgs, p) {
				pkgs = append(pkgs, p)
			}
		}
	}
	// O rpm-ostree recusa pacotes que já vêm na imagem.
	var faltam []string
	for _, p := range pkgs {
		if !c.Pacotes.Instalado(c, p) {
			faltam = append(faltam, p)
		}
	}
	if len(faltam) == 0 {
		c.Log.Infof("Os pacotes que os módulos marcados precisam no host já estão instalados.")
		return nil
	}
	c.Log.Infof("Instalando no host, numa transação só do rpm-ostree: %s...", strings.Join(faltam, ", "))
	if err := c.Run("rpm-ostree", append([]string{"install", "--idempotent", "--apply-live"}, faltam...)...); err != nil {
		return err
	}
	c.Log.Successf("Pacotes instalados no host: já valem agora e continuam no próximo boot.")
	return nil
}

// CopiarGrupoDoSistema: no Silverblue, os grupos do sistema (libvirt, kvm...)
// ficam em /usr/lib/group (nss-altfiles), e o usermod só altera o
// /etc/group. A linha do grupo é copiada para lá antes, como na documentação
// do Fedora Silverblue.
func CopiarGrupoDoSistema(c *core.Ctx, grupo string) error {
	etc, _ := c.ReadFile("/etc/group")
	if linhaDoGrupo(string(etc), grupo) != "" {
		return nil
	}
	lib, err := c.ReadFile("/usr/lib/group")
	if err != nil {
		return nil
	}
	linha := linhaDoGrupo(string(lib), grupo)
	if linha == "" {
		return nil
	}
	c.Log.Infof("Copiando o grupo %s de /usr/lib/group para /etc/group.", grupo)
	return c.AppendFile("/etc/group", linha+"\n")
}

func linhaDoGrupo(conteudo, grupo string) string {
	for _, l := range strings.Split(conteudo, "\n") {
		if strings.HasPrefix(l, grupo+":") {
			return l
		}
	}
	return ""
}

// scriptCriarBox cria a box se ela ainda não existir. A pasta de projetos
// (no idioma do sistema, como em projetos.Script) é montada no mesmo
// caminho do host, para o "Abrir com o VSCode" do gerenciador de arquivos
// passar um caminho que existe dentro da box, e ganha um link na home da
// box. O ~/.ssh do host entra só para leitura no lugar do ~/.ssh da box. A
// primeira entrada inicializa a box (instala o que o distrobox precisa nela).
const scriptCriarBox = `set -e
if podman container exists %[1]s; then
    echo "A box %[1]s já existe: nada a criar."
    exit 0
fi
if [[ "$LANG" == pt_* ]]; then proj="$HOME/Projetos"; else proj="$HOME/Projects"; fi
box_home=%[3]s
mkdir -p "$proj" "$box_home"
mkdir -p -m 700 "$HOME/.ssh"
distrobox create --yes --name %[1]s --image %[2]s --home "$box_home" \
    --volume "$proj:$proj" --volume "$HOME/.ssh:$box_home/.ssh:ro"
distrobox enter --no-tty --no-workdir --name %[1]s -- true
ln -sfn "$proj" "$box_home/$(basename "$proj")"
`

func criarBoxDev(c *core.Ctx) error {
	home, err := usuario.Home(c)
	if err != nil {
		return err
	}
	boxHome := filepath.Join(home, HomeBox)
	imagem := imagemBox + c.Sys.VersionID
	c.Log.Infof("Criando a distrobox %s (%s, home em %s)...", NomeBox, imagem, boxHome)
	err = step(
		func() error {
			return c.AsUser(fmt.Sprintf(scriptCriarBox, NomeBox, shQuote(imagem), shQuote(boxHome)))
		},
		func() error { return NaBox(c).Run("dnf", "upgrade", "-y") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Distrobox %s pronta (entre com: distrobox enter %s).", NomeBox, NomeBox)
	return nil
}

// ExportarVSCode põe o VSCode da box no menu de apps do host e como o comando
// "code" (em ~/.local/bin do host e, para quem não tem essa pasta no PATH,
// como o gerenciador de arquivos, em /usr/local/bin).
//
// O de /usr/local/bin é um script do root, e não um link para o de
// ~/.local/bin: essa pasta está no secure_path do sudo, e o link levaria o
// root a rodar um arquivo que o usuário pode alterar. O link que versões
// anteriores criavam é apagado antes (o WriteFile seguiria o link e gravaria
// no arquivo do usuário).
func ExportarVSCode(c *core.Ctx) error {
	h := c.NoHost()
	home, err := usuario.Home(h)
	if err != nil {
		return err
	}
	bin := filepath.Join(home, ".local/bin")
	c.Log.Infof("Exportando o VSCode da box %s para o host...", NomeBox)
	return step(
		func() error {
			return c.AsUser("set -e\ndistrobox-export --app code\ndistrobox-export --bin /usr/bin/code --export-path " + shQuote(bin) + "\n")
		},
		func() error {
			if h.Probe("test", "-L", codeHost) {
				return h.Run("rm", "-f", codeHost)
			}
			return nil
		},
		func() error { return h.WriteFile(codeHost, scriptCodeHost, 0o755) },
	)
}

// codeHost é o comando "code" do host para todos os usuários.
const codeHost = "/usr/local/bin/code"

// scriptCodeHost abre o VSCode da box de quem o roda.
const scriptCodeHost = "#!/bin/sh\n" +
	"# Gerado pelo post-install: abre o VSCode da distrobox " + NomeBox + ".\n" +
	"exec distrobox-enter -n " + NomeBox + " -- /usr/bin/code \"$@\"\n"

// ConfigurarShell põe o Zsh e os dotfiles no host e, como a box tem
// home própria, também nela: o mesmo bootstrap dos dotfiles roda lá dentro.
// dotfiles são os dotfiles no commit fixado.
func ConfigurarShell(c *core.Ctx, dotfiles repo.Pin) error {
	if err := terminal.ConfigurarShell(c, dotfiles, "zsh", "git", "curl"); err != nil {
		return err
	}
	if !TemBox(c) {
		return nil
	}
	box := NaBox(c)
	c.Log.Infof("Configurando o Zsh e os dotfiles também na box %s...", NomeBox)
	err := step(
		func() error { return box.Pacotes.Instalar(box, nil, "zsh", "git", "curl") },
		func() error { return box.Run("usermod", "-s", "/usr/bin/zsh", c.User) },
		func() error { return box.AsUser(terminal.ScriptDotfiles(dotfiles)) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Zsh e dotfiles configurados também na box %s.", NomeBox)
	return nil
}

// ConfigurarPodman: o Podman já vem na imagem; o host só recebe a
// configuração. Na box, o podman é o do host (pelo distrobox-host-exec, como
// indica a documentação do distrobox), para o podman-compose e os dev
// containers usarem os mesmos containers e imagens.
func ConfigurarPodman(c *core.Ctx) error {
	c.Log.Infof("Configurando o Podman do host...")
	if err := dev.ConfigurarPodman(c); err != nil {
		return err
	}
	if TemBox(c) {
		box := NaBox(c)
		c.Log.Infof("Instalando o podman-compose na box %s, usando o Podman do host...", NomeBox)
		err := step(
			func() error { return box.Pacotes.Instalar(box, nil, "podman-compose") },
			func() error { return box.Symlink("/usr/bin/distrobox-host-exec", "/usr/local/bin/podman") },
		)
		if err != nil {
			return err
		}
	}
	c.Log.Successf("Podman configurado para %s (rootless).", c.User)
	return nil
}

// InstalarVirtManager: o libvirt e o QEMU ficam no host (camadas);
// a interface, pelo Flatpak, conectada ao libvirt do sistema.
func InstalarVirtManager(c *core.Ctx) error {
	c.Log.Infof("Configurando o QEMU/KVM e o libvirt e instalando o virt-manager (Flatpak)...")
	rede.AvisarSemVirtualizacao(c)
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, rede.PacotesLibvirt...) },
		func() error {
			return c.Run("systemctl", append([]string{"enable", "--now"}, rede.SocketsLibvirt()...)...)
		},
		func() error { return usuario.AdicionarAoGrupo(c, "libvirt") },
		func() error { return usuario.AdicionarAoGrupo(c, "kvm") },
		func() error { return flatpak.FlathubCompleto(c) },
		func() error { return flatpak.Instalar(c, "org.virt_manager.virt-manager") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("virt-manager instalado. '%s' foi adicionado aos grupos libvirt/kvm (é preciso reabrir a sessão para valer).", c.User)
	return nil
}

// InstalarFlatpaks instala apps do Flathub no lugar dos pacotes nativos.
func InstalarFlatpaks(c *core.Ctx, nome string, apps ...string) error {
	c.Log.Infof("Instalando pelo Flatpak: %s...", nome)
	if err := step(func() error { return flatpak.FlathubCompleto(c) }, func() error { return flatpak.Instalar(c, apps...) }); err != nil {
		return err
	}
	c.Log.Successf("Instalado pelo Flatpak: %s.", nome)
	return nil
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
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

// Shell é o módulo do Zsh e dos dotfiles. A box tem home própria: o Zsh e
// os dotfiles vão para os dois lados.
func Shell(dotfiles repo.Pin) core.Module {
	return core.Module{
		ID:      "shell",
		Grupo:   core.GrupoTerminal,
		Title:   "Zsh e dotfiles",
		Desc:    "Zsh como shell padrão e os dotfiles pessoais (Oh My Zsh, plugins, tema, fontes e configurações), no host e na box " + NomeBox,
		Camadas: []string{"zsh", "git", "curl"},
		Run:     func(c *core.Ctx) error { return ConfigurarShell(c, dotfiles) },
	}
}
