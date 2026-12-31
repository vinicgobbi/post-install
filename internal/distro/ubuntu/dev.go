package ubuntu

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Repositório "prod" da Microsoft no Ubuntu, como o packages-microsoft-prod.deb
// o configura (mesmo arquivo e mesma linha), mas com a chave conferida.
const (
	microsoftProdList  = "/etc/apt/sources.list.d/microsoft-prod.list"
	microsoftProdChave = "/etc/apt/keyrings/microsoft-prod.asc"
)

// repoMicrosoft configura o repositório "prod" da Microsoft. Antes, o
// packages-microsoft-prod.deb era baixado e instalado com dpkg -i sem
// nenhuma verificação: quem adulterasse o download ganhava root e um
// repositório confiável. Agora a chave é conferida pelo fingerprint, como
// nos outros repositórios. A chave é a mesma do .deb de cada versão: a de
// 2025 a partir do Ubuntu 26.04 (as versões são "AA.MM", a comparação como
// texto basta). Se o packages-microsoft-prod já estiver instalado (de uma
// execução anterior ou feito à mão), fica como está: removê-lo levaria
// junto, no 22.04, a chave em /etc/apt/trusted.gpg.d de que outros
// repositórios da Microsoft configurados à mão podem depender.
func repoMicrosoft(c *core.Ctx) error {
	if c.Pacotes.Instalado(c, "packages-microsoft-prod") {
		c.Log.Infof("Repositório da Microsoft já configurado pelo packages-microsoft-prod: mantendo.")
		return nil
	}
	url, fpr := "https://packages.microsoft.com/keys/microsoft.asc", repo.FprMicrosoft
	if c.Sys.MSRepoVersion >= "26.04" {
		url, fpr = "https://packages.microsoft.com/keys/microsoft-2025.asc", repo.FprMicrosoft2025
	}
	return step(
		func() error { return repo.InstalarChaveAPT(c, url, microsoftProdChave, fpr) },
		func() error {
			return c.WriteFile(microsoftProdList, "deb [arch=amd64,arm64,armhf signed-by="+microsoftProdChave+"] https://packages.microsoft.com/ubuntu/"+
				c.Sys.MSRepoVersion+"/prod "+c.Sys.MSRepoCodename+" main\n", 0o644)
		},
	)
}

// miseKeyring é a chave do repositório APT do mise (no Mint e no Zorin).
const miseKeyring = "/etc/apt/keyrings/mise-archive-keyring.asc"

// misePelaPPA: a documentação do mise indica a PPA do Ubuntu 26.04 em diante
// e o extrepo antes dele (a versão é a do Ubuntu, ou a da base no Mint e no
// Zorin).
func misePelaPPA(versao string) bool {
	maior, menor, _ := strings.Cut(versao, ".")
	ma, err1 := strconv.Atoi(maior)
	mi, err2 := strconv.Atoi(menor)
	if err1 != nil || err2 != nil {
		return true
	}
	return ma > 26 || (ma == 26 && mi >= 4)
}

// extrepoHabilitado diz se o repositório nome do extrepo já está habilitado.
// Um "extrepo enable" de novo acrescentaria "Enabled: yes" ao arquivo, que
// mudaria a cada reexecução; desabilitado (Enabled: no), ele é reabilitado.
func extrepoHabilitado(c *core.Ctx, nome string) bool {
	data, err := c.ReadFile("/etc/apt/sources.list.d/extrepo_" + nome + ".sources")
	return err == nil && !reFonteDesabilitada.Match(data)
}

var reFonteDesabilitada = regexp.MustCompile(`(?mi)^Enabled:\s*no\s*$`)

// ppaHabilitado diz se alguma fonte do APT já aponta para a PPA (no formato
// "dono/nome") sem estar desabilitada. O add-apt-repository reescreve o
// arquivo a cada chamada (muda a formatação da chave embutida), então ele só
// roda quando a PPA ainda não está lá.
func ppaHabilitado(c *core.Ctx, ppa string) bool {
	endereco := "ppa.launchpadcontent.net/" + ppa + "/"
	for _, padrao := range []string{"/etc/apt/sources.list.d/*.sources", "/etc/apt/sources.list.d/*.list"} {
		arquivos, _ := c.Glob(padrao)
		for _, arquivo := range arquivos {
			data, err := c.ReadFile(arquivo)
			if err == nil && strings.Contains(string(data), endereco) && !reFonteDesabilitada.Match(data) {
				return true
			}
		}
	}
	return false
}

