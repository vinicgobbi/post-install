package cachyos

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/openlogi"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

// OpenLogi instala o OpenLogi pelo .pkg.tar.zst da release e remove o
// Solaar.
//
// O pacote traz a regra UDEV (com uaccess) e o agente como serviço do
// usuário. O pacote pronto evita compilar o Rust do PKGBUILD do AUR.
func OpenLogi() core.Module {
	return core.Module{
		ID:    "openlogi",
		Grupo: core.GrupoAplicativos,
		Title: "OpenLogi (Logitech)",
		Desc:  "Instala o OpenLogi (.pkg.tar.zst da última release, SHA-256 conferido), com a regra UDEV e o agente iniciando junto da sessão, e remove o Solaar",
		Run: func(c *core.Ctx) error {
			remover := func(pkgs ...string) error {
				return c.Run("pacman", append([]string{"-Rns", "--noconfirm"}, pkgs...)...)
			}
			if err := openlogi.RemoverSolaar(c, remover, "solaar"); err != nil {
				return err
			}
			return openlogi.InstalarPacote(c, ".pkg.tar.zst", func(pkg string) error {
				return c.Run("pacman", "-U", "--needed", "--noconfirm", pkg)
			})
		},
	}
}

// RemoverLibreoffice remove o LibreOffice nativo.
//
// O CachyOS não traz o LibreOffice; remove só se houver algum pacote.
func RemoverLibreoffice() core.Module {
	return core.Module{
		ID:    "remover_libreoffice",
		Grupo: core.GrupoAplicativos,
		Title: "Remover LibreOffice nativo",
		Desc:  "Remove o LibreOffice do sistema (será substituído pela versão Flatpak)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Removendo LibreOffice pré-instalado...")
			out, _ := c.Output("pacman", "-Qq")
			var pkgs []string
			for _, p := range strings.Fields(out) {
				if strings.HasPrefix(p, "libreoffice") {
					pkgs = append(pkgs, p)
				}
			}
			if len(pkgs) == 0 {
				c.Log.Infof("LibreOffice nativo não está instalado.")
				return nil
			}
			if err := c.Run("pacman", append([]string{"-Rns", "--noconfirm"}, pkgs...)...); err != nil {
				return err
			}
			c.Log.Successf("LibreOffice nativo removido.")
			return nil
		},
	}
}

// Flatpaks cadastra o Flathub e instala a lista de apps.
//
// No KDE, o Discover já mostra os Flatpaks; no GNOME do Arch, o GNOME
// Software também.
func Flatpaks() core.Module {
	return core.Module{
		ID:    "flatpaks",
		Grupo: core.GrupoAplicativos,
		Title: "Flatpaks",
		Desc:  "Flathub e a lista de aplicativos (Postman, Spotify, Obsidian, etc.)",
		Run:   func(c *core.Ctx) error { return flatpak.InstalarLista(c, config.Flatpaks) },
	}
}

// Bitwarden instala o Bitwarden desktop.
func Bitwarden() core.Module {
	return core.Module{
		ID:    "bitwarden",
		Grupo: core.GrupoAplicativos,
		Title: "Bitwarden",
		Desc:  "Instala o Bitwarden desktop pelo pacote dos repositórios oficiais (necessário para integração nativa com o navegador)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando Bitwarden nativo (integração com navegador)...")
			if err := c.Pacotes.Instalar(c, nil, "bitwarden"); err != nil {
				return err
			}
			c.Log.Successf("Bitwarden instalado nativamente.")
			return nil
		},
	}
}

// Chrome instala o Google Chrome.
//
// O Chrome não está nos repositórios do Arch: vem do AUR (pacote
// google-chrome, que baixa o .deb oficial e confere o checksum). pins são os
// commits fixados dos PKGBUILDs.
func Chrome(pins map[string]repo.Pin) core.Module {
	return core.Module{
		ID:    "chrome",
		Grupo: core.GrupoAplicativos,
		Title: "Google Chrome",
		Desc:  "Instala o Google Chrome pelo AUR (google-chrome, com o paru)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Google Chrome pelo AUR...")
			if err := repo.InstalarAUR(c, pins, "google-chrome"); err != nil {
				return err
			}
			c.Log.Successf("Google Chrome instalado.")
			return nil
		},
	}
}
