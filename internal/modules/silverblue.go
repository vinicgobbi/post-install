package modules

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// No Fedora Silverblue o /usr é só leitura e não há dnf no host. Os módulos
// seguem três caminhos, nesta ordem de preferência:
//
//   - apps gráficos pelo Flatpak;
//   - ferramentas de terminal e de desenvolvimento numa distrobox Fedora
//     (nomeBox), com home própria para não misturar a configuração dela com
//     a do host; os módulos marcados com Box rodam lá dentro com o código da
//     variante do Fedora (veja Ctx.naBox);
//   - o que precisa do host (daemons, udev, extensões do Nautilus) em camadas
//     do rpm-ostree, juntadas numa transação só pelo módulo camadas.

// nomeBox é a distrobox de desenvolvimento.
const nomeBox = "dev"

// imagemBox é a imagem da box, na mesma versão do Fedora do host: os binários
// compilados lá dentro usam as mesmas bibliotecas.
const imagemBox = "registry.fedoraproject.org/fedora-toolbox:"

// homeBox é a home da box, relativa à home do usuário no host.
const homeBox = ".local/share/distrobox/" + nomeBox

var camadas = Module{
	ID:    "camadas",
	Grupo: GrupoSistema,
	Title: "Pacotes do host (rpm-ostree)",
	Desc:  "Instala no host, numa transação só do rpm-ostree, os pacotes que os módulos marcados precisam fora da box e dos Flatpaks (ex.: Tailscale, distrobox, extensões do Nautilus), aplicados na hora (--apply-live)",
	Silverblue: &Variante{
		Run: aplicarCamadas,
	},
}

