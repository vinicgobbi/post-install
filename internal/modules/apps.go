package modules

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
)

var solaar = Module{
	ID:    "solaar",
	Grupo: GrupoAplicativos,
	Title: "Solaar (Logitech)",
	Desc:  "Instala o Solaar (PPA solaar-unifying/stable, com fallback para Flatpak), as regras UDEV do receptor Logitech Unifying e o início junto da sessão, só na bandeja",
	Run: func(c *Ctx) error {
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
		return configurarSolaar(c)
	},
	// O pacote do Arch já traz a regra UDEV (com uaccess, sem o grupo
	// plugdev); o Flatpak segue como alternativa.
	Arch: &Variante{
		Desc: "Instala o Solaar e a regra UDEV do receptor Logitech Unifying pelo pacote dos repositórios oficiais (com fallback para Flatpak) e o início junto da sessão, só na bandeja",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando o Solaar pelos repositórios oficiais...")
			if err := install(c, "solaar"); err != nil {
				c.Log.Warnf("Falha ao instalar o Solaar pelos repositórios (%v); instalando via Flatpak.", err)
				if err := instalarSolaarFlatpak(c); err != nil {
					return err
				}
			} else {
				c.Log.Successf("Solaar instalado pelos repositórios oficiais.")
			}
			return configurarSolaar(c)
		},
	},
	// No Fedora o solaar-udev traz a regra (com TAG+="uaccess", sem o grupo
	// plugdev, que o Fedora não usa); o Flatpak segue como alternativa.
	Fedora: &Variante{
		Desc: "Instala o Solaar e a regra UDEV do receptor Logitech Unifying pelos pacotes do Fedora (com fallback para Flatpak) e o início junto da sessão, só na bandeja",
		Run: func(c *Ctx) error {
			if err := instalarSolaarFedora(c); err != nil {
				return err
			}
			return configurarSolaar(c)
		},
	},
	// O Flatpak não instala a regra UDEV: ela vai para o /etc do host, que é
	// gravável no Silverblue.
	Silverblue: &Variante{
		Desc: "Instala o Solaar pelo Flatpak, a regra UDEV do receptor Logitech Unifying e o início junto da sessão, só na bandeja",
		Run: func(c *Ctx) error {
			if err := instalarSolaarFlatpak(c); err != nil {
				return err
			}
			return configurarSolaar(c)
		},
	},
}

