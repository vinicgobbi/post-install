package runlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixarRelogio deixa o nome dos arquivos previsível durante o teste, como
// ele é para quem planta um link (o timestamp vai ao segundo).
func fixarRelogio(t *testing.T) string {
	t.Helper()
	hora := time.Date(2026, 12, 15, 10, 30, 0, 0, time.Local)
	antes := agora
	agora = func() time.Time { return hora }
	t.Cleanup(func() { agora = antes })
	return hora.Format("2006-01-02_150405")
}

func TestNewNaoSegueLinkPlantado(t *testing.T) {
	ts := fixarRelogio(t)
	dir := t.TempDir()
	alvo := filepath.Join(t.TempDir(), "shadow")
	if err := os.WriteFile(alvo, []byte("root:segredo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, nome := range []string{"setup_" + ts + ".log", "setup_" + ts + ".raw.log"} {
		if err := os.Symlink(alvo, filepath.Join(dir, nome)); err != nil {
			t.Fatal(err)
		}
	}

	l, err := New(dir, "setup")
	if err != nil {
		t.Fatal(err)
	}
	l.Infof("mensagem")
	l.Close()

	if b, _ := os.ReadFile(alvo); string(b) != "root:segredo\n" {
		t.Fatalf("o arquivo apontado pelo link foi alterado: %q", b)
	}
	for _, p := range []string{l.CleanPath, l.RawPath} {
		info, err := os.Lstat(p)
		if err != nil || !info.Mode().IsRegular() {
			t.Errorf("%s deveria ser um arquivo novo (err %v)", p, err)
		}
		if !strings.Contains(filepath.Base(p), ts+"-2") {
			t.Errorf("%s deveria usar o nome seguinte ao do link", p)
		}
	}
	if b, _ := os.ReadFile(l.CleanPath); !strings.Contains(string(b), "mensagem") {
		t.Errorf("a mensagem não foi para %s", l.CleanPath)
	}
}

func TestNewRecusaDiretorioQueELink(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("como root, o link é do root e vale")
	}
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "logs")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if _, err := New(link, "setup"); err == nil {
		t.Fatal("New aceitou um diretório de logs que é link de um usuário comum")
	}
}

// O dono muda pelo descritor, e não pelo caminho: depois de aberto, o que
// estiver (ou não estiver mais) no caminho não importa. Pelo caminho, o
// Chown seguiria um link plantado ali; sem nada no caminho, falharia.
func TestChownPeloDescritor(t *testing.T) {
	fixarRelogio(t)
	dir := filepath.Join(t.TempDir(), "logs")
	l, err := New(dir, "setup")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := os.Remove(l.CleanPath); err != nil {
		t.Fatal(err)
	}
	if err := l.Chown(os.Getuid(), os.Getgid()); err != nil {
		t.Fatalf("Chown: %v", err)
	}
}

func TestNewSemDiretorio(t *testing.T) {
	l, err := New("", "setup")
	if err != nil {
		t.Fatal(err)
	}
	var recebidas []string
	l.SetSink(func(e Entry) { recebidas = append(recebidas, e.Text) })
	l.Warnf("aviso %d", 1)
	if l.Warnings() != 1 || len(recebidas) != 1 || recebidas[0] != "aviso 1" {
		t.Errorf("sink/avisos: %v, %d", recebidas, l.Warnings())
	}
	if err := l.Chown(os.Getuid(), os.Getgid()); err != nil {
		t.Errorf("Chown sem arquivos: %v", err)
	}
}
