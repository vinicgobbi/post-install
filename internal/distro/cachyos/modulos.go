package cachyos

import (
	"github.com/vinicgobbi/post-install/internal/comum/appimage"
	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/openlogi"
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/comum/teclado"
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
	"github.com/vinicgobbi/post-install/internal/pins"
)

// Modulos são os módulos do CachyOS, na ordem de execução, com o GNOME ou,
// com kde, o KDE Plasma.
func Modulos(kde bool) []core.Module {
	return append(append(sistemaEApps(), desktop(kde)...), Limpeza())
}

func sistemaEApps() []core.Module {
	return []core.Module{
		Mirrors(),
		Atualizacao(),
		teclado.Cedilha(),
		Ferramentas(),
		// O padrão do CachyOS é o fish; o módulo troca para o zsh como nas
		// outras.
		terminal.Shell(terminal.Zsh{OhMyZsh: pins.OhMyZsh, Plugins: pins.PluginsZsh}, "zsh", "git", "zoxide"),
		FirefoxThunderbird(),
		Chrome(pins.AUR),
		Bitwarden(),
		RemoverLibreoffice(),
		Flatpaks(),
		flatpak.Jogos(flatpak.Flathub),
		appimage.AppImages(),
		OpenLogi(),
		openlogi.ModuloConfig(false),
		GitGCM(),
		Podman(),
		VSCode(pins.AUR),
		Go(),
		Mise(),
		dev.Node(),
		PHPSQLServer(pins.AUR),
		Rust(),
		ClaudeCode(),
		dev.DeployDev(),
		Tailscale(),
		// No CachyOS com KDE, segue o gufw.
		rede.Ufw(false),
		OVPN(),
		VirtManager(),
	}
}

func desktop(comKDE bool) []core.Module {
	if comKDE {
		return []core.Module{
			kde.PapelParede(),
			kde.Atalhos("spectacle"),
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
			Pacotes:       []string{"python-nautilus", "python-gobject", "wl-clipboard", "xclip", "git"},
			VSCode:        pins.VSCodeNautilus,
			CopiarCaminho: pins.CopiarCaminho,
		}),
		gnome.Menu([]string{"GNOME"}),
	}
}
