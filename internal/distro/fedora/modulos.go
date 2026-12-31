package fedora

import (
	"github.com/vinicgobbi/post-install/internal/comum/appimage"
	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/gf75"
	"github.com/vinicgobbi/post-install/internal/comum/openlogi"
	"github.com/vinicgobbi/post-install/internal/comum/teclado"
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
	"github.com/vinicgobbi/post-install/internal/pins"
)

// PacotesNautilus são as dependências das extensões do Nautilus no Fedora.
var PacotesNautilus = []string{"nautilus-python", "python3-gobject", "wl-clipboard", "xclip", "git"}

// Modulos são os módulos do Fedora Workstation, na ordem de execução; com
// kde, os do Fedora KDE Plasma.
func Modulos(kde bool) []core.Module {
	return append(append(sistemaEApps(kde), desktop(kde)...), Limpeza())
}

func sistemaEApps(kde bool) []core.Module {
	return []core.Module{
		Mirrors(),
		Atualizacao(),
		teclado.Cedilha(),
		Ferramentas(),
		// O chsh fica no util-linux, que já vem no Workstation.
		terminal.Shell(terminal.Zsh{OhMyZsh: pins.OhMyZsh, Plugins: pins.PluginsZsh}, "zsh", "git", "zoxide", "util-linux"),
		FirefoxThunderbird(),
		Chrome(),
		Bitwarden(),
		RemoverLibreoffice(),
		Flatpaks(),
		flatpak.Jogos(flatpak.FlathubCompleto),
		appimage.AppImages(),
		OpenLogi(),
		openlogi.ModuloConfig(false),
		gf75.Modulo(".rpm"),
		GitGCM(),
		Docker(),
		VSCode(),
		Go(),
		Mise(),
		dev.Node(),
		PHPSQLServer(),
		Rust(),
		ClaudeCode(),
		dev.DeployDev(),
		Tailscale(),
		Firewall(kde),
		OVPN(kde),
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
		gnome.Atalhos(flatpak.FlathubCompleto),
		gnome.Nautilus(gnome.OpcoesNautilus{
			Pacotes:       PacotesNautilus,
			VSCode:        pins.VSCodeNautilus,
			CopiarCaminho: pins.CopiarCaminho,
		}),
		gnome.Menu([]string{"GNOME"}),
	}
}
