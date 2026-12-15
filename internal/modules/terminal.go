package modules

import (
	"encoding/json"
	"runtime"
	"strings"
	"time"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
)

// pacotesFerramentas devolve os utilitários de terminal. O FUSE 2 é para AppImages:
// no Ubuntu 24.04+ o pacote ganhou o sufixo "t64" (transição do time_t de 64
// bits).
func pacotesFerramentas(c *Ctx) []string {
	fuse := "libfuse2t64"
	if !c.Probe("apt-cache", "show", fuse) {
		fuse = "libfuse2"
	}
	return []string{"gh", "nmap", "pipx", "ffmpeg", "bashtop", fuse}
}

// pacotesFerramentasFedora: no Fedora o bashtop não existe (entra o btop, o
// sucessor dele), o ffmpeg dos repositórios oficiais é o ffmpeg-free e o
// FUSE 2 é o fuse-libs.
var pacotesFerramentasFedora = []string{"gh", "nmap", "pipx", "ffmpeg-free", "btop", "fuse-libs"}

// pacotesFerramentasArch: os nomes do Arch (o gh é o github-cli, o pipx é o
// python-pipx, o FUSE 2 é o fuse2 e o Gitea CLI, gt, é o gitea-cli).
var pacotesFerramentasArch = []string{"github-cli", "gitea-cli", "nmap", "python-pipx", "ffmpeg", "btop", "fuse2"}

// instalarFerramentas tenta tudo numa chamada só; se falhar (algum pacote
// ausente na versão), instala um por um e só avisa dos que faltarem, sem
// derrubar o módulo.
//
// pacotes é chamada depois da mensagem: no Ubuntu, ela consulta o apt-cache.
func instalarFerramentas(c *Ctx, nomes string, pacotes func(*Ctx) []string) {
	c.Log.Infof("Instalando ferramentas de terminal (%s)...", nomes)
	pkgs := pacotes(c)
	if install(c, pkgs...) == nil {
		return
	}
	for _, p := range pkgs {
		if err := install(c, p); err != nil {
			c.Log.Warnf("Não foi possível instalar %s: %v", p, err)
		}
	}
}

// teaAntigo é onde as versões anteriores instalavam o tea, o Gitea CLI
// antigo: ele foi arquivado e substituído pelo gt.
const teaAntigo = "/usr/local/bin/tea"

// instalarGiteaCLI instala o Gitea CLI (gt) pelo binário da última release
// em gitea.com, conferindo o SHA-256 publicado: o Ubuntu e o Fedora não têm
// pacote dele. O tea instalado por versões anteriores é removido.
func instalarGiteaCLI(c *Ctx) error {
	body, err := c.Get("https://gitea.com/api/v1/repos/gitea/cli/releases/latest", 30*time.Second)
	if err != nil {
		return err
	}
	var rel struct {
		Tag string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return err
	}
	// Só o .xz tem .sha256 publicado (o binário solto não).
	nome := "gitea-cli-" + strings.TrimPrefix(rel.Tag, "v") + "-linux-" + runtime.GOARCH + ".xz"
	base := "https://gitea.com/gitea/cli/releases/download/" + rel.Tag + "/"
	sum, err := c.Get(base+nome+".sha256", 30*time.Second)
	if err != nil {
		return err
	}
	campos := strings.Fields(string(sum))
	if len(campos) == 0 {
		return errorf("arquivo de SHA-256 vazio: %s", base+nome+".sha256")
	}
	xz := c.Temp(nome)
	return step(
		func() error { return c.DownloadVerified(base+nome, xz, campos[0]) },
		// Descompacta no host: dentro da box, o WorkDir é só leitura.
		func() error { return c.NoHost().Run("xz", "-df", xz) },
		func() error {
			return c.Run("install", "-m", "0755", strings.TrimSuffix(xz, ".xz"), "/usr/local/bin/gt")
		},
		func() error { return removerTeaAntigo(c) },
	)
}

