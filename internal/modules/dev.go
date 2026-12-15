package modules

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/runner"
)

var rust = Module{
	ID:    "rust",
	Grupo: GrupoDesenvolvimento,
	Title: "Rust, eza, topgrade e cargo-update",
	Desc:  "Rust stable pelo mise e compilação de eza, topgrade e cargo-update (cargo install-update, usado pelo topgrade para atualizar o que veio do cargo) via cargo",
	Deps:  []string{"mise"},
	// O cargo-update compila com libgit2/libcurl/libssh2 (embutidos se
	// faltarem no sistema), o que exige CMake, pkg-config e os cabeçalhos do
	// OpenSSL.
	Run: func(c *Ctx) error {
		return instalarRust(c, "build-essential", "cmake", "pkg-config", "libssl-dev")
	},
	Arch: &Variante{
		Run: func(c *Ctx) error {
			return instalarRust(c, "base-devel", "cmake", "pkgconf", "openssl")
		},
	},
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			return instalarRust(c, "gcc", "gcc-c++", "make", "cmake", "pkgconf-pkg-config", "openssl-devel")
		},
	},
	Silverblue: &Variante{Box: true},
}

func instalarRust(c *Ctx, buildPkgs ...string) error {
	c.Log.Infof("Instalando o Rust pelo mise e compilando eza/topgrade/cargo-update via cargo...")
	err := step(
		func() error { return install(c, buildPkgs...) },
		func() error {
			return c.AsUser(`set -e
mise use -g rust@stable
mise exec -- cargo install --locked eza topgrade cargo-update
`)
		},
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Rust (mise), eza, topgrade e cargo-update instalados para %s.", c.User)
	return nil
}

var gitGCM = Module{
	ID:    "git_gcm",
	Grupo: GrupoDesenvolvimento,
	Title: "Git Credential Manager",
	Desc:  "Instala o Git Credential Manager (última release, com SHA-256 conferido) como credential helper do Git, guardando as credenciais no chaveiro do GNOME",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando o Git Credential Manager...")
		asset, err := latestReleaseAsset(c, "git-ecosystem/git-credential-manager", gcmDeb)
		if err != nil {
			return err
		}
		gcm := c.Temp("gcm.deb")
		err = step(
			func() error { return downloadAsset(c, asset, gcm) },
			func() error { return install(c, "git", gcm) },
			func() error {
				return c.AsUser(`git-credential-manager configure && git config --global credential.credentialStore secretservice`)
			},
		)
		if err != nil {
			return err
		}
		c.Log.Successf("Git Credential Manager instalado e configurado para %s.", c.User)
		return nil
	},
	Arch: &Variante{
		Run: instalarGCMTarball,
	},
	Fedora: &Variante{
		Run: instalarGCMTarball,
	},
	Silverblue: &Variante{Box: true},
}

// gcmDir é onde o .tar.gz do GCM é extraído: o mesmo layout do .deb
// (/usr/local/share/gcm-core, com o link em /usr/local/bin), em vez do
// "tar -C /usr/local/bin" das instruções, que espalharia as bibliotecas .so
// e o NOTICE no /usr/local/bin.
const gcmDir = "/usr/local/share/gcm-core"