// configurarSolaar põe o Solaar para iniciar com a sessão e instala a regra
// UDEV embutida se nenhum pacote a trouxe.
func configurarSolaar(c *Ctx) error {
	if err := c.AsUser(scriptAutostartSolaar); err != nil {
		c.Log.Warnf("Não foi possível pôr o Solaar para iniciar com a sessão: %v", err)
	}

	// Os pacotes (PPA no Ubuntu, solaar-udev no Fedora) já trazem a regra em
	// /usr/lib/udev/rules.d; só o Flatpak (que não instala nada fora do
	// sandbox) precisa dela aqui.
	if regraSolaarInstalada(c) {
		c.Log.Infof("Regra UDEV do Solaar já instalada pelo pacote.")
		return nil
	}
	c.Log.Infof("Configurando regras UDEV para o Solaar (regra do Solaar %s)...", solaarTag)
	err := step(
		func() error { return c.WriteFile(regraSolaarDestino, regraSolaar, 0o644) },
		func() error { return c.Run("udevadm", "control", "--reload-rules") },
		func() error { return c.Run("udevadm", "trigger", "--subsystem-match=usb") },
		func() error { return c.Run("udevadm", "trigger", "--subsystem-match=hidraw") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Regras UDEV do Solaar configuradas.")
	return nil
}

func instalarSolaarFedora(c *Ctx) error {
	c.Log.Infof("Instalando o Solaar pelos pacotes do Fedora...")
	err := install(c, "solaar", "solaar-udev")
	if err == nil {
		c.Log.Successf("Solaar instalado pelos pacotes do Fedora.")
		return nil
	}
	c.Log.Warnf("Falha ao instalar o Solaar pelos pacotes do Fedora (%v); instalando via Flatpak.", err)
	return instalarSolaarFlatpak(c)
}

// scriptAutostartSolaar põe o Solaar (pacote, ou Flatpak como alternativa)
// para iniciar com a sessão só no ícone da bandeja ("-w hide"), sem abrir a
// janela.
const scriptAutostartSolaar = `mkdir -p "$HOME/.config/autostart"
for desktop in /usr/share/applications/solaar.desktop \
    /var/lib/flatpak/exports/share/applications/io.github.pwr_solaar.solaar.desktop; do
    if [ -f "$desktop" ]; then
        destino="$HOME/.config/autostart/$(basename "$desktop")"
        cp "$desktop" "$destino"
        sed -i -E '/^Exec=/{/ -w hide$/! s/$/ -w hide/}' "$destino"
        break
    fi
done
`

const regraSolaarNome = "42-logitech-unify-permissions.rules"

var regraSolaarDestino = "/etc/udev/rules.d/" + regraSolaarNome

// solaarTag é a versão do Solaar de onde veio a regra embutida abaixo
// (rules.d-uinput/42-logitech-unify-permissions.rules). Ela vem no binário
// em vez de baixada: regras UDEV rodam como root (podem ter RUN+=), então não
// convém buscá-las de uma branch que muda. O workflow pins.yml atualiza as
// duas coisas juntas quando sai versão nova.
const solaarTag = "1.1.20"

//go:embed 42-logitech-unify-permissions.rules
var regraSolaar string

// regraSolaarInstalada diz se algum pacote já instalou a regra do Solaar.
func regraSolaarInstalada(c *Ctx) bool {
	for _, dir := range []string{"/usr/lib/udev/rules.d", "/lib/udev/rules.d"} {
		if c.FileExists(filepath.Join(dir, regraSolaarNome)) {
			return true
		}
	}
	return false
}

func instalarSolaar(c *Ctx) error {
	c.Log.Infof("Instalando Solaar pela PPA solaar-unifying/stable (sempre atualizada)...")
	err := step(
		func() error {
			if c.Exists("add-apt-repository") {
				return nil
			}
			return install(c, "software-properties-common")
		},
		func() error { return c.Run("add-apt-repository", "-y", "ppa:solaar-unifying/stable") },
		func() error { return c.Run("apt", "update") },
		func() error { return install(c, "solaar") },
	)
	if err == nil {
		c.Log.Successf("Solaar instalado via PPA solaar-unifying/stable.")
		return nil
	}

	c.Log.Warnf("Falha ao instalar o Solaar pela PPA (%v); instalando via Flatpak.", err)
	return instalarSolaarFlatpak(c)
}

func instalarSolaarFlatpak(c *Ctx) error {
	if err := step(func() error { return garantirFlathub(c) }, func() error { return flatpak.Instalar(c, "io.github.pwr_solaar.solaar") }); err != nil {
		return err
	}
	c.Log.Successf("Solaar instalado via Flatpak.")
	return nil
}

var removerLibreoffice = Module{
	ID:    "remover_libreoffice",
	Grupo: GrupoAplicativos,
	Title: "Remover LibreOffice nativo",
	Desc:  "Remove o LibreOffice do sistema (será substituído pela versão Flatpak)",
	Run: func(c *Ctx) error {
		c.Log.Infof("Removendo LibreOffice pré-instalado...")
		if err := c.Run("apt", "remove", "--purge", "-y", "libreoffice*"); err != nil {
			return err
		}
		c.Log.Successf("LibreOffice nativo removido.")
		return nil
	},
	// O CachyOS não traz o LibreOffice; remove só se houver algum pacote.
	Arch: &Variante{
		Run: func(c *Ctx) error {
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
	},
	// O Workstation traz o LibreOffice em RPM. "dnf remove" de um padrão sem
	// nada instalado não é garantido como sucesso, então confere antes.
	Fedora: &Variante{
		Run: func(c *Ctx) error {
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
	},
}

var flatpaks = Module{
	ID:    "flatpaks",
	Grupo: GrupoAplicativos,
	Title: "Flatpaks",
	Desc:  "Flathub, a loja de apps com suporte a Flatpak (GNOME Software; no Kubuntu, o Discover) e a lista de aplicativos (Postman, Spotify, Obsidian, etc.)",
	Run: func(c *Ctx) error {
		c.Log.Infof("Configurando Flatpak e instalando apps...")
		// No Kubuntu, a loja é o Discover, que só precisa do backend do
		// Flatpak.
		loja := []string{"gnome-software", "gnome-software-plugin-flatpak", "gnome-software-plugin-snap"}
		if ehKDE(c) {
			loja = []string{"plasma-discover-backend-flatpak"}
		}
		if err := step(
			func() error { return install(c, append([]string{"flatpak"}, loja...)...) },
			func() error { return flatpak.Flathub(c) }, func() error { return flatpak.Instalar(c, config.Flatpaks...) }); err != nil {
			return err
		}
		c.Log.Successf("Aplicativos Flatpak instalados.")
		return nil
	},
	// No KDE, o Discover já mostra os Flatpaks; no GNOME do Arch, o GNOME
	// Software também.
	Arch: &Variante{
		Desc: "Flathub e a lista de aplicativos (Postman, Spotify, Obsidian, etc.)",
		Run:  instalarFlatpaksFlathub,
	},
	// O Workstation já traz o Flatpak e o GNOME Software com suporte a ele.
	Fedora: &Variante{
		Desc: "Flathub (ativado e sem filtro) e a lista de aplicativos (Postman, Spotify, Obsidian, etc.)",
		Run: func(c *Ctx) error {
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
	},
	// Como no Workstation: o Flatpak e o GNOME Software já vêm na imagem.
	Silverblue: &Variante{},
	// O Mint já traz o Flatpak e o Flathub, e a loja dele (mintinstall) já
	// mostra os Flatpaks. O plugin snap do GNOME Software puxaria o snapd,
	// que o Mint bloqueia (/etc/apt/preferences.d/nosnap.pref).
	// Sem o Gradia: no Cinnamon, a captura é do Flameshot (atalhos_gnome).
	Mint: &Variante{
		Desc: "Flathub e a lista de aplicativos (Postman, Spotify, Obsidian, etc.), sem o Gradia",
		Run: func(c *Ctx) error {
			return instalarListaFlathub(c, slices.DeleteFunc(slices.Clone(config.Flatpaks), func(a string) bool { return a == gnome.Gradia }))
		},
	},
}

// instalarFlatpaksFlathub garante o Flatpak e o Flathub e instala a lista,
// sem mexer na loja de apps da distribuição.
func instalarFlatpaksFlathub(c *Ctx) error { return instalarListaFlathub(c, config.Flatpaks) }

func instalarListaFlathub(c *Ctx, apps []string) error {
	c.Log.Infof("Configurando Flatpak e instalando apps...")
	if err := step(
		func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
		func() error { return flatpak.Flathub(c) },
		func() error { return flatpak.Instalar(c, apps...) },
	); err != nil {
		return err
	}
	c.Log.Successf("Aplicativos Flatpak instalados.")
	return nil
}

var flatpaksJogos = Module{
	ID:    "flatpaks_jogos",
	Grupo: GrupoAplicativos,
	Title: "Flatpaks de jogos",
	Desc:  "Steam, Heroic Games Launcher, ProtonPlus e PrismLauncher",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando Flatpaks de jogos...")
		if err := step(
			func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
			func() error { return flatpak.Flathub(c) },
			func() error { return flatpak.Instalar(c, config.FlatpaksJogos...) },
		); err != nil {
			return err
		}
		c.Log.Successf("Flatpaks de jogos instalados.")
		return nil
	},
	Arch: &Variante{},
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando Flatpaks de jogos...")
			if err := step(
				func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
				func() error { return flatpak.FlathubCompleto(c) },
				func() error { return flatpak.Instalar(c, config.FlatpaksJogos...) },
			); err != nil {
				return err
			}
			c.Log.Successf("Flatpaks de jogos instalados.")
			return nil
		},
	},
	Silverblue: &Variante{},
}

var appimages = Module{
	ID:    "appimages",
	Grupo: GrupoAplicativos,
	Title: "AppImages",
	Desc:  "ArtCraft Launcher, da última release no GitHub (SHA-256 conferido), em ~/Applications e com atalho no menu de apps",
	// O FUSE 2 que os AppImages usam vem com as ferramentas de terminal.
	Deps: []string{"ferramentas"},
	Run: func(c *Ctx) error {
		for _, app := range config.AppImages {
			if err := instalarAppImage(c, app); err != nil {
				return err
			}
		}
		c.Log.Successf("AppImages instalados.")
		return nil
	},
	Arch:   &Variante{},
	Fedora: &Variante{},
	// No Silverblue as ferramentas ficam na box: o FUSE 2 entra pelas
	// camadas, e os AppImages rodam no host.
	Silverblue: &Variante{Deps: []string{}, Camadas: []string{"fuse-libs"}},
}

// scriptAppImage instala um AppImage baixado (%[1]s) como
// ~/Applications/<ID>.AppImage (%[2]s) e cria o atalho do menu a partir do
// .desktop e do ícone de dentro dele. O --appimage-extract não precisa do
// FUSE.
const scriptAppImage = `set -e
dir="$HOME/Applications"
app="$dir/%[2]s.AppImage"
mkdir -p "$dir" "$HOME/.local/share/applications" "$HOME/.local/share/icons"
install -m 0755 %[1]s "$app"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
"$app" --appimage-extract >/dev/null
desk=$(ls squashfs-root/*.desktop 2>/dev/null | head -n 1)
if [ -z "$desk" ]; then
  echo "O AppImage não traz um .desktop: atalho não criado."
  exit 0
fi
icone="$HOME/.local/share/icons/%[2]s.png"
if head -c 256 squashfs-root/.DirIcon 2>/dev/null | grep -q '<svg'; then
  icone="$HOME/.local/share/icons/%[2]s.svg"
fi
cp -L squashfs-root/.DirIcon "$icone" 2>/dev/null || icone=%[2]s
sed -e "s|^Exec=[^ ]*|Exec=$app|" -e "s|^Icon=.*|Icon=$icone|" -e '/^TryExec=/d' \
  "$desk" > "$HOME/.local/share/applications/%[2]s.desktop"
update-desktop-database "$HOME/.local/share/applications" 2>/dev/null || true
`

// instalarAppImage baixa o AppImage da última release do app, conferindo o
// SHA-256 publicado pelo GitHub, e o instala para o usuário.
func instalarAppImage(c *Ctx, app config.AppImage) error {
	c.Log.Infof("Instalando o %s (última release de %s)...", app.Nome, app.Repo)
	a, err := release.UltimoAsset(c, app.Repo, func(n string) bool {
		return strings.HasPrefix(n, app.ID+"-") && strings.HasSuffix(n, app.Sufixo)
	})
	if err != nil {
		return err
	}
	dest := c.Temp(a.Name)
	if err := release.Baixar(c, a, dest); err != nil {
		return err
	}
	// O arquivo baixado é do root; o usuário o copia para a pasta dele.
	if err := c.AsUser(fmt.Sprintf(scriptAppImage, shQuote(dest), app.ID)); err != nil {
		return err
	}
	c.Log.Successf("%s instalado em ~/Applications/%s.AppImage.", app.Nome, app.ID)
	return nil
}

var bitwarden = Module{
	ID:    "bitwarden",
	Grupo: GrupoAplicativos,
	Title: "Bitwarden",
	Desc:  "Instala o Bitwarden desktop (necessário para integração nativa com o navegador)",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando Bitwarden nativo (integração com navegador)...")
		pkg := c.Temp("bitwarden.deb")
		err := step(
			func() error {
				return c.Download("https://vault.bitwarden.com/download/?app=desktop&platform=linux&variant=deb", pkg)
			},
			func() error { return install(c, pkg) },
		)
		if err != nil {
			return err
		}
		c.Log.Successf("Bitwarden instalado nativamente.")
		return nil
	},
	Arch: &Variante{
		Desc: "Instala o Bitwarden desktop pelo pacote dos repositórios oficiais (necessário para integração nativa com o navegador)",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando Bitwarden nativo (integração com navegador)...")
			if err := install(c, "bitwarden"); err != nil {
				return err
			}
			c.Log.Successf("Bitwarden instalado nativamente.")
			return nil
		},
	},
	// O .rpm oficial (instala em /opt/Bitwarden), como o .deb no Ubuntu.
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando Bitwarden nativo (integração com navegador)...")
			pkg := c.Temp("bitwarden.rpm")
			err := step(
				func() error {
					return c.Download("https://vault.bitwarden.com/download/?app=desktop&platform=linux&variant=rpm", pkg)
				},
				func() error { return install(c, pkg) },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("Bitwarden instalado nativamente.")
			return nil
		},
	},
	Silverblue: &Variante{
		Desc: "Instala o Bitwarden desktop pelo Flatpak (no Silverblue não há pacote nativo; a integração com o navegador pode não funcionar no Flatpak)",
		Run:  func(c *Ctx) error { return silverblue.InstalarFlatpaks(c, "Bitwarden", "com.bitwarden.desktop") },
	},
}

