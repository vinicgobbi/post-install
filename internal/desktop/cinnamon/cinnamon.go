// Package cinnamon tem os módulos do Cinnamon (Linux Mint): applets,
// favoritos do menu e da barra de tarefas, atalhos, papel de parede e as
// ações do Nemo. Não sabe a distribuição: o que muda nela vem de quem monta
// a lista de módulos.
package cinnamon

import (
	"io/fs"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

// desktops são os nomes que o Cinnamon usa em OnlyShowIn/NotShowIn.
var desktops = []string{"X-Cinnamon"}

// arquivos é o acesso de leitura à máquina. O *runner.Runner implementa (com
// Host nil, lê a máquina real; nos testes, um Host falso).
type arquivos interface {
	ReadFile(path string) ([]byte, error)
	Stat(path string) (fs.FileInfo, error)
	WalkDir(root string, fn fs.WalkDirFunc) error
	LookPath(name string) (string, error)
}

// existe informa se o caminho existe na máquina lida por a.
func existe(a arquivos, path string) bool {
	_, err := a.Stat(path)
	return err == nil
}

// garantir instala pkg se o comando bin ainda não existir.
func garantir(c *core.Ctx, bin, pkg string) error {
	if c.Exists(bin) {
		return nil
	}
	return c.Pacotes.Instalar(c, nil, pkg)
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
