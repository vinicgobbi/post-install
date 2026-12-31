// Package arquitetura confere, pelos imports, a separação entre as
// distribuições, os desktops, as peças comuns, a TUI e o ponto de entrada.
package arquitetura

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulo = "github.com/vinicgobbi/post-install/internal/"

// excecoes são os únicos imports permitidos entre distribuições: o Mint e o
// Zorin são o Ubuntu com outra lista, o Arch é o CachyOS com GNOME sem o que
// é só dele, e o Silverblue roda os módulos do Fedora na box.
var excecoes = map[string]bool{
	"distro/mint -> distro/ubuntu":       true,
	"distro/zorin -> distro/ubuntu":      true,
	"distro/arch -> distro/cachyos":      true,
	"distro/silverblue -> distro/fedora": true,
}

// imports devolve, para cada pacote de internal (ex.: "distro/ubuntu") e de
// cmd (ex.: "cmd/post-install"), os pacotes de internal que ele importa,
// inclusive nos testes.
func imports(t *testing.T) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	fset := token.NewFileSet()
	ler := func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		pkg := strings.TrimPrefix(filepath.ToSlash(filepath.Dir(p)), "../")
		if out[pkg] == nil {
			out[pkg] = map[string]bool{}
		}
		for _, imp := range f.Imports {
			caminho, _ := strconv.Unquote(imp.Path.Value)
			if dep, ok := strings.CutPrefix(caminho, modulo); ok {
				out[pkg][dep] = true
			}
		}
		return nil
	}
	for _, raiz := range []string{".", "../cmd"} {
		if err := filepath.WalkDir(raiz, ler); err != nil {
			t.Fatal(err)
		}
	}
	if out["cmd/post-install"] == nil {
		t.Fatal("o ponto de entrada cmd/post-install não foi lido")
	}
	return out
}

// camada é a primeira parte do caminho (distro, desktop, comum, core, cmd...).
func camada(pkg string) string {
	c, _, _ := strings.Cut(pkg, "/")
	return c
}

func TestArquitetura(t *testing.T) {
	usadas := map[string]bool{}
	for pkg, deps := range imports(t) {
		for dep := range deps {
			if dep == pkg {
				continue
			}
			aresta := pkg + " -> " + dep
			switch c, d := camada(pkg), camada(dep); {
			case c == "distro" && d == "distro":
				if !excecoes[aresta] {
					t.Errorf("%s: uma distribuição não importa outra", aresta)
				}
				usadas[aresta] = true
			case c == "desktop" && (d == "desktop" || d == "distro"):
				t.Errorf("%s: um desktop não importa outro desktop nem uma distribuição", aresta)
			case (c == "comum" || c == "core") && (d == "distro" || d == "desktop" || d == "plataforma"):
				t.Errorf("%s: as peças comuns não sabem a distribuição nem o desktop", aresta)
			case c == "sessao" && (d == "distro" || d == "desktop" || d == "plataforma"):
				t.Errorf("%s: a sessão recebe a distribuição pronta, não escolhe uma", aresta)
			case (c == "tui" || c == "cmd") && (d == "distro" || d == "desktop"):
				t.Errorf("%s: a TUI e o ponto de entrada não importam uma distribuição nem um desktop (isso fica na plataforma)", aresta)
			}
		}
	}
	for e := range excecoes {
		if !usadas[e] {
			t.Errorf("a exceção %q não é mais usada: tire-a de excecoes", e)
		}
	}
}
