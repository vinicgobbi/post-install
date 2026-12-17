package fedora

import (
	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// InstalarVSCode segue https://code.visualstudio.com/docs/setup/linux
// (RHEL/Fedora): a mesma chave da Microsoft do Ubuntu, conferida antes.
func InstalarVSCode(c *core.Ctx) error {
	c.Log.Infof("Instalando o VSCode pelo repositório da Microsoft...")
	err := step(
		func() error {
			chave, err := repo.InstalarChaveRPM(c, "https://packages.microsoft.com/keys/microsoft.asc", "microsoft.asc", repo.FprMicrosoft)
			if err != nil {
				return err
			}
			return repo.RepoRPM(c, "vscode", "Visual Studio Code", "https://packages.microsoft.com/yumrepos/vscode", chave)
		},
		func() error { return c.Pacotes.Instalar(c, nil, "code") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("VSCode instalado.")
	return nil
}

// instalarPHPSQLServer: a Microsoft não publica o msodbcsql18 e o
// mssql-tools18 para o Fedora; os do RHEL (versão em c.Sys.MSRepoVersion,
// de versoes.go) costumam funcionar. O repositório do RHEL 10 é assinado
// com a chave de 2025 e confere também os metadados (repo_gpgcheck).
func instalarPHPSQLServer(c *core.Ctx) error {
	c.Log.Infof("Instalando PHP, Composer e as ferramentas do SQL Server...")
	rhel := c.Sys.MSRepoVersion
	c.Log.Warnf("A Microsoft não publica o msodbcsql18/mssql-tools18 para o Fedora: usando o repositório do RHEL %s, que costuma funcionar.", rhel)
	err := step(
		func() error {
			chave, err := repo.InstalarChaveRPM(c, "https://packages.microsoft.com/keys/microsoft-2025.asc", "microsoft-2025.asc", repo.FprMicrosoft2025)
			if err != nil {
				return err
			}
			return repo.RepoRPM(c, "mssql-release", "Microsoft Production (RHEL "+rhel+")",
				"https://packages.microsoft.com/rhel/"+rhel+"/prod/", chave, "repo_gpgcheck=1")
		},
		func() error {
			return c.Pacotes.Instalar(c, nil, "php", "php-cli", "php-devel", "php-pear", "php-xml", "composer")
		},
		func() error {
			return c.Pacotes.Instalar(c, []string{"ACCEPT_EULA=Y"}, "msodbcsql18", "mssql-tools18", "unixODBC-devel")
		},
		func() error {
			return c.WriteFile("/etc/profile.d/mssql-tools.sh", `export PATH="$PATH:/opt/mssql-tools18/bin"`+"\n", 0o644)
		},
	)
	if err != nil {
		return err
	}

	// No Fedora não há phpenmod: cada .ini de /etc/php.d é carregado em ordem,
	// e o pdo_sqlsrv precisa vir depois do 20-pdo.ini.
	c.Log.Infof("Compilando e habilitando as extensões sqlsrv/pdo_sqlsrv...")
	err = step(
		func() error { return c.Run("pecl", "install", "sqlsrv", "pdo_sqlsrv") },
		func() error { return c.WriteFile("/etc/php.d/20-sqlsrv.ini", "extension=sqlsrv.so\n", 0o644) },
		func() error { return c.WriteFile("/etc/php.d/30-pdo_sqlsrv.ini", "extension=pdo_sqlsrv.so\n", 0o644) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("PHP, Composer, ferramentas e extensões do SQL Server instalados.")
	return nil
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
			return dev.InstalarRust(c, "gcc", "gcc-c++", "make", "cmake", "pkgconf-pkg-config", "openssl-devel")
		},
	}
}

// GitGCM instala o Git Credential Manager.
func GitGCM() core.Module {
	return core.Module{
		ID:    "git_gcm",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Git Credential Manager",
		Desc:  "Instala o Git Credential Manager (última release, com SHA-256 conferido) como credential helper do Git, guardando as credenciais no chaveiro do GNOME",
		Run:   dev.InstalarGCMTarball,
	}
}

// VSCode instala o Visual Studio Code.
func VSCode() core.Module {
	return core.Module{
		ID:    "vscode",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Visual Studio Code",
		Desc:  "VSCode pelo repositório oficial da Microsoft",
		Run:   InstalarVSCode,
	}
}

// PHPSQLServer instala o PHP, o Composer e as ferramentas e extensões do SQL Server.
func PHPSQLServer() core.Module {
	return core.Module{
		ID:    "php_sqlserver",
		Grupo: core.GrupoDesenvolvimento,
		Title: "PHP e SQL Server",
		Desc:  "PHP, Composer, as ferramentas do SQL Server (msodbcsql18 e mssql-tools18, pelo repositório da Microsoft para o RHEL) e as extensões sqlsrv/pdo_sqlsrv via PECL",
		Run:   instalarPHPSQLServer,
	}
}

// Ruby instala o Ruby pelo mise, o Bundler e o Jekyll.
//
// A lista da wiki do ruby-build para o Fedora (zlib-ng-compat-devel do 40
// em diante), mais gmp e uuid como no Ubuntu.
func Ruby() core.Module {
	return core.Module{
		ID:    "ruby",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Ruby, Bundler e Jekyll",
		Desc:  "Ruby pelo mise (compilado na máquina) e, como gems dele, Bundler e Jekyll; o Bundler instala as gems de cada projeto em vendor/bundle",
		Deps:  []string{"mise"},
		Run: func(c *core.Ctx) error {
			return dev.InstalarRuby(c, "autoconf", "gcc", "patch", "make", "bzip2", "openssl-devel", "libyaml-devel",
				"libffi-devel", "readline-devel", "zlib-ng-compat-devel", "gdbm-devel", "ncurses-devel", "perl-FindBin",
				"gmp-devel", "libuuid-devel")
		},
	}
}

// Mise instala o mise e o ativa no shell.
//
// https://mise.jdx.dev/installing-mise.html: o repositório RPM oficial
// (mise.jdx.dev/rpm/mise.repo), com a chave conferida antes.
func Mise() core.Module {
	return core.Module{
		ID:    "mise",
		Grupo: core.GrupoDesenvolvimento,
		Title: "mise",
		Desc:  "Gerenciador de versões de ferramentas (Node, pnpm, Ruby, Rust...) pelo repositório oficial, ativado no .zshrc e no .bashrc",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o mise pelo repositório RPM oficial...")
			err := step(
				func() error {
					chave, err := repo.InstalarChaveRPM(c, "https://mise.jdx.dev/gpg-key.pub", "mise.asc", repo.FprMise)
					if err != nil {
						return err
					}
					return repo.RepoRPM(c, "mise", "mise", "https://mise.jdx.dev/rpm", chave)
				},
				func() error { return c.Pacotes.Instalar(c, nil, "mise") },
				func() error { return c.AsUser(dev.ScriptMise) },
			)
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
		Desc:  "CLI oficial da Anthropic para desenvolvimento assistido por IA no terminal, pelo repositório dnf assinado da Anthropic, com a configuração de ./Claude copiada para ~/.claude",
		Run: func(c *core.Ctx) error {
			return dev.InstalarClaudeCode(c, func() error {
				return step(
					func() error {
						chave, err := repo.InstalarChaveRPM(c, "https://downloads.claude.ai/keys/claude-code.asc", "claude-code.asc", repo.FprClaudeCode)
						if err != nil {
							return err
						}
						return repo.RepoRPM(c, "claude-code", "Claude Code", "https://downloads.claude.ai/claude-code/rpm/stable", chave)
					},
					func() error { return c.Pacotes.Instalar(c, nil, "claude-code") },
				)
			})
		},
	}
}

// Podman instala o Podman e o podman-compose, rootless.
//
// O newuidmap/newgidmap do Fedora já vêm no shadow-utils.
func Podman() core.Module {
	return core.Module{
		ID:    "podman",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Podman",
		Desc:  "Podman e podman-compose pelos repositórios do Fedora (sem daemon e sem root); o usuário recebe faixas de subuid/subgid se ainda não tiver, e imagens sem registry (ex.: \"nginx\") vêm do Docker Hub",
		Run: func(c *core.Ctx) error {
			return dev.InstalarPodman(c, "podman", "podman-compose")
		},
	}
}

// Go instala o Go pelo pacote golang do Fedora.
func Go() core.Module {
	return core.Module{
		ID:    "go",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Go",
		Desc:  "Go pelo pacote golang do Fedora",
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
