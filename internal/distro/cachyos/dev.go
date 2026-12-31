package cachyos

import (
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// perfilMssqlTools põe as ferramentas do SQL Server no PATH. O mssql-tools
// do AUR instala em /opt/mssql-tools (a 17) ou /opt/mssql-tools18.
const perfilMssqlTools = `for d in /opt/mssql-tools18/bin /opt/mssql-tools/bin; do
    [ -d "$d" ] && PATH="$PATH:$d"
done
export PATH
`

// instalarPHPSQLServer: o PHP e o Composer vêm dos repositórios
// oficiais; o driver ODBC, as ferramentas e as extensões (php-sqlsrv, que
// compila a sqlsrv e a pdo_sqlsrv) só existem no AUR. As extensões são
// ativadas em /etc/php/conf.d só se o PHP ainda não as carregar (o pacote do
// AUR pode já trazer o .ini). pins são os commits fixados dos PKGBUILDs.
func instalarPHPSQLServer(c *core.Ctx, pins map[string]repo.Pin) error {
	c.Log.Infof("Instalando PHP, Composer e as ferramentas do SQL Server...")
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, "php", "composer", "unixodbc") },
		func() error { return repo.InstalarAUR(c, pins, "msodbcsql", "mssql-tools", "php-sqlsrv") },
		func() error { return c.WriteFile("/etc/profile.d/mssql-tools.sh", perfilMssqlTools, 0o644) },
	)
	if err != nil {
		return err
	}
	out, _ := c.Output("php", "-m")
	carregadas := strings.Fields(out)
	for _, ext := range []struct{ nome, ini string }{
		{"sqlsrv", "/etc/php/conf.d/20-sqlsrv.ini"},
		{"pdo_sqlsrv", "/etc/php/conf.d/30-pdo_sqlsrv.ini"},
	} {
		if slices.Contains(carregadas, ext.nome) {
			continue
		}
		if err := c.WriteFile(ext.ini, "extension="+ext.nome+".so\n", 0o644); err != nil {
			return err
		}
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
			return dev.InstalarRust(c, "base-devel", "cmake", "pkgconf", "openssl")
		},
	}
}

// GitGCM instala o Git Credential Manager.
func GitGCM() core.Module {
	return core.Module{
		ID:    "git_gcm",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Git Credential Manager",
		Desc:  "Instala o Git Credential Manager (última release, com SHA-256 conferido) como credential helper do Git, guardando as credenciais no chaveiro do GNOME, e define o nome e o e-mail dos seus commits, perguntados antes da execução",
		Run:   func(c *core.Ctx) error { return dev.InstalarGCMTarball(c, "icu") },
	}
}

// VSCode instala o Visual Studio Code.
//
// O VSCode da Microsoft (com o marketplace oficial) só está no AUR; o
// "code" dos repositórios do Arch é o Code - OSS. pins são os commits
// fixados dos PKGBUILDs.
func VSCode(pins map[string]repo.Pin) core.Module {
	return core.Module{
		ID:    "vscode",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Visual Studio Code",
		Desc:  "VSCode da Microsoft pelo AUR (visual-studio-code-bin, com o paru)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o VSCode pelo AUR...")
			if err := repo.InstalarAUR(c, pins, "visual-studio-code-bin"); err != nil {
				return err
			}
			c.Log.Successf("VSCode instalado.")
			return nil
		},
	}
}

// PHPSQLServer instala o PHP, o Composer e as ferramentas e extensões do SQL
// Server. pins são os commits fixados dos PKGBUILDs.
func PHPSQLServer(pins map[string]repo.Pin) core.Module {
	return core.Module{
		ID:    "php_sqlserver",
		Grupo: core.GrupoDesenvolvimento,
		Title: "PHP e SQL Server",
		Desc:  "PHP e Composer pelos repositórios oficiais e, pelo AUR, as ferramentas do SQL Server (msodbcsql e mssql-tools) e as extensões sqlsrv/pdo_sqlsrv (php-sqlsrv)",
		Run:   func(c *core.Ctx) error { return instalarPHPSQLServer(c, pins) },
	}
}

// Mise instala o mise e o ativa no shell.
func Mise() core.Module {
	return core.Module{
		ID:    "mise",
		Grupo: core.GrupoDesenvolvimento,
		Title: "mise",
		Desc:  "Gerenciador de versões de ferramentas (Node, pnpm, Rust...) pelo pacote dos repositórios oficiais, ativado no .zshrc e no .bashrc",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o mise pelos repositórios oficiais...")
			err := step(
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
//
// Sem repositório oficial para o Arch: fica o instalador nativo da
// Anthropic, que se atualiza sozinho em ~/.local/bin.
func ClaudeCode() core.Module {
	return core.Module{
		ID:    "claude_code",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Claude Code",
		Desc:  "CLI oficial da Anthropic para desenvolvimento assistido por IA no terminal, pelo instalador oficial (sem repositório para o Arch), com a configuração de ./Claude copiada para ~/.claude",
		Run: func(c *core.Ctx) error {
			return dev.InstalarClaudeCode(c, func() error {
				c.Log.Warnf("A Anthropic não publica repositório para o Arch: usando o instalador oficial (curl | bash), que não tem assinatura conferida aqui.")
				if err := pacotes.Garantir(c, "curl", "curl"); err != nil {
					return err
				}
				return c.AsUser(`curl -fsSL https://claude.ai/install.sh | bash`)
			})
		},
	}
}

// Docker instala o Docker pelos repositórios oficiais.
//
// O podman-docker, que é só o comando docker apontando para o Podman, conflita
// com o pacote docker (o Podman fica).
func Docker() core.Module {
	return core.Module{
		ID:    "docker",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Docker",
		Desc:  "Docker Engine, Buildx e Compose v2 (docker compose) pelos repositórios oficiais; o usuário entra no grupo docker (equivale a acesso root)",
		Run: func(c *core.Ctx) error {
			return dev.InstalarDocker(c, dev.Docker{
				Pacotes:   []string{"docker", "docker-buildx", "docker-compose"},
				Conflitos: []string{"podman-docker"},
				Remover:   []string{"pacman", "-R", "--noconfirm"},
				Manter:    []string{"pacman", "-D", "--asexplicit"},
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
		Desc:  "Go pelo pacote go dos repositórios oficiais",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Go...")
			if err := c.Pacotes.Instalar(c, nil, "go"); err != nil {
				return err
			}
			c.Log.Successf("Go instalado.")
			return nil
		},
	}
}
