package silverblue

import (
	"github.com/vinicgobbi/post-install/internal/comum/openlogi"
	"slices"

	"github.com/vinicgobbi/post-install/internal/comum/appimage"
	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/teclado"
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/pins"
)

// Modulos são os módulos do Silverblue, na ordem de execução. As camadas
// vêm antes da atualização: o --apply-live não aplica por cima de um
// deployment com base nova. Os de desenvolvimento rodam na box, com os
// módulos do Fedora.
func Modulos() []core.Module {
	return []core.Module{
		Camadas(),
		comCamadas(Atualizacao()),
		comCamadas(BoxDev()),
		teclado.Cedilha(),
		naBox(fedora.Ferramentas(), "git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI), nmap, pipx, ffmpeg (ffmpeg-free), btop e FUSE 2 para AppImages, na box "+NomeBox),
		comCamadas(Shell(terminal.Zsh{OhMyZsh: pins.OhMyZsh, Plugins: pins.PluginsZsh})),
		FirefoxThunderbird(),
		Chrome(),
		Bitwarden(),
		// Como no Workstation: o Flatpak e o GNOME Software já vêm na imagem.
		fedora.Flatpaks(),
		flatpak.Jogos(flatpak.FlathubCompleto),
		// As ferramentas ficam na box: o FUSE 2 entra pelas camadas, e os
		// AppImages rodam no host.
		comCamadas(semDeps(appimage.AppImages(), "fuse-libs")),
		OpenLogi(),
		openlogi.ModuloConfig(true),
		naBox(fedora.GitGCM(), ""),
		Podman(),
		// Na box, exportado para o menu de apps e como o comando "code" do host.
		naBox(core.Module{
			ID:    "vscode",
			Grupo: core.GrupoDesenvolvimento,
			Title: fedora.VSCode().Title,
			Run: func(c *core.Ctx) error {
				return step(func() error { return fedora.InstalarVSCode(c) }, func() error { return ExportarVSCode(c) })
			},
		}, "VSCode pelo repositório oficial da Microsoft, na box "+NomeBox+", exportado para o menu de apps e como o comando code do host"),
		naBox(fedora.Go(), "Go pelo pacote golang do Fedora, na box "+NomeBox),
		// Na box, a ativação vai para o .zshrc/.bashrc da home dela.
		naBox(fedora.Mise(), "Gerenciador de versões de ferramentas (Node, pnpm, Rust...) pelo repositório oficial, na box "+NomeBox+", ativado no .zshrc e no .bashrc dela"),
		naBox(dev.Node(), ""),
		naBox(fedora.PHPSQLServer(), ""),
		naBox(fedora.Rust(), ""),
		naBox(fedora.ClaudeCode(), ""),
		naBox(dev.DeployDev(), ""),
		comCamadas(Tailscale()),
		comCamadas(nasCamadas(fedora.Firewall(false), "firewall-config")),
		comCamadas(nasCamadas(fedora.OVPN(false), "NetworkManager-openvpn-gnome")),
		comCamadas(VirtManager()),
		comCamadas(nasCamadas(fedora.TemasYaru(), "yaru-icon-theme", "adw-gtk3-theme")),
		gnome.PapelParede(),
		// O make é das extensões instaladas do repositório git (make install).
		comCamadas(nasCamadas(gnome.Extensoes(), "make")),
		gnome.Atalhos(flatpak.FlathubCompleto),
		// O "code" do host é o VSCode exportado da box (módulo vscode).
		comCamadas(nasCamadas(gnome.Nautilus(gnome.OpcoesNautilus{
			Pacotes:       fedora.PacotesNautilus,
			VSCode:        pins.VSCodeNautilus,
			CopiarCaminho: pins.CopiarCaminho,
		}), fedora.PacotesNautilus...)),
		gnome.Menu([]string{"GNOME"}),
		comCamadas(Limpeza()),
	}
}

// nasCamadas é o módulo m com os pacotes dele nas camadas do host.
func nasCamadas(m core.Module, pkgs ...string) core.Module {
	m.Camadas = pkgs
	return m
}

// semDeps é o módulo m sem dependências (ex.: o FUSE 2 das ferramentas, que
// no Silverblue entra pelas camadas), com os pacotes nas camadas.
func semDeps(m core.Module, pkgs ...string) core.Module {
	m.Deps = []string{}
	return nasCamadas(m, pkgs...)
}

// comCamadas faz o módulo depender do módulo camadas, se ele tiver pacotes
// (ou o que preparar) nas camadas.
func comCamadas(m core.Module) core.Module {
	if len(m.Camadas) > 0 || m.PrepararCamadas != nil {
		m.Deps = append(slices.Clone(m.Deps), "camadas")
	}
	return m
}

// naBox é o módulo m rodando na box de desenvolvimento (que ele passa a
// exigir), com a descrição desc, se dada.
func naBox(m core.Module, desc string) core.Module {
	if desc != "" {
		m.Desc = desc
	}
	m.Deps = append(slices.Clone(m.Deps), "box_dev")
	run := m.Run
	m.Run = func(c *core.Ctx) error { return run(NaBox(c)) }
	return m
}
