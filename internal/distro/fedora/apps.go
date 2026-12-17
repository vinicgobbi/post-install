package fedora

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/solaar"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

func instalarSolaar(c *core.Ctx) error {
	c.Log.Infof("Instalando o Solaar pelos pacotes do Fedora...")
	err := c.Pacotes.Instalar(c, nil, "solaar", "solaar-udev")
	if err == nil {
		c.Log.Successf("Solaar instalado pelos pacotes do Fedora.")
		return nil
	}
	c.Log.Warnf("Falha ao instalar o Solaar pelos pacotes do Fedora (%v); instalando via Flatpak.", err)
	return solaar.InstalarFlatpak(c, flatpak.FlathubCompleto)
}

// repoChrome é o id do repositório do Chrome gravado aqui. O Fedora traz um
// "google-chrome" próprio (desativado, em /usr/share/dnf5/repos.d, pelo
// fedora-workstation-repositories); um id diferente evita depender dele e
// conflitar com ele. O /etc/default/google-chrome desse mesmo pacote impede
// que o RPM do Chrome crie um terceiro repositório.
const repoChrome = "google-chrome-post-install"

// configurarRepoChrome: diferente do .rpm baixado solto (que o dnf instala
// sem conferir a assinatura, localpkg_gpgcheck=False), pelo repositório
// cada pacote é conferido contra a chave do Google.
func configurarRepoChrome(c *core.Ctx) error {
	chave, err := repo.InstalarChaveRPM(c, "https://dl.google.com/linux/linux_signing_key.pub", "google-linux-signing-key.asc", repo.FprGoogle)
	if err != nil {
		return err
	}
	return repo.RepoRPM(c, repoChrome, "Google Chrome", "https://dl.google.com/linux/chrome/rpm/stable/x86_64", chave)
}

// Solaar instala e configura o Solaar.
//
// No Fedora o solaar-udev traz a regra (com TAG+="uaccess", sem o grupo
// plugdev, que o Fedora não usa); o Flatpak segue como alternativa.
func Solaar() core.Module {
	return core.Module{
		ID:    "solaar",
		Grupo: core.GrupoAplicativos,
		Title: "Solaar (Logitech)",
		Desc:  "Instala o Solaar e a regra UDEV do receptor Logitech Unifying pelos pacotes do Fedora (com fallback para Flatpak) e o início junto da sessão, só na bandeja",
		Run: func(c *core.Ctx) error {
			if err := instalarSolaar(c); err != nil {
				return err
			}
			return solaar.Configurar(c)
		},
	}
}

// RemoverLibreoffice remove o LibreOffice nativo.
//
// O Workstation traz o LibreOffice em RPM. "dnf remove" de um padrão sem
// nada instalado não é garantido como sucesso, então confere antes.
func RemoverLibreoffice() core.Module {
	return core.Module{
		ID:    "remover_libreoffice",
		Grupo: core.GrupoAplicativos,
		Title: "Remover LibreOffice nativo",
		Desc:  "Remove o LibreOffice do sistema (será substituído pela versão Flatpak)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Removendo LibreOffice pré-instalado...")
			out, _ := c.Output("rpm", "-qa", "libreoffice*")
			if strings.TrimSpace(out) == "" {
				c.Log.Infof("LibreOffice nativo não está instalado.")
				return nil
			}
			if err := c.Run("dnf", "remove", "-y", "libreoffice*"); err != nil {
				return err
			}
			c.Log.Successf("LibreOffice nativo removido.")
			return nil
		},
	}
}

// Flatpaks cadastra o Flathub e instala a lista de apps.
//
// O Workstation já traz o Flatpak e o GNOME Software com suporte a ele.
func Flatpaks() core.Module {
	return core.Module{
		ID:    "flatpaks",
		Grupo: core.GrupoAplicativos,
		Title: "Flatpaks",
		Desc:  "Flathub (ativado e sem filtro) e a lista de aplicativos (Postman, Spotify, Obsidian, etc.)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Configurando Flatpak e instalando apps...")
			if err := step(
				func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
				func() error { return flatpak.FlathubCompleto(c) },
				func() error { return flatpak.Instalar(c, config.Flatpaks...) },
			); err != nil {
				return err
			}
			c.Log.Successf("Aplicativos Flatpak instalados.")
			return nil
		},
	}
}

// Bitwarden instala o Bitwarden desktop.
//
// O .rpm oficial (instala em /opt/Bitwarden), como o .deb no Ubuntu.
func Bitwarden() core.Module {
	return core.Module{
		ID:    "bitwarden",
		Grupo: core.GrupoAplicativos,
		Title: "Bitwarden",
		Desc:  "Instala o Bitwarden desktop (necessário para integração nativa com o navegador)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando Bitwarden nativo (integração com navegador)...")
			pkg := c.Temp("bitwarden.rpm")
			err := step(
				func() error {
					return c.Download("https://vault.bitwarden.com/download/?app=desktop&platform=linux&variant=rpm", pkg)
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
		Desc:  "Instala o Google Chrome pelo repositório RPM do Google, com a chave conferida pelo fingerprint",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Google Chrome...")
			if err := step(
				func() error { return configurarRepoChrome(c) },
				func() error { return c.Pacotes.Instalar(c, nil, "google-chrome-stable") },
			); err != nil {
				return err
			}
			c.Log.Successf("Google Chrome instalado.")
			return nil
		},
	}
}