var chrome = Module{
	ID:    "chrome",
	Grupo: GrupoAplicativos,
	Title: "Google Chrome",
	Desc:  "Instala o Google Chrome pelo .deb oficial, que configura o repositório assinado do Google para as atualizações",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando o Google Chrome...")
		// O .deb do Chrome não é assinado individualmente, mas ao ser
		// instalado ele configura o repositório assinado do Google, por onde
		// vêm as atualizações.
		deb := c.Temp("chrome.deb")
		err := step(
			func() error {
				return c.Download("https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb", deb)
			},
			func() error { return install(c, deb) },
		)
		if err != nil {
			return err
		}
		c.Log.Successf("Google Chrome instalado.")
		return nil
	},
	// O Chrome não está nos repositórios do Arch: vem do AUR (pacote
	// google-chrome, que baixa o .deb oficial e confere o checksum).
	Arch: &Variante{
		Desc: "Instala o Google Chrome pelo AUR (google-chrome, com o paru)",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando o Google Chrome pelo AUR...")
			if err := instalarAUR(c, "google-chrome"); err != nil {
				return err
			}
			c.Log.Successf("Google Chrome instalado.")
			return nil
		},
	},
	Fedora: &Variante{
		Desc: "Instala o Google Chrome pelo repositório RPM do Google, com a chave conferida pelo fingerprint",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando o Google Chrome...")
			if err := step(
				func() error { return configurarRepoChrome(c) },
				func() error { return install(c, "google-chrome-stable") },
			); err != nil {
				return err
			}
			c.Log.Successf("Google Chrome instalado.")
			return nil
		},
	},
	Silverblue: &Variante{
		Desc: "Instala o Google Chrome pelo Flatpak (com.google.Chrome, do Flathub)",
		Run:  func(c *Ctx) error { return silverblue.InstalarFlatpaks(c, "Google Chrome", "com.google.Chrome") },
	},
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
func configurarRepoChrome(c *Ctx) error {
	chave, err := repo.InstalarChaveRPM(c, "https://dl.google.com/linux/linux_signing_key.pub", "google-linux-signing-key.asc", repo.FprGoogle)
	if err != nil {
		return err
	}
	return repo.RepoRPM(c, repoChrome, "Google Chrome", "https://dl.google.com/linux/chrome/rpm/stable/x86_64", chave)
}
