package dev

import "github.com/vinicgobbi/post-install/internal/core"

// ConfigurarGit grava a identidade do usuário alvo, se foi informada, e põe o
// Git Credential Manager como credential helper dele. A identidade vem antes:
// ela não depende do GCM, e uma falha dele não a perde.
func ConfigurarGit(c *core.Ctx) error {
	return step(
		func() error { return gravarIdentidadeGit(c) },
		func() error {
			return c.AsUser(`git-credential-manager configure && git config --global credential.credentialStore secretservice`)
		},
		func() error {
			c.Log.Successf("Git Credential Manager instalado e configurado para %s.", c.User)
			return nil
		},
	)
}

// gravarIdentidadeGit grava o nome e o e-mail dos commits na configuração
// global do Git do usuário alvo (nada, se não foram informados). A box do
// Silverblue tem home própria: nela, a identidade vai também para o host.
func gravarIdentidadeGit(c *core.Ctx) error {
	if c.IdentidadeGit.Vazia() {
		return nil
	}
	script := "git config --global user.name " + shQuote(c.IdentidadeGit.Nome) +
		" && git config --global user.email " + shQuote(c.IdentidadeGit.Email)
	if err := c.AsUser(script); err != nil {
		return err
	}
	if host := c.NoHost(); host != c {
		if !host.Exists("git") {
			c.Log.Infof("O Git não está instalado no host: a identidade foi gravada só na box.")
		} else if err := host.AsUser(script); err != nil {
			return err
		}
	}
	c.Log.Successf("Identidade do Git de %s: %s.", c.User, c.IdentidadeGit)
	return nil
}
