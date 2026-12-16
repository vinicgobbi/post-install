package modules

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/plataforma"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// modulosDaDistro é a lista da plataforma, que vai substituir Disponiveis.
func modulosDaDistro(t *testing.T, sys sysinfo.Info) []Module {
	t.Helper()
	ms, err := plataforma.Modulos(&sys)
	if err != nil {
		t.Fatal(err)
	}
	return ms
}

// A lista explícita de cada distribuição tem os mesmos módulos que as
// variantes dão em Disponiveis: IDs, ordem, títulos, descrições,
// dependências e camadas.
func TestDistrosComoDisponiveis(t *testing.T) {
	for _, c := range cenarios(t) {
		t.Run(c.nome, func(t *testing.T) {
			want, got := Disponiveis(&c.sys), modulosDaDistro(t, c.sys)
			if a, b := idsDe(want), idsDe(got); !slices.Equal(a, b) {
				t.Fatalf("IDs:\n  variantes: %v\n  distro:    %v", a, b)
			}
			for i, w := range want {
				g := got[i]
				switch {
				case g.Grupo != w.Grupo:
					t.Errorf("%s: grupo %q, esperado %q", w.ID, g.Grupo, w.Grupo)
				case g.Title != w.Title:
					t.Errorf("%s: título %q, esperado %q", w.ID, g.Title, w.Title)
				case g.Desc != w.Desc:
					t.Errorf("%s: descrição\n  %q\nesperada\n  %q", w.ID, g.Desc, w.Desc)
				case !slices.Equal(g.Deps, w.Deps) || (g.Deps == nil) != (w.Deps == nil):
					t.Errorf("%s: deps %#v, esperadas %#v", w.ID, g.Deps, w.Deps)
				case !slices.Equal(g.Camadas, w.Camadas):
					t.Errorf("%s: camadas %v, esperadas %v", w.ID, g.Camadas, w.Camadas)
				case (g.PrepararCamadas == nil) != (w.PrepararCamadas == nil):
					t.Errorf("%s: PrepararCamadas diferente", w.ID)
				case g.Run == nil:
					t.Errorf("%s: sem Run", w.ID)
				}
			}
		})
	}
}

// O dry-run com a lista explícita de cada distribuição é o mesmo dos golden:
// confere os Run, que não dá para comparar diretamente.
func TestGoldenDistros(t *testing.T) {
	for _, c := range cenarios(t) {
		t.Run(c.nome, func(t *testing.T) {
			got := rodarCenario(t, c, modulosDaDistro(t, c.sys))
			arquivo := filepath.Join("testdata", "golden", c.nome+".txt")
			want, err := os.ReadFile(arquivo)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("o dry-run da lista de %s difere de %s:\n%s", c.nome, arquivo, diffLinhas(string(want), got))
			}
		})
	}
}

func idsDe(ms []Module) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return out
}

// A distribuição de cada cenário usa o gerenciador de pacotes e o
// PrepararGrupo da família, como antes.
func TestDistroComoFamilia(t *testing.T) {
	for _, c := range cenarios(t) {
		d, err := plataforma.Para(&c.sys)
		if err != nil {
			t.Fatalf("%s: %v", c.nome, err)
		}
		if got, want := fmt.Sprintf("%T", d.Pacotes), fmt.Sprintf("%T", pacotes.DaFamilia(c.sys.Familia)); got != want {
			t.Errorf("%s: pacotes %s, esperado %s", c.nome, got, want)
		}
		if (d.PrepararGrupo == nil) != (PrepararGrupo(c.sys.Familia) == nil) {
			t.Errorf("%s: PrepararGrupo diferente do da família", c.nome)
		}
	}
}

// Todos tem os módulos de All, na mesma ordem e com os mesmos dados (os do
// Ubuntu, ou os do Silverblue nos que só existem nele).
func TestTodosComoAll(t *testing.T) {
	want, got := All(), plataforma.Todos()
	if a, b := idsDe(want), idsDe(got); !slices.Equal(a, b) {
		t.Fatalf("IDs:\n  All:   %v\n  Todos: %v", a, b)
	}
	for i, w := range want {
		g := got[i]
		// A única diferença: o box_dev de All era a base do módulo, sem a
		// dependência do camadas que ele tem no Silverblue (a única
		// distribuição em que existe). Só aparece no --list fora de um
		// sistema suportado.
		if w.ID == "box_dev" {
			w.Deps = []string{"camadas"}
		}
		if g.Grupo != w.Grupo || g.Title != w.Title || !slices.Equal(g.Deps, w.Deps) {
			t.Errorf("%s: %q %q %v, esperado %q %q %v", w.ID, g.Grupo, g.Title, g.Deps, w.Grupo, w.Title, w.Deps)
		}
	}
}
