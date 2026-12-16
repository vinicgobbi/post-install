// Package solaar configura o Solaar (receptores Logitech): o início com a
// sessão, a regra UDEV embutida e a instalação pelo Flatpak.
package solaar

import (
	_ "embed"
	"path/filepath"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Configurar põe o Solaar para iniciar com a sessão e instala a regra
// UDEV embutida se nenhum pacote a trouxe.
func Configurar(c *core.Ctx) error {
	if err := c.AsUser(scriptAutostart); err != nil {
		c.Log.Warnf("Não foi possível pôr o Solaar para iniciar com a sessão: %v", err)
	}

	// Os pacotes (PPA no Ubuntu, solaar-udev no Fedora) já trazem a regra em
	// /usr/lib/udev/rules.d; só o Flatpak (que não instala nada fora do
	// sandbox) precisa dela aqui.
	if regraInstalada(c) {
		c.Log.Infof("Regra UDEV do Solaar já instalada pelo pacote.")
		return nil
	}
	c.Log.Infof("Configurando regras UDEV para o Solaar (regra do Solaar %s)...", Tag)
	err := step(
		func() error { return c.WriteFile(RegraDestino, Regra, 0o644) },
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

// scriptAutostart põe o Solaar (pacote, ou Flatpak como alternativa)
// para iniciar com a sessão só no ícone da bandeja ("-w hide"), sem abrir a
// janela.
const scriptAutostart = `mkdir -p "$HOME/.config/autostart"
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

const RegraNome = "42-logitech-unify-permissions.rules"

var RegraDestino = "/etc/udev/rules.d/" + RegraNome

// Tag é a versão do Solaar de onde veio a regra embutida abaixo
// (rules.d-uinput/42-logitech-unify-permissions.rules). Ela vem no binário
// em vez de baixada: regras UDEV rodam como root (podem ter RUN+=), então não
// convém buscá-las de uma branch que muda. O workflow pins.yml atualiza as
// duas coisas juntas quando sai versão nova.
const Tag = "1.1.20"

//go:embed 42-logitech-unify-permissions.rules
var Regra string

// regraInstalada diz se algum pacote já instalou a regra do Solaar.
func regraInstalada(c *core.Ctx) bool {
	for _, dir := range []string{"/usr/lib/udev/rules.d", "/lib/udev/rules.d"} {
		if c.FileExists(filepath.Join(dir, RegraNome)) {
			return true
		}
	}
	return false
}

// InstalarFlatpak instala o Solaar pelo Flathub; flathub é o cadastro do
// Flathub da distribuição.
func InstalarFlatpak(c *core.Ctx, flathub func(*core.Ctx) error) error {
	if err := step(func() error { return flathub(c) }, func() error { return flatpak.Instalar(c, "io.github.pwr_solaar.solaar") }); err != nil {
		return err
	}
	c.Log.Successf("Solaar instalado via Flatpak.")
	return nil
}

// step encadeia passos, parando no primeiro erro (como o "set -e" do bash).
func step(fns ...func() error) error {
	for _, fn := range fns {
		if err := fn(); err != nil {
			return err
		}
	}
	return nil
}