// instalarGCMTarball: não há RPM do GCM; a release publica o .tar.gz.
func instalarGCMTarball(c *Ctx) error {
	c.Log.Infof("Instalando o Git Credential Manager...")
	asset, err := latestReleaseAsset(c, "git-ecosystem/git-credential-manager", gcmTarGz)
	if err != nil {
		return err
	}
	tgz := c.Temp("gcm.tar.gz")
	err = step(
		func() error { return downloadAsset(c, asset, tgz) },
		func() error { return install(c, "git") },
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

// O Podman roda sem daemon e sem root: não há grupo com poder de root como o
// "docker", mas o usuário precisa de uma faixa de UIDs/GIDs subordinados
// (/etc/subuid e /etc/subgid) para o modo rootless.
var podman = Module{
	ID:    "podman",
	Grupo: GrupoDesenvolvimento,
	Title: "Podman",
	Desc:  "Podman e podman-compose pelos repositórios do Ubuntu (sem daemon e sem root); o usuário recebe faixas de subuid/subgid se ainda não tiver, e imagens sem registry (ex.: \"nginx\") vêm do Docker Hub",
	Run: func(c *Ctx) error {
		return instalarPodman(c, "podman", "podman-compose", "uidmap")
	},
	Arch: &Variante{
		Desc: "Podman e podman-compose pelos repositórios oficiais (sem daemon e sem root); o usuário recebe faixas de subuid/subgid se ainda não tiver, e imagens sem registry (ex.: \"nginx\") vêm do Docker Hub",
		Run: func(c *Ctx) error {
			return instalarPodman(c, "podman", "podman-compose")
		},
	},
	// O newuidmap/newgidmap do Fedora já vêm no shadow-utils.
	Fedora: &Variante{
		Desc: "Podman e podman-compose pelos repositórios do Fedora (sem daemon e sem root); o usuário recebe faixas de subuid/subgid se ainda não tiver, e imagens sem registry (ex.: \"nginx\") vêm do Docker Hub",
		Run: func(c *Ctx) error {
			return instalarPodman(c, "podman", "podman-compose")
		},
	},
	// O Podman já vem na imagem do Silverblue.
	Silverblue: &Variante{
		Desc: "Configura o Podman que vem no Silverblue (rootless: faixas de subuid/subgid, se faltarem, e imagens sem registry do Docker Hub) e, na box " + nomeBox + ", o podman-compose usando o Podman do host",
		Run:  configurarPodmanSilverblue,
	},
}

func instalarPodman(c *Ctx, pkgs ...string) error {
	c.Log.Infof("Instalando o Podman e o podman-compose...")
	if err := install(c, pkgs...); err != nil {
		return err
	}
	if err := configurarPodman(c); err != nil {
		return err
	}
	c.Log.Successf("Podman e podman-compose instalados para %s (rootless).", c.User)
	return nil
}

// configurarPodman dá ao usuário as faixas de subuid/subgid e faz os nomes
// curtos de imagem virem do Docker Hub.
func configurarPodman(c *Ctx) error {
	err := step(
		func() error { return garantirSubIDs(c, "/etc/subuid") },
		func() error { return garantirSubIDs(c, "/etc/subgid") },
		func() error { return c.MkdirAll("/etc/containers/registries.conf.d", 0o755) },
		func() error {
			return c.WriteFile("/etc/containers/registries.conf.d/50-post-install.conf",
				"# Nomes curtos de imagem (ex.: \"nginx\", comuns em compose.yaml) vêm do Docker Hub — post-install\n"+
					"unqualified-search-registries = [\"docker.io\"]\n", 0o644)
		},
	)
	if err != nil {
		return err
	}
	// Aplica as faixas novas a um armazenamento que já exista.
	if err := c.AsUser(`podman system migrate`); err != nil {
		c.Log.Warnf("Falha no 'podman system migrate': %v", err)
	}
	return nil
}

// tamanhoSubID é o tamanho padrão de faixa do useradd (SUB_UID_COUNT).
const tamanhoSubID = 65536

// garantirSubIDs dá ao usuário uma faixa em /etc/subuid ou /etc/subgid. O
// adduser já faz isso para contas locais; contas de domínio (AD/LDAP) não
// passam por ele e ficam sem faixa, e o usermod não as altera.
func garantirSubIDs(c *Ctx, arquivo string) error {
	uid, err := c.Output("id", "-u", c.User)
	if err != nil {
		return err
	}
	conteudo, err := c.ReadFile(arquivo)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	linha, falta := faixaSubID(string(conteudo), c.User, strings.TrimSpace(uid))
	if !falta {
		return nil
	}
	c.Log.Infof("Criando a faixa de IDs subordinados de %s em %s (%s).", c.User, arquivo, strings.TrimSpace(linha))
	return c.AppendFile(arquivo, linha)
}

// faixaSubID devolve a linha a acrescentar ao /etc/subuid (ou subgid) e se ela
// falta: o usuário (por nome ou UID) sem faixa recebe a primeira livre depois
// das existentes, começando em 100000 como o useradd.
func faixaSubID(conteudo, user, uid string) (string, bool) {
	inicio := 100000
	for _, l := range strings.Split(conteudo, "\n") {
		campos := strings.Split(strings.TrimSpace(l), ":")
		if len(campos) != 3 {
			continue
		}
		if campos[0] == user || campos[0] == uid {
			return "", false
		}
		ini, err1 := strconv.Atoi(campos[1])
		n, err2 := strconv.Atoi(campos[2])
		if err1 == nil && err2 == nil && ini+n > inicio {
			inicio = ini + n
		}
	}
	return fmt.Sprintf("%s:%d:%d\n", user, inicio, tamanhoSubID), true
}

var vscode = Module{
	ID:    "vscode",
	Grupo: GrupoDesenvolvimento,
	Title: "Visual Studio Code",
	Desc:  "VSCode pelo repositório oficial da Microsoft",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando o VSCode pelo repositório da Microsoft...")
		asc := c.Temp("microsoft.asc")
		err := step(
			func() error { return c.Download("https://packages.microsoft.com/keys/microsoft.asc", asc) },
			func() error { return c.VerifyKey(asc, fprMicrosoft) },
			func() error { return c.MkdirAll("/etc/apt/keyrings", 0o755) },
			func() error {
				return c.Run("gpg", "--batch", "--yes", "--dearmor", "-o", "/etc/apt/keyrings/packages.microsoft.gpg", asc)
			},
			func() error {
				return c.WriteFile("/etc/apt/sources.list.d/vscode.list",
					"deb [arch=amd64,arm64,armhf signed-by=/etc/apt/keyrings/packages.microsoft.gpg] https://packages.microsoft.com/repos/code stable main\n", 0o644)
			},
			func() error { return c.Run("apt", "update") },
			func() error { return install(c, "code") },
		)
		if err != nil {
			return err
		}
		c.Log.Successf("VSCode instalado.")
		return nil
	},
	// O VSCode da Microsoft (com o marketplace oficial) só está no AUR; o
	// "code" dos repositórios do Arch é o Code - OSS.
	Arch: &Variante{
		Desc: "VSCode da Microsoft pelo AUR (visual-studio-code-bin, com o paru)",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando o VSCode pelo AUR...")
			if err := instalarAUR(c, "visual-studio-code-bin"); err != nil {
				return err
			}
			c.Log.Successf("VSCode instalado.")
			return nil
		},
	},
	Fedora: &Variante{
		Run: instalarVSCodeRPM,
	},
	// Na box, exportado para o menu de apps e como o comando "code" do host.
	Silverblue: &Variante{
		Desc: "VSCode pelo repositório oficial da Microsoft, na box " + nomeBox + ", exportado para o menu de apps e como o comando code do host",
		Box:  true,
		Run: func(c *Ctx) error {
			return step(func() error { return instalarVSCodeRPM(c) }, func() error { return exportarVSCode(c) })
		},
	},
}

