// Package mint é o Linux Mint, sobre a base do Ubuntu.
package mint

import (
	"slices"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
)

// Flatpaks cadastra o Flathub e instala a lista de apps.
//
// O Mint já traz o Flatpak e o Flathub, e a loja dele (mintinstall) já
// mostra os Flatpaks. O plugin snap do GNOME Software puxaria o snapd,
// que o Mint bloqueia (/etc/apt/preferences.d/nosnap.pref).
// Sem o Gradia: no Cinnamon, a captura é do Flameshot (atalhos_gnome).
func Flatpaks() core.Module {
	return core.Module{
		ID:    "flatpaks",
		Grupo: core.GrupoAplicativos,
		Title: "Flatpaks",
		Desc:  "Flathub e a lista de aplicativos (Postman, Spotify, Obsidian, etc.), sem o Gradia",
		Run: func(c *core.Ctx) error {
			return flatpak.InstalarLista(c, slices.DeleteFunc(slices.Clone(config.Flatpaks), func(a string) bool { return a == gnome.Gradia }))
		},
	}
}
