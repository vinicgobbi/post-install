package modules

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/mint"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/distro/zorin"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// modulosDaDistro é a lista explícita da distribuição do sistema, que vai
// substituir Disponiveis.
func modulosDaDistro(sys sysinfo.Info) []Module {
	kde := sys.Desktop == sysinfo.KDE
	switch {
	case sys.Mint():
		return mint.Modulos()
	case sys.ID == sysinfo.IDZorin:
		return zorin.Modulos()
	}
	switch sys.Familia {
	case sysinfo.Fedora:
		return fedora.Modulos(kde)
	case sysinfo.FedoraAtomico:
		return silverblue.Modulos()
	case sysinfo.Arch:
		return cachyos.Modulos(kde)
	}
	return ubuntu.Modulos(kde)
}

// A lista explícita de cada distribuição tem os mesmos módulos que as
// variantes dão em Disponiveis: IDs, ordem, títulos, descrições,
// dependências e camadas.
func TestDistrosComoDisponiveis(t *testing.T) {
	for _, c := range cenarios(t) {
		t.Run(c.nome, func(t *testing.T) {
			want, got := Disponiveis(&c.sys), modulosDaDistro(c.sys)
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
			got := rodarCenario(t, c, modulosDaDistro(c.sys))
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
