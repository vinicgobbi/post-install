// Package gnome tem os módulos do GNOME: extensões, atalhos, favoritos e
// pastas do menu de apps, papel de parede, botões das janelas e as extensões
// do Nautilus. Não sabe a distribuição: o que muda nela (os nomes dos
// pacotes) vem de quem monta a lista de módulos.
package gnome

import (
	"io/fs"
	"strings"

	"github.com/vinicgobbi/post-install/internal/runner"
)

// arquivos é o acesso de leitura à máquina. O *runner.Runner implementa (com
// Host nil, lê a máquina real; nos testes, um Host falso).
type arquivos interface {
	ReadFile(path string) ([]byte, error)
	Stat(path string) (fs.FileInfo, error)
	WalkDir(root string, fn fs.WalkDirFunc) error
	LookPath(name string) (string, error)
}

// maquinaReal lê a máquina real, para quem roda fora de um módulo (a
// verificação de extensões antes da interface).
var maquinaReal arquivos = &runner.Runner{}

// existe informa se o caminho existe na máquina lida por a.
func existe(a arquivos, path string) bool {
	_, err := a.Stat(path)
	return err == nil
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