func gcmDeb(name string) bool {
	return strings.HasSuffix(name, ".deb") && strings.Contains(name, "linux-x64")
}

// Rust instala o Rust pelo mise e compila eza, topgrade e cargo-update.
func Rust() core.Module {
	return core.Module{
		ID:    "rust",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Rust, eza, topgrade e cargo-update",
		Desc:  "Rust stable pelo mise e compilação de eza, topgrade e cargo-update (cargo install-update, usado pelo topgrade para atualizar o que veio do cargo) via cargo",
		Deps:  []string{"mise"},
		Run: func(c *core.Ctx) error {
			return dev.InstalarRust(c, "build-essential", "cmake", "pkg-config", "libssl-dev")
		},
	}
}

// pacoteICU é a biblioteca ICU, sem a qual o GCM aborta e que o .deb dele não
// declara. O nome muda a cada versão do Ubuntu (libicu74, libicu78...): o
// apt-get aceita a expressão regular no lugar dele.
const pacoteICU = `^libicu[0-9]+$`

// GitGCM instala o Git Credential Manager.
func GitGCM() core.Module {
	return core.Module{
		ID:    "git_gcm",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Git Credential Manager",
		Desc:  "Instala o Git Credential Manager (última release, com SHA-256 conferido) como credential helper do Git, guardando as credenciais no chaveiro do GNOME, e define o nome e o e-mail dos seus commits, perguntados antes da execução",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Git Credential Manager...")
			asset, err := release.UltimoAsset(c, "git-ecosystem/git-credential-manager", gcmDeb)
			if err != nil {
				return err
			}
			gcm := c.Temp("gcm.deb")
			return step(
				func() error { return release.Baixar(c, asset, gcm) },
				func() error { return c.Pacotes.Instalar(c, nil, "git", pacoteICU, gcm) },
				func() error { return dev.ConfigurarGit(c) },
			)
		},
	}
}

// VSCode instala o Visual Studio Code.
func VSCode() core.Module {
	return core.Module{
		ID:    "vscode",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Visual Studio Code",
		Desc:  "VSCode pelo repositório oficial da Microsoft",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o VSCode pelo repositório da Microsoft...")
			asc := c.Temp("microsoft.asc")
			err := step(
				func() error { return c.Download("https://packages.microsoft.com/keys/microsoft.asc", asc) },
				func() error { return pacotes.Garantir(c, "gpg", "gpg") },
				func() error { return c.VerifyKey(asc, repo.FprMicrosoft) },
				func() error { return c.MkdirAll("/etc/apt/keyrings", 0o755) },
				func() error {
					return c.Run("gpg", "--batch", "--yes", "--dearmor", "-o", "/etc/apt/keyrings/packages.microsoft.gpg", asc)
				},
				func() error {
					return c.WriteFile("/etc/apt/sources.list.d/vscode.list",
						"deb [arch=amd64,arm64,armhf signed-by=/etc/apt/keyrings/packages.microsoft.gpg] https://packages.microsoft.com/repos/code stable main\n", 0o644)
				},
				func() error { return pacotes.AtualizarListas(c) },
				func() error { return c.Pacotes.Instalar(c, nil, "code") },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("VSCode instalado.")
			return nil
		},
	}
}