// removerTeaAntigo apaga o tea que as versões anteriores instalavam. A
// configuração dele (~/.config/tea) fica: o gt não a lê, mas ela guarda os
// logins.
func removerTeaAntigo(c *Ctx) error {
	// test -e passa pela box no Silverblue, onde o tea foi instalado.
	if !c.Probe("test", "-e", teaAntigo) {
		return nil
	}
	c.Log.Infof("Removendo o tea, arquivado e substituído pelo gt...")
	return c.RemoveAll(teaAntigo)
}

// configurarRepoGitHubCLIRPM segue a mesma página para o Fedora: o .repo
// oficial (cli.github.com/packages/rpm/gh-cli.repo), com a chave baixada e
// conferida antes, como no Ubuntu.
func configurarRepoGitHubCLIRPM(c *Ctx) error {
	chave, err := repo.InstalarChaveRPM(c, "https://cli.github.com/packages/githubcli-archive-keyring.asc",
		"githubcli-archive-keyring.asc", fprGitHubCLI, fprGitHubCLIOld)
	if err != nil {
		return err
	}
	return repo.RepoRPM(c, "gh-cli", "packages for the GitHub CLI", "https://cli.github.com/packages/rpm", chave)
}

// configurarRepoGitHubCLI segue https://github.com/cli/cli/blob/trunk/docs/install_linux.md:
// o "gh" dos repositórios do Ubuntu fica bem atrás das releases.
func configurarRepoGitHubCLI(c *Ctx) error {
	return step(
		func() error {
			return repo.InstalarChaveAPT(c, "https://cli.github.com/packages/githubcli-archive-keyring.gpg",
				"/etc/apt/keyrings/githubcli-archive-keyring.gpg", fprGitHubCLI, fprGitHubCLIOld)
		},
		func() error {
			return c.WriteFile("/etc/apt/sources.list.d/github-cli.list",
				"deb [arch="+c.Sys.Arch+" signed-by=/etc/apt/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main\n", 0o644)
		},
		func() error { return c.Run("apt", "update") },
	)
}

var ferramentas = Module{
	ID:    "ferramentas",
	Grupo: GrupoTerminal,
	Title: "Ferramentas de terminal",
	Desc:  "git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI), nmap, pipx, ffmpeg, bashtop e FUSE 2 para AppImages",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando ferramentas de terminal...")
		err := step(
			func() error { return install(c, "git", "curl", "jq", "bat") },
			func() error { return configurarRepoGitHubCLI(c) },
		)
		if err != nil {
			return err
		}
		instalarFerramentas(c, "gh, gt, nmap, pipx, ffmpeg, bashtop, FUSE 2", pacotesFerramentas)
		instalarGiteaCLIOuAvisar(c)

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
	// No Arch tudo vem dos repositórios oficiais, inclusive o gh
	// (github-cli) e o gt (gitea-cli). O pacote tea saiu dos repositórios.
	Arch: &Variante{
		Desc: "git, curl, jq, bat, gh, gt (Gitea CLI), nmap, pipx, ffmpeg, btop e FUSE 2 para AppImages, pelos repositórios oficiais",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando ferramentas de terminal...")
			if err := install(c, "git", "curl", "jq", "bat"); err != nil {
				return err
			}
			instalarFerramentas(c, "gh, gt, nmap, pipx, ffmpeg, btop, FUSE 2", func(*Ctx) []string { return pacotesFerramentasArch })
			// O tea, que saiu dos repositórios, fica como pacote órfão.
			if pacoteInstalado(c, "tea") {
				c.Log.Infof("Removendo o tea, arquivado e substituído pelo gt...")
				if err := c.Run("pacman", "-Rns", "--noconfirm", "tea"); err != nil {
					c.Log.Warnf("Não foi possível remover o tea: %v", err)
				}
			}
			if pacoteInstalado(c, "gitea-cli") {
				avisarLoginGiteaCLI(c)
			}
			c.Log.Successf("Ferramentas de terminal instaladas.")
			return nil
		},
	},
	Fedora: &Variante{
		Desc: "git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI), nmap, pipx, ffmpeg (ffmpeg-free), btop e FUSE 2 para AppImages",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando ferramentas de terminal...")
			err := step(
				func() error { return install(c, "git", "curl", "jq", "bat") },
				func() error { return configurarRepoGitHubCLIRPM(c) },
			)
			if err != nil {
				return err
			}
			instalarFerramentas(c, "gh, gt, nmap, pipx, ffmpeg, btop, FUSE 2", func(*Ctx) []string { return pacotesFerramentasFedora })
			instalarGiteaCLIOuAvisar(c)
			c.Log.Successf("Ferramentas de terminal instaladas.")
			return nil
		},
	},
	Silverblue: &Variante{
		Desc: "git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI), nmap, pipx, ffmpeg (ffmpeg-free), btop e FUSE 2 para AppImages, na box " + nomeBox,
		Box:  true,
	},
}

