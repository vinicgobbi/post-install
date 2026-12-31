package ubuntu

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/openlogi"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

// OpenLogi instala o OpenLogi pelo .deb da release e remove o Solaar.
//
// O .deb traz a regra UDEV (com uaccess, sem o grupo plugdev) e o agente
// como serviço do usuário.
func OpenLogi() core.Module {
	return core.Module{
		ID:    "openlogi",
		Grupo: core.GrupoAplicativos,
		Title: "OpenLogi (Logitech)",
		Desc:  "Instala o OpenLogi (.deb da última release, SHA-256 conferido), com a regra UDEV e o agente iniciando junto da sessão, e remove o Solaar",
		Run: func(c *core.Ctx) error {
			if err := openlogi.RemoverSolaar(c, func(pkgs ...string) error { return removerSolaar(c, pkgs...) }, "solaar"); err != nil {
				return err
			}
			return openlogi.InstalarPacote(c, ".deb", func(deb string) error { return c.Pacotes.Instalar(c, nil, deb) })
		},
	}
}

// removerSolaar remove o pacote do Solaar e a PPA solaar-unifying/stable,
// de onde versões anteriores do post-install o instalavam.
func removerSolaar(c *core.Ctx, pkgs ...string) error {
	if err := pacotes.AptGet(c, append([]string{"remove", "--purge", "-y"}, pkgs...)...); err != nil {
		return err
	}
	ppa, _ := c.Glob("/etc/apt/sources.list.d/solaar-unifying-ubuntu-stable-*")
	if len(ppa) == 0 {
		return nil
	}
	if c.Exists("add-apt-repository") {
		return c.Run("add-apt-repository", "-y", "--remove", "ppa:solaar-unifying/stable")
	}
	for _, f := range ppa {
		if err := c.Remove(f); err != nil {
			return err
		}
	}
	return nil
}

// RemoverLibreoffice remove o LibreOffice nativo.
func RemoverLibreoffice() core.Module {
	return core.Module{
		ID:    "remover_libreoffice",
		Grupo: core.GrupoAplicativos,
		Title: "Remover LibreOffice nativo",
		Desc:  "Remove o LibreOffice do sistema (será substituído pela versão Flatpak)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Removendo LibreOffice pré-instalado...")
			if err := pacotes.AptGet(c, "remove", "--purge", "-y", "libreoffice*"); err != nil {
				return err
			}
			c.Log.Successf("LibreOffice nativo removido.")
			return nil
		},
	}
}

// Flatpaks cadastra o Flathub, a loja de apps e instala a lista de apps. No
// Kubuntu (kde), a loja é o Discover, que só precisa do backend do Flatpak.
func Flatpaks(kde bool) core.Module {
	return core.Module{
		ID:    "flatpaks",
		Grupo: core.GrupoAplicativos,
		Title: "Flatpaks",
		Desc:  "Flathub, a loja de apps com suporte a Flatpak (GNOME Software; no Kubuntu, o Discover) e a lista de aplicativos (Postman, Sonora, Obsidian, etc.)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Configurando Flatpak e instalando apps...")
			loja := []string{"gnome-software", "gnome-software-plugin-flatpak", "gnome-software-plugin-snap"}
			if kde {
				loja = []string{"plasma-discover-backend-flatpak"}
			}
			if err := step(
				func() error { return c.Pacotes.Instalar(c, nil, append([]string{"flatpak"}, loja...)...) },
				func() error { return flatpak.Flathub(c) }, func() error { return flatpak.Instalar(c, config.Flatpaks...) },
				func() error { return flatpak.InstalarRefs(c, config.FlatpaksRef...) },
				func() error { flatpak.RichPresence(c); return nil }); err != nil {
				return err
			}
			c.Log.Successf("Aplicativos Flatpak instalados.")
			return nil
		},
	}
}

// Bitwarden instala o Bitwarden desktop.
func Bitwarden() core.Module {
	return core.Module{
		ID:    "bitwarden",
		Grupo: core.GrupoAplicativos,
		Title: "Bitwarden",
		Desc:  "Instala o Bitwarden desktop (necessário para integração nativa com o navegador)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando Bitwarden nativo (integração com navegador)...")
			pkg := c.Temp("bitwarden.deb")
			err := step(
				func() error {
					return c.Download("https://vault.bitwarden.com/download/?app=desktop&platform=linux&variant=deb", pkg)
				},
				func() error { return c.Pacotes.Instalar(c, nil, pkg) },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("Bitwarden instalado nativamente.")
			return nil
		},
	}
}

// Chrome instala o Google Chrome.
func Chrome() core.Module {
	return core.Module{
		ID:    "chrome",
		Grupo: core.GrupoAplicativos,
		Title: "Google Chrome",
		Desc:  "Instala o Google Chrome pelo .deb oficial, que configura o repositório assinado do Google para as atualizações",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Google Chrome...")
			// O .deb do Chrome não é assinado individualmente, mas ao ser
			// instalado ele configura o repositório assinado do Google, por onde
			// vêm as atualizações.
			deb := c.Temp("chrome.deb")
			err := step(
				func() error {
					return c.Download("https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb", deb)
				},
				func() error { return c.Pacotes.Instalar(c, nil, deb) },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("Google Chrome instalado.")
			return nil
		},
	}
}
