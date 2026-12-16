package cachyos

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/solaar"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Solaar instala e configura o Solaar.
//
// O pacote do Arch já traz a regra UDEV (com uaccess, sem o grupo
// plugdev); o Flatpak segue como alternativa.
func Solaar() core.Module {
	return core.Module{
		ID:    "solaar",
		Grupo: core.GrupoAplicativos,
		Title: "Solaar (Logitech)",
		Desc:  "Instala o Solaar e a regra UDEV do receptor Logitech Unifying pelo pacote dos repositórios oficiais (com fallback para Flatpak) e o início junto da sessão, só na bandeja",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Solaar pelos repositórios oficiais...")
			if err := c.Pacotes.Instalar(c, nil, "solaar"); err != nil {
				c.Log.Warnf("Falha ao instalar o Solaar pelos repositórios (%v); instalando via Flatpak.", err)
				if err := solaar.InstalarFlatpak(c, flatpak.Flathub); err != nil {
					return err
				}
			} else {
				c.Log.Successf("Solaar instalado pelos repositórios oficiais.")
			}
			return solaar.Configurar(c)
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
