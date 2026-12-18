package silverblue

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/openlogi"
	"github.com/vinicgobbi/post-install/internal/core"
)

// OpenLogi instala o OpenLogi pelo bundle Flatpak da release e remove o
// Solaar.
//
// O Flatpak não instala a regra UDEV: ela vai para o /etc do host, que é
// gravável no Silverblue.
func OpenLogi() core.Module {
	return core.Module{
		ID:    "openlogi",
		Grupo: core.GrupoAplicativos,
		Title: "OpenLogi (Logitech)",
		Desc:  "Instala o OpenLogi pelo bundle Flatpak da última release (SHA-256 conferido), com a regra UDEV no host, e remove o Solaar",
		Run: func(c *core.Ctx) error {
			if err := openlogi.RemoverSolaar(c, nil); err != nil {
				return err
			}
			return openlogi.InstalarFlatpak(c, flatpak.FlathubCompleto)
		},
	}
}

// Bitwarden instala o Bitwarden desktop.
func Bitwarden() core.Module {
	return core.Module{
		ID:    "bitwarden",
		Grupo: core.GrupoAplicativos,
		Title: "Bitwarden",
		Desc:  "Instala o Bitwarden desktop pelo Flatpak (no Silverblue não há pacote nativo; a integração com o navegador pode não funcionar no Flatpak)",
		Run:   func(c *core.Ctx) error { return InstalarFlatpaks(c, "Bitwarden", "com.bitwarden.desktop") },
	}
}

// Chrome instala o Google Chrome.
func Chrome() core.Module {
	return core.Module{
		ID:    "chrome",
		Grupo: core.GrupoAplicativos,
		Title: "Google Chrome",
		Desc:  "Instala o Google Chrome pelo Flatpak (com.google.Chrome, do Flathub)",
		Run:   func(c *core.Ctx) error { return InstalarFlatpaks(c, "Google Chrome", "com.google.Chrome") },
	}
}
