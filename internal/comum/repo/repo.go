// Package repo configura repositórios de pacotes de terceiros sem confiar no
// download: chaves conferidas pelo fingerprint antes de instaladas (APT e
// RPM), os .repo do dnf e os PKGBUILDs do AUR fixados por commit. Não sabe
// qual distribuição está rodando: quem chama escolhe a função certa.
package repo

import (
	"path/filepath"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
)

// InstalarChaveAPT baixa uma chave para /etc/apt/keyrings (ou outro destino)
// só depois de conferir o fingerprint, com o gpg (instalado se faltar: ele
// não vem nas instalações mínimas).
func InstalarChaveAPT(c *core.Ctx, url, destino string, fprs ...string) error {
	tmp := c.Temp(filepath.Base(destino))
	return step(
		func() error { return pacotes.Garantir(c, "gpg", "gpg") },
		func() error { return c.Download(url, tmp) },
		func() error { return c.VerifyKey(tmp, fprs...) },
		func() error { return c.Run("install", "-D", "-m", "0644", tmp, destino) },
	)
}

// ChavesRPM é onde as chaves dos repositórios RPM ficam, como no Fedora.
const ChavesRPM = "/etc/pki/rpm-gpg"

// InstalarChaveRPM baixa a chave de um repositório RPM para ChavesRPM, só
// depois de conferir o fingerprint. O dnf a importa sozinho na primeira
// instalação pelo repositório (gpgkey do .repo, veja RepoRPM). Não usa
// "rpm --import": ele pode ler só a primeira chave de um arquivo com várias
// (ex.: o do GitHub CLI, em que a primeira é a antiga, expirada).
func InstalarChaveRPM(c *core.Ctx, url, nome string, fprs ...string) (string, error) {
	destino := filepath.Join(ChavesRPM, nome)
	tmp := c.Temp(nome)
	return destino, step(
		func() error { return c.Download(url, tmp) },
		func() error { return c.VerifyKey(tmp, fprs...) },
		func() error { return c.Run("install", "-D", "-m", "0644", tmp, destino) },
	)
}

// RepoRPM grava /etc/yum.repos.d/<nome>.repo, com a assinatura dos pacotes
// conferida pela chave local (gpgkey=file://...). O nome é o mesmo arquivo
// das instruções oficiais de cada repositório, para quem já o configurou à
// mão não ficar com o repositório duplicado. extras são linhas a mais (ex.:
// "repo_gpgcheck=1").
func RepoRPM(c *core.Ctx, nome, titulo, baseurl, chave string, extras ...string) error {
	return c.WriteFile("/etc/yum.repos.d/"+nome+".repo", ConteudoRepoRPM(nome, titulo, baseurl, chave, extras...), 0o644)
}

func ConteudoRepoRPM(nome, titulo, baseurl, chave string, extras ...string) string {
	s := "[" + nome + "]\n" +
		"name=" + titulo + "\n" +
		"baseurl=" + baseurl + "\n" +
		"enabled=1\n" +
		"gpgcheck=1\n" +
		"gpgkey=file://" + chave + "\n"
	for _, e := range extras {
		s += e + "\n"
	}
	return s
}

// ClonarFixado devolve as linhas de shell que clonam repo em dir (expressão
// de shell, ex.: "$dir/x") e posicionam no commit ref.
func ClonarFixado(repo, ref, dir string) string {
	return "git clone --quiet " + shQuote(repo) + " " + dir + "\n" +
		"git -C " + dir + " -c advice.detachedHead=false checkout --quiet " + shQuote(ref) + "\n"
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// step encadeia passos, parando no primeiro erro (como o "set -e" do bash).
func step(fns ...func() error) error {
	for _, fn := range fns {
		if err := fn(); err != nil {
			return err
		}
	}
	return nil
}
