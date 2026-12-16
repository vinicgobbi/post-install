package plataforma

// Testes de execução real: instalam de verdade, então só rodam num contêiner
// ou numa VM descartável, como root, com POST_INSTALL_REAL=1. Fora disso são
// pulados (o go test ./... normal nunca os executa). Exemplo, num contêiner
// do Arch com o usuário "ana" criado:
//
//	CGO_ENABLED=0 go test -c -o plataforma.test ./internal/plataforma
//	POST_INSTALL_REAL=1 POST_INSTALL_USUARIO=ana \
//	  POST_INSTALL_AUR="msodbcsql mssql-tools" ./plataforma.test -test.run TestRealAUR -test.v

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/sistema"
	"github.com/vinicgobbi/post-install/internal/pins"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// ctxReal monta um Ctx que executa de verdade, com o log no do teste.
func ctxReal(t *testing.T, f sysinfo.Familia) *Ctx {
	t.Helper()
	if os.Getenv("POST_INSTALL_REAL") != "1" {
		t.Skip("teste de execução real: rode num contêiner com POST_INSTALL_REAL=1")
	}
	if os.Geteuid() != 0 {
		t.Fatal("o teste de execução real precisa rodar como root")
	}
	usuario := os.Getenv("POST_INSTALL_USUARIO")
	if usuario == "" {
		t.Fatal("defina POST_INSTALL_USUARIO")
	}
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	log.SetSink(func(e runlog.Entry) { t.Logf("[%s] %s", e.Level, e.Text) })
	// Como no main: o diretório de trabalho é legível por todos.
	// (o t.TempDir cria também uma pasta-mãe só do root).
	work := t.TempDir()
	for _, d := range []string{filepath.Dir(work), work} {
		if err := os.Chmod(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return &Ctx{
		Runner:        &runner.Runner{Ctx: context.Background(), Log: log, User: usuario, WorkDir: work},
		Sys:           &sysinfo.Info{Familia: f},
		Pacotes:       distroDaFamilia(t, f).Pacotes,
		PrepararGrupo: distroDaFamilia(t, f).PrepararGrupo,
	}
}

func TestRealAUR(t *testing.T) {
	c := ctxReal(t, sysinfo.Arch)
	pkgs := strings.Fields(os.Getenv("POST_INSTALL_AUR"))
	if len(pkgs) == 0 {
		t.Fatal("defina POST_INSTALL_AUR com os pacotes, na ordem")
	}
	if err := repo.InstalarAUR(c, pins.AUR, pkgs...); err != nil {
		t.Fatal(err)
	}
	for _, p := range pkgs {
		if !c.Pacotes.Instalado(c, p) {
			t.Errorf("%s não ficou instalado", p)
		}
	}
	if _, err := os.Lstat(sistema.SudoersAUR); err == nil {
		t.Errorf("%s não deveria existir", sistema.SudoersAUR)
	}
}