// aplicarCamadas grava o que os módulos marcados precisam antes (ex.: o .repo
// do Tailscale) e instala os pacotes de todos eles que ainda faltam no host.
// O --apply-live aplica a transação no sistema em uso, para os módulos
// seguintes já encontrarem os pacotes; o --idempotent não falha com pacotes
// já pedidos numa execução anterior.
func aplicarCamadas(c *Ctx) error {
	var pkgs []string
	for _, m := range c.Selecionados {
		if m.PrepararCamadas != nil {
			if err := m.PrepararCamadas(c); err != nil {
				return errorf("preparando os pacotes de '%s': %w", m.Title, err)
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
		if !c.pacoteInstalado(p) {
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

// conferirCamadas é o c.install no host do Silverblue: os pacotes já devem ter
// vindo da imagem ou do módulo camadas, então só confere.
func (c *Ctx) conferirCamadas(pkgs ...string) error {
	if c.DryRun {
		c.Log.Infof("[dry-run] conferir no host (da imagem ou das camadas): %s", strings.Join(pkgs, " "))
		return nil
	}
	var faltam []string
	for _, p := range pkgs {
		if strings.Contains(p, "/") {
			return errorf("no Silverblue não dá para instalar %s direto no host", p)
		}
		if !c.pacoteInstalado(p) {
			faltam = append(faltam, p)
		}
	}
	if len(faltam) > 0 {
		return errorf("faltam no host os pacotes %s: no Silverblue eles entram pelo módulo 'camadas' (rpm-ostree)", strings.Join(faltam, ", "))
	}
	return nil
}

// copiarGrupoDoSistema: no Silverblue, os grupos do sistema (libvirt, kvm...)
// ficam em /usr/lib/group (nss-altfiles), e o usermod só altera o
// /etc/group. A linha do grupo é copiada para lá antes, como na documentação
// do Fedora Silverblue.
func copiarGrupoDoSistema(c *Ctx, grupo string) error {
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

// ---- Box de desenvolvimento ----

var boxDev = Module{
	ID:    "box_dev",
	Grupo: GrupoSistema,
	Title: "Distrobox de desenvolvimento",
	Desc:  "Cria a distrobox \"" + nomeBox + "\" (Fedora, mesma versão do host) com home própria em ~/" + homeBox + ", a pasta de projetos no mesmo caminho do host e o ~/.ssh só para leitura; as ferramentas de terminal e de desenvolvimento são instaladas nela",
	Silverblue: &Variante{
		Camadas: []string{"distrobox"},
		Run:     criarBoxDev,
	},
}

// scriptCriarBox cria a box se ela ainda não existir. A pasta de projetos
// (no idioma do sistema, como em scriptPastaProjetos) é montada no mesmo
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

func criarBoxDev(c *Ctx) error {
	home, err := userHome(c)
	if err != nil {
		return err
	}
	boxHome := filepath.Join(home, homeBox)
	imagem := imagemBox + c.Sys.VersionID
	c.Log.Infof("Criando a distrobox %s (%s, home em %s)...", nomeBox, imagem, boxHome)
	err = step(
		func() error { return c.AsUser(fmt.Sprintf(scriptCriarBox, nomeBox, shQuote(imagem), shQuote(boxHome))) },
		func() error { return c.naBox().Run("dnf", "upgrade", "-y") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Distrobox %s pronta (entre com: distrobox enter %s).", nomeBox, nomeBox)
	return nil
}

// naBox devolve o Ctx que trabalha dentro da box de desenvolvimento, como um
// Fedora (para as variantes do Fedora valerem lá dentro).
func (c *Ctx) naBox() *Ctx {
	if c.host != nil {
		return c
	}
	cc := *c
	cc.Runner = c.Runner.NaBox(nomeBox)
	if c.Sys != nil {
		sys := *c.Sys
		sys.Familia = sysinfo.Fedora
		cc.Sys = &sys
	}
	cc.host = c
	return &cc
}

// noHost devolve o Ctx do host (o próprio, fora da box).
func (c *Ctx) noHost() *Ctx {
	if c.host != nil {
		return c.host
	}
	return c
}

// temBox diz se a box de desenvolvimento existe ou vai ser criada nesta
// execução (módulos que configuram o host e, se houver, também a box).
func (c *Ctx) temBox() bool {
	if slices.ContainsFunc(c.Selecionados, func(m Module) bool { return m.ID == boxDev.ID }) {
		return true
	}
	_, err := c.noHost().OutputAsUser("podman container exists " + nomeBox)
	return err == nil
}

// exportarVSCode põe o VSCode da box no menu de apps do host e como o comando
// "code" (em ~/.local/bin do host, com um link em /usr/local/bin para quem
// não tem essa pasta no PATH, como o gerenciador de arquivos).
func exportarVSCode(c *Ctx) error {
	h := c.noHost()
	home, err := userHome(h)
	if err != nil {
		return err
	}
	bin := filepath.Join(home, ".local/bin")
	c.Log.Infof("Exportando o VSCode da box %s para o host...", nomeBox)
	return step(
		func() error {
			return c.AsUser("set -e\ndistrobox-export --app code\ndistrobox-export --bin /usr/bin/code --export-path " + shQuote(bin) + "\n")
		},
		func() error { return h.Symlink(filepath.Join(bin, "code"), "/usr/local/bin/code") },
	)
}

// configurarShellSilverblue põe o Zsh e os dotfiles no host e, como a box tem
// home própria, também nela: o mesmo bootstrap dos dotfiles roda lá dentro.
func configurarShellSilverblue(c *Ctx) error {
	if err := configurarShell(c, "zsh", "git", "curl"); err != nil {
		return err
	}
	if !c.temBox() {
		return nil
	}
	box := c.naBox()
	c.Log.Infof("Configurando o Zsh e os dotfiles também na box %s...", nomeBox)
	err := step(
		func() error { return box.install("zsh", "git", "curl") },
		func() error { return box.Run("usermod", "-s", "/usr/bin/zsh", c.User) },
		func() error { return box.AsUser(scriptDotfiles()) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Zsh e dotfiles configurados também na box %s.", nomeBox)
	return nil
}

// configurarPodmanSilverblue: o Podman já vem na imagem; o host só recebe a
// configuração. Na box, o podman é o do host (pelo distrobox-host-exec, como
// indica a documentação do distrobox), para o podman-compose e os dev
// containers usarem os mesmos containers e imagens.
func configurarPodmanSilverblue(c *Ctx) error {
	c.Log.Infof("Configurando o Podman do host...")
	if err := configurarPodman(c); err != nil {
		return err
	}
	if c.temBox() {
		box := c.naBox()
		c.Log.Infof("Instalando o podman-compose na box %s, usando o Podman do host...", nomeBox)
		err := step(
			func() error { return box.install("podman-compose") },
			func() error { return box.Symlink("/usr/bin/distrobox-host-exec", "/usr/local/bin/podman") },
		)
		if err != nil {
			return err
		}
	}
	c.Log.Successf("Podman configurado para %s (rootless).", c.User)
	return nil
}

// pacotesLibvirt são os daemons do libvirt com o QEMU/KVM no Fedora.
var pacotesLibvirt = []string{"qemu-kvm", "libvirt-daemon-kvm", "libvirt-daemon-config-network"}

// instalarVirtManagerSilverblue: o libvirt e o QEMU ficam no host (camadas);
// a interface, pelo Flatpak, conectada ao libvirt do sistema.
func instalarVirtManagerSilverblue(c *Ctx) error {
	c.Log.Infof("Configurando o QEMU/KVM e o libvirt e instalando o virt-manager (Flatpak)...")
	avisarSemVirtualizacao(c)
	err := step(
		func() error { return c.install(pacotesLibvirt...) },
		func() error { return c.Run("systemctl", append([]string{"enable", "--now"}, socketsLibvirt()...)...) },
		func() error { return c.addUserToGroup("libvirt") },
		func() error { return c.addUserToGroup("kvm") },
		c.garantirFlathub,
		func() error { return c.flatpakInstall("org.virt_manager.virt-manager") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("virt-manager instalado. '%s' foi adicionado aos grupos libvirt/kvm (é preciso reabrir a sessão para valer).", c.User)
	return nil
}

// instalarFlatpaks instala apps do Flathub no lugar dos pacotes nativos.
func instalarFlatpaks(c *Ctx, nome string, apps ...string) error {
	c.Log.Infof("Instalando pelo Flatpak: %s...", nome)
	if err := step(c.garantirFlathub, func() error { return c.flatpakInstall(apps...) }); err != nil {
		return err
	}
	c.Log.Successf("Instalado pelo Flatpak: %s.", nome)
	return nil
}
