package fedora

import (
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
)

// pacotesFerramentas: no Fedora o bashtop não existe (entra o btop, o
// sucessor dele), o ffmpeg dos repositórios oficiais é o ffmpeg-free e o
// FUSE 2 é o fuse-libs.
var pacotesFerramentas = []string{"gh", "nmap", "pipx", "ffmpeg-free", "btop", "fuse-libs"}

// configurarRepoGitHubCLI segue a mesma página para o Fedora: o .repo
// oficial (cli.github.com/packages/rpm/gh-cli.repo), com a chave baixada e
// conferida antes, como no Ubuntu.
func configurarRepoGitHubCLI(c *core.Ctx) error {
	chave, err := repo.InstalarChaveRPM(c, "https://cli.github.com/packages/githubcli-archive-keyring.asc",
		"githubcli-archive-keyring.asc", repo.FprGitHubCLI, repo.FprGitHubCLIOld)
	if err != nil {
		return err
	}
	return repo.RepoRPM(c, "gh-cli", "packages for the GitHub CLI", "https://cli.github.com/packages/rpm", chave)
}

// Ferramentas instala as ferramentas de terminal.
func Ferramentas() core.Module {
	return core.Module{
		ID:    "ferramentas",
		Grupo: core.GrupoTerminal,
		Title: "Ferramentas de terminal",
		Desc:  "git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI), nmap, pipx, ffmpeg (ffmpeg-free), btop e FUSE 2 para AppImages",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando ferramentas de terminal...")
			err := step(
				func() error { return c.Pacotes.Instalar(c, nil, "git", "curl", "jq", "bat") },
				func() error { return configurarRepoGitHubCLI(c) },
			)
			if err != nil {
				return err
			}
			terminal.InstalarFerramentas(c, "gh, gt, nmap, pipx, ffmpeg, btop, FUSE 2", func(*core.Ctx) []string { return pacotesFerramentas })
			terminal.InstalarGiteaCLIOuAvisar(c)
			c.Log.Successf("Ferramentas de terminal instaladas.")
			return nil
		},
	}
}
