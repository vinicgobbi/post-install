// Package openlogi instala o OpenLogi (configuração de mouses e teclados
// Logitech pelo HID++, no lugar do Solaar) a partir das releases do GitHub e
// remove o Solaar, que disputaria o receptor com ele.
package openlogi

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Repo é o repositório do OpenLogi no GitHub.
const Repo = "AprilNEA/OpenLogi"

// AppID é o id do Flatpak do OpenLogi (o bundle da release, fora do Flathub).
const AppID = "org.openlogi.OpenLogi"

// Servico é o agente do OpenLogi, um serviço systemd do usuário que os
// pacotes trazem (.deb, .rpm e .pkg.tar.zst). Sem ele o app não vê os
// dispositivos.
const Servico = "openlogi-agent.service"

// RegraDestino é onde vai a regra UDEV no Flatpak (que não instala nada fora
// do sandbox). Os pacotes nativos já a trazem e recarregam o udev.
const RegraDestino = "/etc/udev/rules.d/70-openlogi.rules"

// solaarFlatpak é o id do Solaar no Flathub.
const solaarFlatpak = "io.github.pwr_solaar.solaar"

// regraSolaar é a regra UDEV que versões anteriores do post-install gravavam
// para o Solaar instalado pelo Flatpak.
const regraSolaar = "/etc/udev/rules.d/42-logitech-unify-permissions.rules"

// arquitetura devolve a arquitetura no nome dos assets (amd64 ou arm64).
func arquitetura(c *core.Ctx) string {
	if c.Sys != nil && c.Sys.Arch != "" {
		return c.Sys.Arch
	}
	return "amd64"
}

// asset diz se name é o pacote Linux da arquitetura arch com a extensão
// sufixo (ex.: openlogi-v0.9.0-linux-amd64.deb), sem a assinatura .minisig.
func asset(name, arch, sufixo string) bool {
	return strings.HasPrefix(name, "openlogi-") && strings.HasSuffix(name, "-linux-"+arch+sufixo)
}

// Baixar baixa o pacote com a extensão sufixo (.deb, .rpm, .pkg.tar.zst ou
// .flatpak) da última release, conferindo o SHA-256 publicado pelo GitHub, e
// devolve o caminho dele.
func Baixar(c *core.Ctx, sufixo string) (string, error) {
	arch := arquitetura(c)
	a, err := release.UltimoAsset(c, Repo, func(n string) bool { return asset(n, arch, sufixo) })
	if err != nil {
		return "", err
	}
	dest := c.Temp(a.Name)
	if err := release.Baixar(c, a, dest); err != nil {
		return "", err
	}
	return dest, nil
}

// InstalarPacote baixa o pacote nativo (sufixo .deb, .rpm ou .pkg.tar.zst),
// o instala com instalar e liga o agente para o usuário.
func InstalarPacote(c *core.Ctx, sufixo string, instalar func(arquivo string) error) error {
	c.Log.Infof("Instalando o OpenLogi (última release de %s)...", Repo)
	pkg, err := Baixar(c, sufixo)
	if err != nil {
		return err
	}
	if err := instalar(pkg); err != nil {
		return err
	}
	if err := c.AsUser(scriptAgente); err != nil {
		c.Log.Warnf("Não foi possível ligar o agente do OpenLogi (%s): %v", Servico, err)
	}
	c.Log.Successf("OpenLogi instalado, com o agente iniciando junto da sessão.")
	return nil
}

// scriptAgente liga o agente do OpenLogi para o usuário. Fora da sessão (sem
// o systemd do usuário rodando), o systemctl --user não conecta: aí o link
// que o "enable" criaria é feito à mão e o agente sobe no próximo login.
const scriptAgente = `if systemctl --user enable --now ` + Servico + ` 2>/dev/null; then
    exit 0
fi
dir="$HOME/.config/systemd/user/graphical-session.target.wants"
mkdir -p "$dir"
ln -sf /usr/lib/systemd/user/` + Servico + ` "$dir/` + Servico + `"
`

// InstalarFlatpak instala o bundle .flatpak da release e copia a regra UDEV
// de dentro dele para o /etc do host. flathub cadastra o Flathub, de onde vem
// o runtime. No Flatpak não há serviço do usuário: o próprio app sobe o
// agente.
func InstalarFlatpak(c *core.Ctx, flathub func(*core.Ctx) error) error {
	c.Log.Infof("Instalando o OpenLogi pelo bundle Flatpak (última release de %s)...", Repo)
	if err := flathub(c); err != nil {
		return err
	}
	bundle, err := Baixar(c, ".flatpak")
	if err != nil {
		return err
	}
	err = step(
		func() error {
			return c.Run("flatpak", "install", "-y", "--noninteractive", "--system", "--bundle", bundle)
		},
		func() error { return c.Shell(scriptRegraFlatpak) },
		func() error { return c.Run("udevadm", "control", "--reload-rules") },
		func() error { return c.Run("udevadm", "trigger", "--subsystem-match=hidraw") },
		func() error { return c.Run("udevadm", "trigger", "--subsystem-match=input") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("OpenLogi instalado via Flatpak, com a regra UDEV em %s.", RegraDestino)
	c.Log.Infof("Para o OpenLogi iniciar com a sessão, ative em Settings → General → Launch at login.")
	return nil
}

// scriptRegraFlatpak copia a regra UDEV que vem dentro do Flatpak
// (/app/share/openlogi/udev) para o /etc do host.
const scriptRegraFlatpak = `set -e
dir=$(flatpak info --system --show-location ` + AppID + `)
install -m 0644 "$dir/files/share/openlogi/udev/70-openlogi.rules" ` + RegraDestino + `
`

// RemoverSolaar tira o Solaar, que disputaria o receptor com o OpenLogi
// (cada receptor só aceita um programa por vez): os pacotes nativos pkgs que
// estiverem instalados (com remover), o Flatpak, a regra UDEV que o
// post-install gravava para o Flatpak e o início com a sessão.
func RemoverSolaar(c *core.Ctx, remover func(pkgs ...string) error, pkgs ...string) error {
	var instalados []string
	for _, p := range pkgs {
		if c.Pacotes.Instalado(c, p) {
			instalados = append(instalados, p)
		}
	}
	flatpak := c.Exists("flatpak") && c.Probe("flatpak", "info", solaarFlatpak)
	regra := c.FileExists(regraSolaar)
	if len(instalados) == 0 && !flatpak && !regra {
		return nil
	}
	c.Log.Infof("Removendo o Solaar, que disputaria o receptor Logitech com o OpenLogi...")
	err := step(
		func() error {
			if len(instalados) == 0 {
				return nil
			}
			return remover(instalados...)
		},
		func() error {
			if !flatpak {
				return nil
			}
			return c.Run("flatpak", "uninstall", "-y", "--noninteractive", solaarFlatpak)
		},
		func() error {
			if !regra {
				return nil
			}
			return c.Remove(regraSolaar)
		},
		func() error { return c.AsUser(scriptSemAutostartSolaar) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Solaar removido.")
	return nil
}

// scriptSemAutostartSolaar apaga o início do Solaar com a sessão, que
// versões anteriores do post-install criavam.
const scriptSemAutostartSolaar = `rm -f "$HOME/.config/autostart/solaar.desktop" \
    "$HOME/.config/autostart/` + solaarFlatpak + `.desktop"
`

// step encadeia passos, parando no primeiro erro (como o "set -e" do bash).
func step(fns ...func() error) error {
	for _, fn := range fns {
		if err := fn(); err != nil {
			return err
		}
	}
	return nil
}
