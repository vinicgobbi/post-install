package ubuntu

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/solaar"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

func instalarSolaar(c *core.Ctx) error {
	c.Log.Infof("Instalando Solaar pela PPA solaar-unifying/stable (sempre atualizada)...")
	err := step(
		func() error {
			if c.Exists("add-apt-repository") {
				return nil
			}
			return c.Pacotes.Instalar(c, nil, "software-properties-common")
		},
		func() error { return c.Run("add-apt-repository", "-y", "ppa:solaar-unifying/stable") },
		func() error { return pacotes.AtualizarListas(c) },
		func() error { return c.Pacotes.Instalar(c, nil, "solaar") },
	)
	if err == nil {
		c.Log.Successf("Solaar instalado via PPA solaar-unifying/stable.")
		return nil
	}

	c.Log.Warnf("Falha ao instalar o Solaar pela PPA (%v); instalando via Flatpak.", err)
	return solaar.InstalarFlatpak(c, flatpak.Flathub)
}

// Solaar instala e configura o Solaar.
func Solaar() core.Module {
	return core.Module{
		ID:    "solaar",
		Grupo: core.GrupoAplicativos,
		Title: "Solaar (Logitech)",
		Desc:  "Instala o Solaar (PPA solaar-unifying/stable, com fallback para Flatpak), as regras UDEV do receptor Logitech Unifying e o início junto da sessão, só na bandeja",
		Run: func(c *core.Ctx) error {
			if err := instalarSolaar(c); err != nil {
				return err
			}

			if !c.Probe("getent", "group", "plugdev") {
				if err := c.Run("groupadd", "plugdev"); err != nil {
					return err
				}
			}
			if err := c.Run("usermod", "-aG", "plugdev", c.User); err != nil {
				return err
			}
			return solaar.Configurar(c)
		},
	}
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
		Desc:  "Flathub, a loja de apps com suporte a Flatpak (GNOME Software; no Kubuntu, o Discover) e a lista de aplicativos (Postman, Spotify, Obsidian, etc.)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Configurando Flatpak e instalando apps...")
			loja := []string{"gnome-software", "gnome-software-plugin-flatpak", "gnome-software-plugin-snap"}
			if kde {
				loja = []string{"plasma-discover-backend-flatpak"}
			}
			if err := step(
				func() error { return c.Pacotes.Instalar(c, nil, append([]string{"flatpak"}, loja...)...) },
				func() error { return flatpak.Flathub(c) }, func() error { return flatpak.Instalar(c, config.Flatpaks...) }); err != nil {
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