// instalarVSCodeRPM segue https://code.visualstudio.com/docs/setup/linux
// (RHEL/Fedora): a mesma chave da Microsoft do Ubuntu, conferida antes.
func instalarVSCodeRPM(c *Ctx) error {
	c.Log.Infof("Instalando o VSCode pelo repositório da Microsoft...")
	err := step(
		func() error {
			chave, err := repo.InstalarChaveRPM(c, "https://packages.microsoft.com/keys/microsoft.asc", "microsoft.asc", fprMicrosoft)
			if err != nil {
				return err
			}
			return repo.RepoRPM(c, "vscode", "Visual Studio Code", "https://packages.microsoft.com/yumrepos/vscode", chave)
		},
		func() error { return install(c, "code") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("VSCode instalado.")
	return nil
}

var golang = Module{
	ID:    "go",
	Grupo: GrupoDesenvolvimento,
	Title: "Go",
	Desc:  "Go pelo pacote golang do Ubuntu",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando o Go...")
		if err := install(c, "golang"); err != nil {
			return err
		}
		c.Log.Successf("Go instalado.")
		return nil
	},
	Arch: &Variante{
		Desc: "Go pelo pacote go dos repositórios oficiais",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando o Go...")
			if err := install(c, "go"); err != nil {
				return err
			}
			c.Log.Successf("Go instalado.")
			return nil
		},
	},
	Fedora:     &Variante{Desc: "Go pelo pacote golang do Fedora"},
	Silverblue: &Variante{Desc: "Go pelo pacote golang do Fedora, na box " + nomeBox, Box: true},
}

// scriptNode instala o Node LTS e o pnpm pelo mise e tira dos rc a
// inicialização do fnm que versões anteriores escreviam.
const scriptNode = `set -e
mise use -g node@lts pnpm@latest

for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    [ -f "$rc" ] || continue
    sed -i -e '/^# fnm (Node) — post-install$/d' \
        -e '/^export PATH="\$HOME\/\.local\/share\/fnm:\$PATH"$/d' \
        -e '/^eval "\$(fnm env --shell [a-z]*)"$/d' "$rc"
done
`

var node = Module{
	ID:    "node",
	Grupo: GrupoDesenvolvimento,
	Title: "Node.js e pnpm (mise)",
	Desc:  "Node LTS e pnpm pelo mise, para o usuário",
	Deps:  []string{"mise"},
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando o Node LTS e o pnpm pelo mise para %s...", c.User)
		if err := c.AsUser(scriptNode); err != nil {
			return err
		}
		c.Log.Successf("Node LTS e pnpm instalados pelo mise para %s.", c.User)
		return nil
	},
	Arch:       &Variante{},
	Fedora:     &Variante{},
	Silverblue: &Variante{Box: true},
}

