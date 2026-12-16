package rede

import (
	"fmt"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// ConfigurarRepoTailscaleRPM grava o repositório RPM oficial, com a mesma
// chave do Ubuntu (conferida antes) e os metadados assinados.
func ConfigurarRepoTailscaleRPM(c *core.Ctx) error {
	chave, err := repo.InstalarChaveRPM(c, "https://pkgs.tailscale.com/stable/fedora/repo.gpg", "tailscale.gpg", repo.FprTailscale)
	if err != nil {
		return fmt.Errorf("repositório do Tailscale indisponível: %w", err)
	}
	return repo.RepoRPM(c, "tailscale", "Tailscale stable", "https://pkgs.tailscale.com/stable/fedora/$basearch", chave, "repo_gpgcheck=1")
}

// InstalarTailscale instala o pacote do Tailscale (pacote), ativa o daemon,
// instala o Trayscale pelo Flathub (flathub) e põe o usuário como operator.
func InstalarTailscale(c *core.Ctx, pacote, flathub func(*core.Ctx) error) error {
	c.Log.Infof("Instalando o Tailscale e o Trayscale...")
	err := step(
		func() error { return pacote(c) },
		func() error { return c.Run("systemctl", "enable", "--now", "tailscaled") },
		func() error { return flathub(c) },
		func() error { return flatpak.Instalar(c, "dev.deedles.Trayscale") },
		func() error { return c.Run("tailscale", "set", "--operator="+c.User) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Tailscale instalado e '%s' definido como operator.", c.User)
	return nil
}
