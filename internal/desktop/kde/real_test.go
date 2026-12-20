package kde

// Teste de execução real: copia arquivos como root, então só roda num
// contêiner ou numa VM descartável, como root, com POST_INSTALL_REAL=1. Fora
// disso é pulado (o go test ./... normal nunca o executa). Exemplo, num
// contêiner com o usuário "ana" criado:
//
//	CGO_ENABLED=0 go test -c -o kde.test ./internal/desktop/kde
//	POST_INSTALL_REAL=1 POST_INSTALL_USUARIO=ana ./kde.test -test.run TestRealCopiarFundo -test.v

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// ctxReal monta, pela Sessão, um Ctx que executa de verdade, com o log no do
// teste (como o de internal/plataforma).
func ctxReal(t *testing.T, f sysinfo.Familia) *core.Ctx {
	t.Helper()
	if os.Getenv("POST_INSTALL_REAL") != "1" {
		t.Skip("teste de execução real: rode num contêiner com POST_INSTALL_REAL=1")
	}
	if os.Geteuid() != 0 {
		t.Fatal("o teste de execução real precisa rodar como root")
	}
	alvo := os.Getenv("POST_INSTALL_USUARIO")
	if alvo == "" {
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
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{Familia: f},
		Distro:  core.Distro{Nome: "ubuntu", Pacotes: pacotes.Apt{}}, // os testes daqui rodam como Ubuntu
		Log:     log,
		WorkDir: work,
	})
	return s.Contexto(context.Background(), core.Escolhas{User: alvo}, nil)
}

// O papel de parede é copiado pelo root para a tela de login. Com a imagem,
// ou uma pasta do caminho, trocada pelo usuário por um link para o
// /etc/shadow, a cópia é recusada; uma imagem comum do usuário passa, e a
// segunda cópia troca a primeira sem seguir um link plantado no destino.
func TestRealCopiarFundo(t *testing.T) {
	c := ctxReal(t, sysinfo.Ubuntu)
	casa, err := usuario.HomeDe(c, c.User)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(casa, "teste-fundo")
	if err := c.AsUser("rm -rf " + shQuote(dir) + " && mkdir -p " + shQuote(dir) + "/fotos && echo imagem > " + shQuote(dir) + "/fotos/ok.jpg && " +
		"ln -s /etc/shadow " + shQuote(dir) + "/fotos/link.jpg && ln -s /etc " + shQuote(dir) + "/pasta"); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	destinos := t.TempDir()

	for _, origem := range []string{filepath.Join(dir, "fotos", "link.jpg"), filepath.Join(dir, "pasta", "shadow")} {
		c.Wallpaper = origem
		destino := filepath.Join(destinos, filepath.Base(origem))
		if err := copiarFundo(c, destino, ""); err == nil {
			t.Errorf("copiou %s, que leva ao /etc/shadow", origem)
		}
		if _, err := os.Lstat(destino); err == nil {
			t.Errorf("%s foi criado", destino)
		}
	}

	c.Wallpaper = filepath.Join(dir, "fotos", "ok.jpg")
	destino := filepath.Join(destinos, "fundo.jpg")
	alvo := filepath.Join(destinos, "nao-mexer")
	if err := os.WriteFile(alvo, []byte("intacto"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copiarFundo(c, destino, ""); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(destino); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(alvo, destino); err != nil { // link plantado no destino
		t.Fatal(err)
	}
	if err := copiarFundo(c, destino, ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(destino); string(b) != "imagem\n" {
		t.Errorf("destino = %q", b)
	}
	if b, _ := os.ReadFile(alvo); string(b) != "intacto" {
		t.Errorf("o link plantado foi seguido: %q", b)
	}
	if info, _ := os.Lstat(destino); !info.Mode().IsRegular() || info.Mode().Perm() != 0o644 {
		t.Errorf("destino com modo %v", info.Mode())
	}
}
