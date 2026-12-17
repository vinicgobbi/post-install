package cachyos

import (
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
)

// pacotesFerramentas: os nomes do Arch (o gh é o github-cli, o pipx é o
// python-pipx, o FUSE 2 é o fuse2 e o Gitea CLI, gt, é o gitea-cli).
var pacotesFerramentas = []string{"github-cli", "gitea-cli", "nmap", "python-pipx", "ffmpeg", "btop", "fuse2"}

// Ferramentas instala as ferramentas de terminal.
//
// No Arch tudo vem dos repositórios oficiais, inclusive o gh
// (github-cli) e o gt (gitea-cli). O pacote tea saiu dos repositórios.
func Ferramentas() core.Module {
	return core.Module{
		ID:    "ferramentas",
		Grupo: core.GrupoTerminal,
		Title: "Ferramentas de terminal",
		Desc:  "git, curl, jq, bat, gh, gt (Gitea CLI), nmap, pipx, ffmpeg, btop e FUSE 2 para AppImages, pelos repositórios oficiais",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando ferramentas de terminal...")
			if err := c.Pacotes.Instalar(c, nil, "git", "curl", "jq", "bat"); err != nil {
				return err
			}
			terminal.InstalarFerramentas(c, "gh, gt, nmap, pipx, ffmpeg, btop, FUSE 2", func(*core.Ctx) []string { return pacotesFerramentas })
			// O tea, que saiu dos repositórios, fica como pacote órfão.
			if c.Pacotes.Instalado(c, "tea") {
				c.Log.Infof("Removendo o tea, arquivado e substituído pelo gt...")
				if err := c.Run("pacman", "-Rns", "--noconfirm", "tea"); err != nil {
					c.Log.Warnf("Não foi possível remover o tea: %v", err)
				}
			}
			if c.Pacotes.Instalado(c, "gitea-cli") {
				terminal.AvisarLoginGiteaCLI(c)
			}
			c.Log.Successf("Ferramentas de terminal instaladas.")
			return nil
		},
	}
}