var phpSQLServer = Module{
	ID:    "php_sqlserver",
	Grupo: GrupoDesenvolvimento,
	Title: "PHP e SQL Server",
	Desc:  "PHP, Composer, as ferramentas do SQL Server (msodbcsql18 e mssql-tools18, pelo repositório da Microsoft) e as extensões sqlsrv/pdo_sqlsrv via PECL",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando PHP, Composer e as ferramentas do SQL Server...")
		err := step(
			func() error { return repoMicrosoftUbuntu(c) },
			func() error { return c.Run("apt", "update") },
			func() error { return install(c, "php", "composer", "php-dev", "php-xml", "php-pear") },
			func() error {
				return installEnv(c, []string{"ACCEPT_EULA=Y"}, "msodbcsql18", "mssql-tools18", "unixodbc-dev")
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
	Arch: &Variante{
		Desc: "PHP e Composer pelos repositórios oficiais e, pelo AUR, as ferramentas do SQL Server (msodbcsql e mssql-tools) e as extensões sqlsrv/pdo_sqlsrv (php-sqlsrv)",
		Run:  instalarPHPSQLServerArch,
	},
	Fedora: &Variante{
		Desc: "PHP, Composer, as ferramentas do SQL Server (msodbcsql18 e mssql-tools18, pelo repositório da Microsoft para o RHEL) e as extensões sqlsrv/pdo_sqlsrv via PECL",
		Run:  instalarPHPSQLServerFedora,
	},
	Silverblue: &Variante{Box: true},
}

// Repositório "prod" da Microsoft no Ubuntu, como o packages-microsoft-prod.deb
// o configura (mesmo arquivo e mesma linha), mas com a chave conferida.
const (
	microsoftProdList  = "/etc/apt/sources.list.d/microsoft-prod.list"
	microsoftProdChave = "/etc/apt/keyrings/microsoft-prod.asc"
)

// repoMicrosoftUbuntu configura o repositório "prod" da Microsoft. Antes, o
// packages-microsoft-prod.deb era baixado e instalado com dpkg -i sem
// nenhuma verificação: quem adulterasse o download ganhava root e um
// repositório confiável. Agora a chave é conferida pelo fingerprint, como
// nos outros repositórios. A chave é a mesma do .deb de cada versão: a de
// 2025 a partir do Ubuntu 26.04 (as versões são "AA.MM", a comparação como
// texto basta). Se o packages-microsoft-prod já estiver instalado (de uma
// execução anterior ou feito à mão), fica como está: removê-lo levaria
// junto, no 22.04, a chave em /etc/apt/trusted.gpg.d de que outros
// repositórios da Microsoft configurados à mão podem depender.
func repoMicrosoftUbuntu(c *Ctx) error {
	if pacoteInstalado(c, "packages-microsoft-prod") {
		c.Log.Infof("Repositório da Microsoft já configurado pelo packages-microsoft-prod: mantendo.")
		return nil
	}
	url, fpr := "https://packages.microsoft.com/keys/microsoft.asc", fprMicrosoft
	if c.Sys.MSRepoVersion >= "26.04" {
		url, fpr = "https://packages.microsoft.com/keys/microsoft-2025.asc", fprMicrosoft2025
	}
	return step(
		func() error { return repo.InstalarChaveAPT(c, url, microsoftProdChave, fpr) },
		func() error {
			return c.WriteFile(microsoftProdList, "deb [arch=amd64,arm64,armhf signed-by="+microsoftProdChave+"] https://packages.microsoft.com/ubuntu/"+
				c.Sys.MSRepoVersion+"/prod "+c.Sys.MSRepoCodename+" main\n", 0o644)
		},
	)
}

// instalarPHPSQLServerFedora: a Microsoft não publica o msodbcsql18 e o
// mssql-tools18 para o Fedora; os do RHEL (versão em c.Sys.MSRepoVersion,
// de versoes.go) costumam funcionar. O repositório do RHEL 10 é assinado
// com a chave de 2025 e confere também os metadados (repo_gpgcheck).
func instalarPHPSQLServerFedora(c *Ctx) error {
	c.Log.Infof("Instalando PHP, Composer e as ferramentas do SQL Server...")
	rhel := c.Sys.MSRepoVersion
	c.Log.Warnf("A Microsoft não publica o msodbcsql18/mssql-tools18 para o Fedora: usando o repositório do RHEL %s, que costuma funcionar.", rhel)
	err := step(
		func() error {
			chave, err := repo.InstalarChaveRPM(c, "https://packages.microsoft.com/keys/microsoft-2025.asc", "microsoft-2025.asc", fprMicrosoft2025)
			if err != nil {
				return err
			}
			return repo.RepoRPM(c, "mssql-release", "Microsoft Production (RHEL "+rhel+")",
				"https://packages.microsoft.com/rhel/"+rhel+"/prod/", chave, "repo_gpgcheck=1")
		},
		func() error { return install(c, "php", "php-cli", "php-devel", "php-pear", "php-xml", "composer") },
		func() error {
			return installEnv(c, []string{"ACCEPT_EULA=Y"}, "msodbcsql18", "mssql-tools18", "unixODBC-devel")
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

// perfilMssqlTools põe as ferramentas do SQL Server no PATH. O mssql-tools
// do AUR instala em /opt/mssql-tools (a 17) ou /opt/mssql-tools18.
const perfilMssqlTools = `for d in /opt/mssql-tools18/bin /opt/mssql-tools/bin; do
    [ -d "$d" ] && PATH="$PATH:$d"
done
export PATH
`

// instalarPHPSQLServerArch: o PHP e o Composer vêm dos repositórios
// oficiais; o driver ODBC, as ferramentas e as extensões (php-sqlsrv, que
// compila a sqlsrv e a pdo_sqlsrv) só existem no AUR. As extensões são
// ativadas em /etc/php/conf.d só se o PHP ainda não as carregar (o pacote do
// AUR pode já trazer o .ini).
func instalarPHPSQLServerArch(c *Ctx) error {
	c.Log.Infof("Instalando PHP, Composer e as ferramentas do SQL Server...")
	err := step(
		func() error { return install(c, "php", "composer", "unixodbc") },
		func() error { return instalarAUR(c, "msodbcsql", "mssql-tools", "php-sqlsrv") },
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

// scriptRuby instala o Ruby pelo mise e o Bundler e o Jekyll como gems dele.
// O ~/.default-gems faz o mise reinstalá-las em cada Ruby novo. Tira dos rc o
// GEM_HOME que versões anteriores escreviam: ele desviaria as gems do Ruby do
// mise para a pasta antiga.
const scriptRuby = `set -e
for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    [ -f "$rc" ] || continue
    sed -i -e '/^# Gems do Ruby na home do usuário (gem\/bundle sem sudo) — post-install$/d' \
        -e '/^export GEM_HOME="\$HOME\/\.local\/share\/gem"$/d' \
        -e '/^export PATH="\$GEM_HOME\/bin:\$PATH"$/d' "$rc"
done
unset GEM_HOME

for gem in bundler jekyll; do
    grep -qxF "$gem" "$HOME/.default-gems" 2>/dev/null || echo "$gem" >> "$HOME/.default-gems"
done

mise use -g ruby@latest
mise exec -- gem install --no-document bundler jekyll
mise exec -- bundle config set --global path vendor/bundle
`

var ruby = Module{
	ID:    "ruby",
	Grupo: GrupoDesenvolvimento,
	Title: "Ruby, Bundler e Jekyll",
	Desc:  "Ruby pelo mise (compilado na máquina) e, como gems dele, Bundler e Jekyll; o Bundler instala as gems de cada projeto em vendor/bundle",
	Deps:  []string{"mise"},
	// O que o ruby-build (usado pelo mise) pede em cada distribuição; também
	// serve às gems nativas.
	Run: func(c *Ctx) error {
		return instalarRuby(c, "build-essential", "autoconf", "patch", "libssl-dev", "libyaml-dev", "libreadline-dev",
			"zlib1g-dev", "libgmp-dev", "libncurses-dev", "libffi-dev", "libgdbm-dev", "uuid-dev")
	},
	// A lista da wiki do ruby-build para o Arch.
	Arch: &Variante{
		Run: func(c *Ctx) error {
			return instalarRuby(c, "base-devel", "rust", "libffi", "libyaml", "openssl", "zlib")
		},
	},
	// A lista da wiki do ruby-build para o Fedora (zlib-ng-compat-devel do 40
	// em diante), mais gmp e uuid como no Ubuntu.
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			return instalarRuby(c, "autoconf", "gcc", "patch", "make", "bzip2", "openssl-devel", "libyaml-devel",
				"libffi-devel", "readline-devel", "zlib-ng-compat-devel", "gdbm-devel", "ncurses-devel", "perl-FindBin",
				"gmp-devel", "libuuid-devel")
		},
	},
	Silverblue: &Variante{Box: true},
}

func instalarRuby(c *Ctx, pkgs ...string) error {
	c.Log.Infof("Instalando as dependências de compilação do Ruby...")
	if err := install(c, pkgs...); err != nil {
		return err
	}

	c.Log.Infof("Instalando Ruby, Bundler e Jekyll pelo mise para %s (o Ruby é compilado; leva alguns minutos)...", c.User)
	// "path vendor/bundle" (global, em ~/.bundle/config): o bundle install
	// de cada projeto grava as gems dentro do próprio projeto. O Jekyll já
	// ignora vendor/ no build, e o .gitignore do "jekyll new" também.
	if err := c.AsUser(scriptRuby); err != nil {
		return err
	}
	c.Log.Successf("Ruby (mise), Bundler e Jekyll instalados para %s (projetos em vendor/bundle).", c.User)
	return nil
}

// O mise vem do repositório oficial dele: pelo extrepo no Ubuntu 22.04 e
// 24.04, e pela PPA jdxcode/mise do 26.04 em diante, como manda a
// documentação (https://mise.jdx.dev/installing-mise.html). No Mint e no
// Zorin com base anterior à 26.04, o extrepo não reconhece a distribuição
// (ele procura os dados pelo ID do os-release), então o repositório APT
// entra direto, como a mesma documentação mostra para o apt.
var mise = Module{
	ID:    "mise",
	Grupo: GrupoDesenvolvimento,
	Title: "mise",
	Desc:  "Gerenciador de versões de ferramentas (Node, pnpm, Ruby, Rust...) pelo repositório oficial, ativado no .zshrc e no .bashrc",
	Run: func(c *Ctx) error {
		var passos []func() error
		switch {
		case misePelaPPA(c.Sys.UbuntuVersion):
			c.Log.Infof("Instalando o mise pela PPA jdxcode/mise...")
			passos = []func() error{
				func() error { return garantir(c, "add-apt-repository", "software-properties-common") },
				func() error { return c.Run("add-apt-repository", "-y", "ppa:jdxcode/mise") },
			}
		case c.Sys.Derivado():
			c.Log.Infof("Instalando o mise pelo repositório APT oficial...")
			passos = []func() error{
				func() error {
					return repo.InstalarChaveAPT(c, "https://mise.jdx.dev/gpg-key.pub", miseKeyring, fprMise)
				},
				func() error {
					return c.WriteFile("/etc/apt/sources.list.d/mise.list",
						"deb [signed-by="+miseKeyring+" arch="+c.Sys.Arch+"] https://mise.jdx.dev/deb stable main\n", 0o644)
				},
			}
		default:
			c.Log.Infof("Instalando o mise pelo extrepo...")
			passos = []func() error{
				func() error { return install(c, "extrepo") },
				func() error { return c.Run("extrepo", "enable", "mise") },
			}
		}
		err := step(append(passos,
			func() error { return c.Run("apt", "update") },
			func() error { return install(c, "mise") },
			func() error { return c.AsUser(scriptMise) },
		)...)
		if err != nil {
			return err
		}
		c.Log.Successf("mise instalado e ativado no shell de %s.", c.User)
		return nil
	},
	Arch: &Variante{
		Desc: "Gerenciador de versões de ferramentas (Node, pnpm, Ruby, Rust...) pelo pacote dos repositórios oficiais, ativado no .zshrc e no .bashrc",
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando o mise pelos repositórios oficiais...")
			err := step(
				func() error { return install(c, "mise") },
				func() error { return c.AsUser(scriptMise) },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("mise instalado e ativado no shell de %s.", c.User)
			return nil
		},
	},
	// https://mise.jdx.dev/installing-mise.html: o repositório RPM oficial
	// (mise.jdx.dev/rpm/mise.repo), com a chave conferida antes.
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			c.Log.Infof("Instalando o mise pelo repositório RPM oficial...")
			err := step(
				func() error {
					chave, err := repo.InstalarChaveRPM(c, "https://mise.jdx.dev/gpg-key.pub", "mise.asc", fprMise)
					if err != nil {
						return err
					}
					return repo.RepoRPM(c, "mise", "mise", "https://mise.jdx.dev/rpm", chave)
				},
				func() error { return install(c, "mise") },
				func() error { return c.AsUser(scriptMise) },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("mise instalado e ativado no shell de %s.", c.User)
			return nil
		},
	},
	// Na box, a ativação vai para o .zshrc/.bashrc da home dela.
	Silverblue: &Variante{
		Desc: "Gerenciador de versões de ferramentas (Node, pnpm, Ruby, Rust...) pelo repositório oficial, na box " + nomeBox + ", ativado no .zshrc e no .bashrc dela",
		Box:  true,
	},
}

// miseKeyring é a chave do repositório APT do mise (no Mint e no Zorin).
const miseKeyring = "/etc/apt/keyrings/mise-archive-keyring.asc"

// scriptMise ativa o mise no .zshrc e no .bashrc (uma vez só). Roda depois
// do módulo shell, porque o instalador do Oh My Zsh troca o ~/.zshrc.
const scriptMise = `for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    [ -f "$rc" ] || continue
    sh=$(basename "$rc" rc | tr -d .)
    grep -qF 'mise activate' "$rc" || printf '\n# mise (Node, pnpm, Ruby, Rust) — post-install\neval "$(mise activate %s)"\n' "$sh" >> "$rc"
done
`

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

var claudeCode = Module{
	ID:    "claude_code",
	Grupo: GrupoDesenvolvimento,
	Title: "Claude Code",
	Desc:  "CLI oficial da Anthropic para desenvolvimento assistido por IA no terminal, pelo repositório apt assinado da Anthropic, com a configuração de ./Claude copiada para ~/.claude",
	Run: func(c *Ctx) error {
		return instalarClaudeCode(c, func() error {
			return step(
				func() error {
					return repo.InstalarChaveAPT(c, "https://downloads.claude.ai/keys/claude-code.asc", "/etc/apt/keyrings/claude-code.asc", fprClaudeCode)
				},
				func() error {
					return c.WriteFile("/etc/apt/sources.list.d/claude-code.list",
						"deb [signed-by=/etc/apt/keyrings/claude-code.asc] https://downloads.claude.ai/claude-code/apt/stable stable main\n", 0o644)
				},
				func() error { return c.Run("apt", "update") },
				func() error { return install(c, "claude-code") },
			)
		})
	},
	// Sem repositório oficial para o Arch: fica o instalador nativo da
	// Anthropic, que se atualiza sozinho em ~/.local/bin.
	Arch: &Variante{
		Desc: "CLI oficial da Anthropic para desenvolvimento assistido por IA no terminal, pelo instalador oficial (sem repositório para o Arch), com a configuração de ./Claude copiada para ~/.claude",
		Run: func(c *Ctx) error {
			return instalarClaudeCode(c, func() error {
				c.Log.Warnf("A Anthropic não publica repositório para o Arch: usando o instalador oficial (curl | bash), que não tem assinatura conferida aqui.")
				if err := garantir(c, "curl", "curl"); err != nil {
					return err
				}
				return c.AsUser(`curl -fsSL https://claude.ai/install.sh | bash`)
			})
		},
	},
	Fedora: &Variante{
		Desc: "CLI oficial da Anthropic para desenvolvimento assistido por IA no terminal, pelo repositório dnf assinado da Anthropic, com a configuração de ./Claude copiada para ~/.claude",
		Run: func(c *Ctx) error {
			return instalarClaudeCode(c, func() error {
				return step(
					func() error {
						chave, err := repo.InstalarChaveRPM(c, "https://downloads.claude.ai/keys/claude-code.asc", "claude-code.asc", fprClaudeCode)
						if err != nil {
							return err
						}
						return repo.RepoRPM(c, "claude-code", "Claude Code", "https://downloads.claude.ai/claude-code/rpm/stable", chave)
					},
					func() error { return install(c, "claude-code") },
				)
			})
		},
	},
	Silverblue: &Variante{Box: true},
}

// instalarClaudeCode instala o Claude Code com instalar e copia a
// configuração. Antes era sempre o "curl | bash" do instalador nativo, sem
// nada conferido; agora, onde há repositório oficial assinado (apt e dnf,
// canal stable, chave conferida pelo fingerprint), é por ele. Quem já tem
// o instalador nativo (~/.local/bin/claude, que se atualiza sozinho) fica
// com ele: as duas instalações juntas só confundiriam o PATH.
func instalarClaudeCode(c *Ctx, instalar func() error) error {
	c.Log.Infof("Instalando o Claude Code...")
	// Na box do Silverblue, a home é a mesma do host: consulta por ele.
	hc := c.NoHost()
	home, err := usuario.Home(hc)
	if err != nil {
		return err
	}
	if nativo := filepath.Join(home, ".local/bin/claude"); hc.FileExists(nativo) {
		c.Log.Infof("Claude Code já instalado pelo instalador nativo (%s, que se atualiza sozinho): mantendo.", nativo)
	} else if err := instalar(); err != nil {
		return err
	} else {
		c.Log.Successf("Claude Code instalado para %s.", c.User)
	}
	return copiarConfigClaude(c)
}

// scriptCopiarClaude define copiar ORIGEM RELATIVO, que copia um arquivo
// para ~/.claude/RELATIVO. Um arquivo diferente que já esteja lá vai antes
// para um backup com a data; um igual é só regravado.
const scriptCopiarClaude = `set -e
ts=$(date +%Y%m%d-%H%M%S)
copiar() {
  dst="$HOME/.claude/$2"
  mkdir -p "$(dirname "$dst")"
  if [ -e "$dst" ] && ! cmp -s "$1" "$dst"; then
    mv "$dst" "$dst.bak-$ts"
    echo "Backup do anterior: $dst.bak-$ts"
  fi
  cp "$1" "$dst"
}
`

// copiarConfigClaude copia o conteúdo de ClaudeDir (menos o README.md da
// raiz) para ~/.claude do usuário alvo, mantendo as subpastas. No
// Silverblue, roda na box (a home dela), lendo os arquivos do host por
// /run/host.
func copiarConfigClaude(c *Ctx) error {
	arquivos := arquivosClaude(c)
	if len(arquivos) == 0 {
		c.Log.Warnf("Nenhum arquivo em %s — pulando a configuração do Claude Code.", c.ClaudeDir)
		return nil
	}
	c.Log.Infof("Copiando a configuração de %s para ~/.claude...", c.ClaudeDir)
	var b strings.Builder
	b.WriteString(scriptCopiarClaude)
	for _, rel := range arquivos {
		origem := c.CaminhoDoHost(filepath.Join(c.ClaudeDir, rel))
		fmt.Fprintf(&b, "copiar %s %s\n", shQuote(origem), shQuote(rel))
	}
	if err := c.AsUser(b.String()); err != nil {
		return err
	}
	c.Log.Successf("Configuração do Claude Code copiada (%d arquivo(s)).", len(arquivos))
	return nil
}

// arquivosClaude lista, relativos a ClaudeDir, os arquivos comuns a copiar
// (sem links e sem o README.md da raiz), sempre lidos do host.
func arquivosClaude(c *Ctx) []string {
	if c.ClaudeDir == "" {
		return nil
	}
	var out []string
	_ = c.NoHost().WalkDir(c.ClaudeDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(c.ClaudeDir, p)
		if err != nil || rel == "README.md" {
			return nil
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return out
}

// O deploy-dev se instala sozinho (install copia para ~/.local/bin e põe a
// pasta no PATH) e depois se atualiza sozinho a partir das releases.
var deployDev = Module{
	ID:    "deploy_dev",
	Grupo: GrupoDesenvolvimento,
	Title: "deploy-dev",
	Desc:  "CLI do deploy-tools que gera e valida o workflow de deploy dos projetos (github.com/vinicgobbi/deploy-tools)",
	Run: func(c *Ctx) error {
		c.Log.Infof("Instalando o deploy-dev (última release do deploy-tools)...")
		const repo = "vinicgobbi/deploy-tools"
		bin, err := latestReleaseAsset(c, repo, func(n string) bool { return n == "deploy-dev-linux-amd64" })
		if err != nil {
			return err
		}
		sum, err := latestReleaseAsset(c, repo, func(n string) bool { return n == "deploy-dev-linux-amd64.sha256" })
		if err != nil {
			return err
		}
		dest := c.Temp("deploy-dev-linux-amd64")
		if err := downloadAsset(c, bin, dest); err != nil {
			return err
		}
		if !c.DryRun {
			if err := conferirSHA256(c, sum.URL, dest); err != nil {
				return err
			}
		}
		// O binário baixado é do root; o usuário copia para um temporário
		// dele para poder marcar como executável.
		if err := c.AsUser(`set -e
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
install -m 0755 ` + shQuote(dest) + ` "$dir/deploy-dev"
"$dir/deploy-dev" install --add-to-path
`); err != nil {
			return err
		}
		c.Log.Successf("deploy-dev instalado em ~/.local/bin para %s.", c.User)
		return nil
	},
	Arch:       &Variante{},
	Fedora:     &Variante{},
	Silverblue: &Variante{Box: true},
}

// conferirSHA256 compara o arquivo com o .sha256 publicado na release
// (formato do sha256sum: "<hash>  <nome>").
func conferirSHA256(c *Ctx, sumURL, arquivo string) error {
	body, err := c.Get(sumURL, 30*time.Second)
	if err != nil {
		return err
	}
	campos := strings.Fields(string(body))
	if len(campos) == 0 {
		return errorf("arquivo de SHA-256 vazio: %s", sumURL)
	}
	return runner.VerifySHA256(arquivo, campos[0])
}

// releaseAsset é um arquivo de uma release do GitHub. SHA256 vem do campo
// "digest" que o GitHub calcula no upload (vazio em releases antigas).
type releaseAsset struct {
	Name   string
	URL    string
	SHA256 string
}

// latestReleaseAsset devolve o primeiro asset da última release de um
// repositório do GitHub que satisfaça match.
func latestReleaseAsset(c *Ctx, repo string, match func(name string) bool) (releaseAsset, error) {
	body, err := c.Get("https://api.github.com/repos/"+repo+"/releases/latest", 30*time.Second)
	if err != nil {
		return releaseAsset{}, err
	}
	var rel struct {
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return releaseAsset{}, err
	}
	for _, a := range rel.Assets {
		if match(a.Name) {
			sha, _ := strings.CutPrefix(a.Digest, "sha256:")
			return releaseAsset{Name: a.Name, URL: a.URL, SHA256: sha}, nil
		}
	}
	return releaseAsset{}, errorf("nenhum asset compatível na última release de %s", repo)
}

// downloadAsset baixa um asset de release conferindo o SHA-256 publicado
// pelo GitHub, quando houver.
func downloadAsset(c *Ctx, a releaseAsset, dest string) error {
	if a.SHA256 == "" {
		c.Log.Warnf("%s não tem SHA-256 publicado na release: baixando sem conferência de integridade.", a.Name)
		return c.Download(a.URL, dest)
	}
	return c.DownloadVerified(a.URL, dest, a.SHA256)
}

func gcmDeb(name string) bool {
	return strings.HasSuffix(name, ".deb") && strings.Contains(name, "linux-x64")
}

// gcmTarGz: gcm-linux-x64-<versão>.tar.gz, sem o pacote de símbolos.
func gcmTarGz(name string) bool {
	return strings.HasPrefix(name, "gcm-linux-x64-") && strings.HasSuffix(name, ".tar.gz") && !strings.Contains(name, "symbols")
}
