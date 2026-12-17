package dev

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/core"
)

// gcmDir é onde o .tar.gz do GCM é extraído: o mesmo layout do .deb
// (/usr/local/share/gcm-core, com o link em /usr/local/bin), em vez do
// "tar -C /usr/local/bin" das instruções, que espalharia as bibliotecas .so
// e o NOTICE no /usr/local/bin.
const gcmDir = "/usr/local/share/gcm-core"

// InstalarGCMTarball: não há RPM do GCM; a release publica o .tar.gz.
func InstalarGCMTarball(c *core.Ctx) error {
	c.Log.Infof("Instalando o Git Credential Manager...")
	asset, err := release.UltimoAsset(c, "git-ecosystem/git-credential-manager", gcmTarGz)
	if err != nil {
		return err
	}
	tgz := c.Temp("gcm.tar.gz")
	err = step(
		func() error { return release.Baixar(c, asset, tgz) },
		func() error { return c.Pacotes.Instalar(c, nil, "git") },
		func() error { return c.RemoveAll(gcmDir) },
		func() error { return c.MkdirAll(gcmDir, 0o755) },
		// Como root, o tar manteria o dono gravado no arquivo (o da máquina
		// de build); --no-same-owner deixa tudo com o root, como no .deb.
		func() error { return c.Run("tar", "--no-same-owner", "-xzf", tgz, "-C", gcmDir) },
		func() error {
			return c.Symlink("../share/gcm-core/git-credential-manager", "/usr/local/bin/git-credential-manager")
		},
		func() error {
			return c.AsUser(`git-credential-manager configure && git config --global credential.credentialStore secretservice`)
		},
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Git Credential Manager instalado e configurado para %s.", c.User)
	return nil
}

// gcmTarGz: gcm-linux-x64-<versão>.tar.gz, sem o pacote de símbolos.
func gcmTarGz(name string) bool {
	return strings.HasPrefix(name, "gcm-linux-x64-") && strings.HasSuffix(name, ".tar.gz") && !strings.Contains(name, "symbols")
}