// PHPSQLServer instala o PHP, o Composer e as ferramentas e extensões do SQL Server.
func PHPSQLServer() core.Module {
	return core.Module{
		ID:    "php_sqlserver",
		Grupo: core.GrupoDesenvolvimento,
		Title: "PHP e SQL Server",
		Desc:  "PHP, Composer, as ferramentas do SQL Server (msodbcsql18 e mssql-tools18, pelo repositório da Microsoft) e as extensões sqlsrv/pdo_sqlsrv via PECL",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando PHP, Composer e as ferramentas do SQL Server...")
			err := step(
				func() error { return repoMicrosoft(c) },
				func() error { return pacotes.AtualizarListas(c) },
				// O g++ e o make compilam as extensões do PECL: no Ubuntu 26.04, o
				// php-dev deixou de trazê-los.
				func() error {
					return c.Pacotes.Instalar(c, nil, "php", "composer", "php-dev", "php-xml", "php-pear", "g++", "make")
				},
				func() error {
					return c.Pacotes.Instalar(c, []string{"ACCEPT_EULA=Y"}, "msodbcsql18", "mssql-tools18", "unixodbc-dev")
				},
				func() error {
					return c.WriteFile("/etc/profile.d/mssql-tools.sh", `export PATH="$PATH:/opt/mssql-tools18/bin"`+"\n", 0o644)
				},
			)
			if err != nil {
				return err
			}

			c.Log.Infof("Compilando e habilitando as extensões sqlsrv/pdo_sqlsrv...")
			err = step(
				func() error { return c.Run("pecl", "install", "sqlsrv", "pdo_sqlsrv") },
				func() error {
					out, err := c.Output("php", "-r", `echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;`)
					if err != nil {
						return err
					}
					dir := "/etc/php/" + strings.TrimSpace(out) + "/mods-available/"
					return step(
						func() error { return c.WriteFile(dir+"sqlsrv.ini", "; priority=20\nextension=sqlsrv.so\n", 0o644) },
						func() error {
							return c.WriteFile(dir+"pdo_sqlsrv.ini", "; priority=20\nextension=pdo_sqlsrv.so\n", 0o644)
						},
						func() error { return c.Run("phpenmod", "sqlsrv", "pdo_sqlsrv") },
					)
				},
			)
			if err != nil {
				return err
			}
			c.Log.Successf("PHP, Composer, ferramentas e extensões do SQL Server instalados.")
			return nil
		},
	}
}

// Mise instala o mise e o ativa no shell.
func Mise() core.Module {
	return core.Module{
		ID:    "mise",
		Grupo: core.GrupoDesenvolvimento,
		Title: "mise",
		Desc:  "Gerenciador de versões de ferramentas (Node, pnpm, Rust...) pelo repositório oficial, ativado no .zshrc e no .bashrc",
		Run: func(c *core.Ctx) error {
			var passos []func() error
			switch {
			case misePelaPPA(c.Sys.UbuntuVersion):
				c.Log.Infof("Instalando o mise pela PPA jdxcode/mise...")
				passos = []func() error{
					func() error {
						if ppaHabilitado(c, "jdxcode/mise") {
							c.Log.Infof("A PPA jdxcode/mise já está configurada.")
							return nil
						}
						if err := pacotes.Garantir(c, "add-apt-repository", "software-properties-common"); err != nil {
							return err
						}
						return c.Run("add-apt-repository", "-y", "ppa:jdxcode/mise")
					},
				}
			case c.Sys.Derivado():
				c.Log.Infof("Instalando o mise pelo repositório APT oficial...")
				passos = []func() error{
					func() error {
						return repo.InstalarChaveAPT(c, "https://mise.jdx.dev/gpg-key.pub", miseKeyring, repo.FprMise)
					},
					func() error {
						return c.WriteFile("/etc/apt/sources.list.d/mise.list",
							"deb [signed-by="+miseKeyring+" arch="+c.Sys.Arch+"] https://mise.jdx.dev/deb stable main\n", 0o644)
					},
				}
			default:
				c.Log.Infof("Instalando o mise pelo extrepo...")
				passos = []func() error{
					func() error { return c.Pacotes.Instalar(c, nil, "extrepo") },
					func() error {
						if extrepoHabilitado(c, "mise") {
							c.Log.Infof("O repositório do mise já está habilitado no extrepo.")
							return nil
						}
						return c.Run("extrepo", "enable", "mise")
					},
				}
			}
			err := step(append(passos,
				func() error { return pacotes.AtualizarListas(c) },
				func() error { return c.Pacotes.Instalar(c, nil, "mise") },
				func() error { return c.AsUser(dev.ScriptMise) },
			)...)
			if err != nil {
				return err
			}
			c.Log.Successf("mise instalado e ativado no shell de %s.", c.User)
			return nil
		},
	}
}

