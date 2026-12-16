package silverblue

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/solaar"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Solaar instala e configura o Solaar.
//
// O Flatpak não instala a regra UDEV: ela vai para o /etc do host, que é
// gravável no Silverblue.
func Solaar() core.Module {
	return core.Module{
		ID:    "solaar",
		Grupo: core.GrupoAplicativos,
		Title: "Solaar (Logitech)",
		Desc:  "Instala o Solaar pelo Flatpak, a regra UDEV do receptor Logitech Unifying e o início junto da sessão, só na bandeja",
		Run: func(c *core.Ctx) error {
			if err := solaar.InstalarFlatpak(c, flatpak.FlathubCompleto); err != nil {
				return err
			}
			return solaar.Configurar(c)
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
