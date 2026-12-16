// Package flatpak cadastra o Flathub e instala apps dele.
package flatpak

import "github.com/vinicgobbi/post-install/internal/core"

// Flathub cadastra o Flathub, se ainda não estiver.
func Flathub(c *core.Ctx) error {
	return c.Run("flatpak", "remote-add", "--if-not-exists", "flathub", "https://flathub.org/repo/flathub.flatpakrepo")
}

// FlathubCompleto cadastra o Flathub e o deixa ativo e sem filtro: o Fedora
// pode trazê-lo já cadastrado, mas desativado ou filtrado (só alguns apps).
func FlathubCompleto(c *core.Ctx) error {
	return step(func() error { return Flathub(c) }, func() error {
		return c.Run("flatpak", "remote-modify", "--enable", "--no-filter", "flathub")
	})
}

// Instalar instala os apps do Flathub.
func Instalar(c *core.Ctx, apps ...string) error {
	if len(apps) == 0 {
		return nil
	}
	return c.Run("flatpak", append([]string{"install", "-y", "flathub"}, apps...)...)
}

// Garantir instala um app chamado por atalho (ex.: o Gradia, que substitui a
// captura nativa no Print) se ainda não estiver: ele precisa existir mesmo
// quando o módulo de Flatpaks não foi marcado. flathub cadastra o remote
// (Flathub ou FlathubCompleto, conforme a distribuição).
func Garantir(c *core.Ctx, app, nome string, flathub func(*core.Ctx) error) error {
	if c.Exists("flatpak") && c.Probe("flatpak", "info", app) {
		return nil
	}
	c.Log.Infof("%s não instalado: instalando via Flatpak para os atalhos...", nome)
	if !c.Exists("flatpak") {
		if err := c.Pacotes.Instalar(c, nil, "flatpak"); err != nil {
			return err
		}
	}
	return step(func() error { return flathub(c) }, func() error { return Instalar(c, app) })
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
