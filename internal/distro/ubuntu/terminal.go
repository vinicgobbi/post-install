package ubuntu

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
)

// pacotesFerramentas devolve os utilitários de terminal. O FUSE 2 é para AppImages:
// no Ubuntu 24.04+ o pacote ganhou o sufixo "t64" (transição do time_t de 64
// bits).
func pacotesFerramentas(c *core.Ctx) []string {
	fuse := "libfuse2t64"
	if !c.Probe("apt-cache", "show", fuse) {
		fuse = "libfuse2"
	}
	return []string{"gh", "nmap", "pipx", "ffmpeg", "bashtop", fuse}
}

// configurarRepoGitHubCLI segue https://github.com/cli/cli/blob/trunk/docs/install_linux.md:
// o "gh" dos repositórios do Ubuntu fica bem atrás das releases.
func configurarRepoGitHubCLI(c *core.Ctx) error {
	return step(
		func() error {
			return repo.InstalarChaveAPT(c, "https://cli.github.com/packages/githubcli-archive-keyring.gpg",
				"/etc/apt/keyrings/githubcli-archive-keyring.gpg", repo.FprGitHubCLI, repo.FprGitHubCLIOld)
		},
		func() error {
			return c.WriteFile("/etc/apt/sources.list.d/github-cli.list",
				"deb [arch="+c.Sys.Arch+" signed-by=/etc/apt/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main\n", 0o644)
		},
		func() error { return pacotes.AtualizarListas(c) },
	)
}

// Ferramentas instala as ferramentas de terminal.
func Ferramentas() core.Module {
	return core.Module{
		ID:    "ferramentas",
		Grupo: core.GrupoTerminal,
		Title: "Ferramentas de terminal",
		Desc:  "git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI), nmap, pipx, ffmpeg, bashtop e FUSE 2 para AppImages",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando ferramentas de terminal...")
			err := step(
				func() error { return c.Pacotes.Instalar(c, nil, "git", "curl", "jq", "bat") },
				func() error { return configurarRepoGitHubCLI(c) },
			)
			if err != nil {
				return err
			}
			terminal.InstalarFerramentas(c, "gh, gt, nmap, pipx, ffmpeg, bashtop, FUSE 2", pacotesFerramentas)
			terminal.InstalarGiteaCLIOuAvisar(c)

			// No Ubuntu o "bat" instala o binário como "batcat" por conflito de
			// nome; cria um link para "bat" funcionar em todo lugar.
			if !c.Exists("bat") {
				if batcat, err := c.LookPath("batcat"); err == nil {
					if err := c.Symlink(batcat, "/usr/local/bin/bat"); err != nil {
						return err
					}
				}
			}
			c.Log.Successf("Ferramentas de terminal instaladas.")
			return nil
		},
	}
}