// ClaudeCode instala o Claude Code e copia a configuração.
func ClaudeCode() core.Module {
	return core.Module{
		ID:    "claude_code",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Claude Code",
		Desc:  "CLI oficial da Anthropic para desenvolvimento assistido por IA no terminal, pelo repositório apt assinado da Anthropic, com a configuração de ./Claude copiada para ~/.claude",
		Run: func(c *core.Ctx) error {
			return dev.InstalarClaudeCode(c, func() error {
				return step(
					func() error {
						return repo.InstalarChaveAPT(c, "https://downloads.claude.ai/keys/claude-code.asc", "/etc/apt/keyrings/claude-code.asc", repo.FprClaudeCode)
					},
					// A arquitetura vai fixa: o repositório não publica i386
					// (veja configurarRepoMozilla).
					func() error {
						return c.WriteFile("/etc/apt/sources.list.d/claude-code.list",
							"deb [arch="+c.Sys.Arch+" signed-by=/etc/apt/keyrings/claude-code.asc] https://downloads.claude.ai/claude-code/apt/stable stable main\n", 0o644)
					},
					func() error { return pacotes.AtualizarListas(c) },
					func() error { return c.Pacotes.Instalar(c, nil, "claude-code") },
				)
			})
		},
	}
}

// conflitosDocker são os pacotes que a documentação do Docker manda remover
// antes (docs.docker.com/engine/install/ubuntu). Se o Podman usar o runc, o
// apt o troca pelo crun, e o Podman continua instalado.
var conflitosDocker = []string{"docker.io", "docker-compose", "docker-compose-v2", "docker-doc", "docker-buildx", "podman-docker", "containerd", "runc"}

// Repositório do Docker, no mesmo arquivo e com a mesma chave da documentação.
const (
	dockerSources = "/etc/apt/sources.list.d/docker.sources"
	dockerList    = "/etc/apt/sources.list.d/docker.list"
	dockerChave   = "/etc/apt/keyrings/docker.asc"
)

// repoDocker configura o repositório oficial do Docker, com o codinome do
// Ubuntu (no Mint e no Zorin, o da base). A documentação antiga usava o
// docker.list: se ele já tiver o repositório, fica como está, porque o mesmo
// repositório com chaves diferentes em dois arquivos quebra o apt-get update.
func repoDocker(c *core.Ctx) error {
	if b, err := c.ReadFile(dockerList); err == nil && temRepoDocker(string(b)) {
		c.Log.Infof("Repositório do Docker já configurado em %s: mantendo.", dockerList)
		return pacotes.AtualizarListas(c)
	}
	return step(
		func() error {
			return repo.InstalarChaveAPT(c, "https://download.docker.com/linux/ubuntu/gpg", dockerChave, repo.FprDockerAPT)
		},
		func() error {
			return c.WriteFile(dockerSources, "Types: deb\n"+
				"URIs: https://download.docker.com/linux/ubuntu\n"+
				"Suites: "+c.Sys.Codename+"\n"+
				"Components: stable\n"+
				"Architectures: "+c.Sys.Arch+"\n"+
				"Signed-By: "+dockerChave+"\n", 0o644)
		},
		func() error { return pacotes.AtualizarListas(c) },
	)
}

// temRepoDocker diz se um .list tem o repositório do Docker ativo (numa linha
// "deb" não comentada).
func temRepoDocker(conteudo string) bool {
	for _, l := range strings.Split(conteudo, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "deb ") && strings.Contains(l, "download.docker.com/linux/ubuntu") {
			return true
		}
	}
	return false
}

// Docker instala o Docker pelo repositório oficial.
func Docker() core.Module {
	return core.Module{
		ID:    "docker",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Docker",
		Desc:  "Docker Engine, Buildx e Compose v2 (docker compose) pelo repositório oficial; o usuário entra no grupo docker (equivale a acesso root)",
		Run: func(c *core.Ctx) error {
			return dev.InstalarDocker(c, dev.Docker{
				Repositorio: repoDocker,
				Pacotes:     dev.PacotesDockerCE,
				Conflitos:   conflitosDocker,
				// O "dpkg -s" também acha os removidos que deixaram a
				// configuração (o "apt-get remove" não a apaga).
				Instalado: func(c *core.Ctx, pkg string) bool {
					s, err := c.Output("dpkg-query", "-W", "-f", "${db:Status-Status}", pkg)
					return err == nil && strings.TrimSpace(s) == "installed"
				},
				Remover: pacotes.ComandoAptGet("remove", "-y"),
				Manter:  []string{"apt-mark", "manual"},
			})
		},
	}
}

// Go instala o Go.
func Go() core.Module {
	return core.Module{
		ID:    "go",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Go",
		Desc:  "Go pelo pacote golang do Ubuntu",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Go...")
			if err := c.Pacotes.Instalar(c, nil, "golang"); err != nil {
				return err
			}
			c.Log.Successf("Go instalado.")
			return nil
		},
	}
}
