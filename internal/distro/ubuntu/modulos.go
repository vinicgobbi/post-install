package ubuntu

import (
	"github.com/vinicgobbi/post-install/internal/comum/appimage"
	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/gf75"
	"github.com/vinicgobbi/post-install/internal/comum/openlogi"
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/comum/teclado"
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
	"github.com/vinicgobbi/post-install/internal/pins"
)

// Modulos são os módulos do Ubuntu, na ordem de execução; com kde, os do
// Kubuntu (KDE Plasma).
func Modulos(kde bool) []core.Module {
	return append(append(sistemaEApps(kde), desktop(kde)...), Limpeza())
}

// sistemaEApps são os módulos de sistema, terminal, aplicativos,
// desenvolvimento e rede.
func sistemaEApps(kde bool) []core.Module {
	return []core.Module{
		Mirrors(),
		Atualizacao(),
		teclado.Cedilha(),
		// O shell vem antes dos módulos que escrevem no ~/.zshrc (mise e
		// node): ele troca pelo template do Oh My Zsh um .zshrc que não o carrega.
		Ferramentas(),
		terminal.Shell(terminal.Zsh{OhMyZsh: pins.OhMyZsh, Plugins: pins.PluginsZsh}, "zsh", "git", "zoxide"),
		FirefoxThunderbird(),
		Chrome(),
		Bitwarden(),
		RemoverLibreoffice(),
		Flatpaks(kde),
		flatpak.Jogos(flatpak.Flathub),
		appimage.AppImages(),
		OpenLogi(),
		openlogi.ModuloConfig(false),
		gf75.Modulo(".deb"),
		GitGCM(),
		Podman(),
		VSCode(),
		Go(),
		Mise(),
		dev.Node(),
		PHPSQLServer(),
		Rust(),
		ClaudeCode(),
		dev.DeployDev(),
		Tailscale(),
		// No Kubuntu, a interface do firewall é a do Plasma.
		rede.Ufw(kde),
		OVPN(kde),
		VirtManager(),
	}
}

// desktop são os módulos de aparência e do desktop; o menu de apps vem
// depois de tudo instalado, para organizar o que existir na máquina.
func desktop(comKDE bool) []core.Module {
	if comKDE {
		return []core.Module{
			kde.PapelParede(),
			kde.Atalhos("kde-spectacle"),
			kde.Dolphin(),
			kde.Paineis(),
		}
	}
	return []core.Module{
		TemasYaru(),
		gnome.PapelParede(),
		gnome.Extensoes(),
		gnome.Atalhos(flatpak.Flathub),
		gnome.Nautilus(gnome.OpcoesNautilus{
			Pacotes:       []string{"python3-nautilus", "python3-gi", "wl-clipboard", "xclip", "git"},
			VSCode:        pins.VSCodeNautilus,
			CopiarCaminho: pins.CopiarCaminho,
		}),
		// O Ubuntu acrescenta "ubuntu" aos nomes do GNOME em
		// OnlyShowIn/NotShowIn (XDG_CURRENT_DESKTOP=ubuntu:GNOME).
		gnome.Menu([]string{"ubuntu", "GNOME"}),
	}
}