// instalarGiteaCLIOuAvisar: sem o gt, o resto das ferramentas continua
// valendo.
func instalarGiteaCLIOuAvisar(c *Ctx) {
	c.Log.Infof("Instalando o Gitea CLI (gt)...")
	if err := instalarGiteaCLI(c); err != nil {
		c.Log.Warnf("Não foi possível instalar o gt: %v", err)
		return
	}
	avisarLoginGiteaCLI(c)
}

// avisarLoginGiteaCLI: o gt não lê a configuração do tea, então os logins
// precisam ser refeitos.
func avisarLoginGiteaCLI(c *Ctx) {
	c.Log.Infof("Gitea CLI (gt) instalado; ele não lê os logins do tea: entre de novo com \"gt auth login\".")
}

var shell = Module{
	ID:    "shell",
	Grupo: GrupoTerminal,
	Title: "Zsh e dotfiles",
	Desc:  "Zsh como shell padrão e os dotfiles pessoais (Oh My Zsh, plugins, tema, fontes e configurações)",
	Run: func(c *Ctx) error {
		return configurarShell(c, "zsh", "git", "curl")
	},
	// O padrão do CachyOS é o fish; o módulo troca para o zsh como nas outras.
	Arch: &Variante{},
	// O chsh fica no util-linux, que já vem no Workstation.
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			return configurarShell(c, "zsh", "git", "curl", "util-linux")
		},
	},
	// A box tem home própria: o Zsh e os dotfiles vão para os dois lados.
	Silverblue: &Variante{
		Desc:    "Zsh como shell padrão e os dotfiles pessoais (Oh My Zsh, plugins, tema, fontes e configurações), no host e na box " + nomeBox,
		Camadas: []string{"zsh", "git", "curl"},
		Run:     configurarShellSilverblue,
	},
}

// configurarShell instala os pacotes, põe o Zsh como shell padrão e aplica
// os dotfiles.
func configurarShell(c *Ctx, pkgs ...string) error {
	c.Log.Infof("Configurando o Zsh e os dotfiles para %s...", c.User)
	if err := install(c, pkgs...); err != nil {
		return err
	}

	// chsh só aceita contas presentes de fato em /etc/passwd; contas de
	// domínio (AD/LDAP via sssd/winbind) resolvem por NSS, mas não estão
	// no arquivo. A resolução restrita à fonte "files" distingue os casos.
	if c.Probe("getent", "-s", "files", "passwd", c.User) {
		zsh, err := c.LookPath("zsh")
		if err != nil {
			return errorf("zsh não encontrado: %w", err)
		}
		if err := c.Run("chsh", "-s", zsh, c.User); err != nil {
			return err
		}
	} else {
		c.Log.Warnf("'%s' é uma conta de domínio (AD/LDAP), não local: pulando 'chsh' (não dá para trocar o shell padrão por aqui nesse caso).", c.User)
	}

	if err := c.AsUser(scriptDotfiles()); err != nil {
		return err
	}
	c.Log.Successf("Zsh e dotfiles configurados para %s.", c.User)
	return nil
}

// scriptDotfiles aplica os dotfiles (commit fixado) como o usuário.
func scriptDotfiles() string {
	return "set -e\ndir=$(mktemp -d)\ntrap 'rm -rf \"$dir\"' EXIT\n" +
		repo.ClonarFixado(dotfilesRepo, dotfilesCommit, `"$dir"`) +
		`bash "$dir/bootstrap.sh"` + "\n"
}
