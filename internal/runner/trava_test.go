package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vinicgobbi/post-install/internal/runlog"
)

// travasFalsas responde, a cada conferência, o próximo item de ocupadas
// (depois do fim, livre); err é devolvido em toda conferência.
type travasFalsas struct {
	ocupadas []bool
	err      error
	n        int
	nomes    []string
}

func (f *travasFalsas) Ocupada(name string, _ []string) (string, bool, error) {
	f.nomes = append(f.nomes, name)
	i := f.n
	f.n++
	if f.err != nil {
		return "", false, f.err
	}
	return "unattended-upgr (PID 1234)", i < len(f.ocupadas) && f.ocupadas[i], nil
}

// tempoCurto encurta a espera nos testes.
func tempoCurto(t *testing.T, limite time.Duration) {
	t.Helper()
	l, i, r := limiteTrava, intervaloTrava, lembreteTrava
	limiteTrava, intervaloTrava, lembreteTrava = limite, time.Millisecond, time.Hour
	t.Cleanup(func() { limiteTrava, intervaloTrava, lembreteTrava = l, i, r })
}

func runnerTrava(t *testing.T, ctx context.Context, tr Travas) (*Runner, *[]string) {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	var linhas []string
	log.SetSink(func(e runlog.Entry) { linhas = append(linhas, e.Text) })
	return &Runner{Ctx: ctx, Log: log, Travas: tr}, &linhas
}

func contem(linhas []string, trecho string) int {
	n := 0
	for _, l := range linhas {
		if strings.Contains(l, trecho) {
			n++
		}
	}
	return n
}

// Com o gerenciador ocupado, o comando avisa uma vez, espera a liberação e
// só então roda.
func TestRunEsperaTrava(t *testing.T) {
	tempoCurto(t, time.Minute)
	marca := filepath.Join(t.TempDir(), "rodou")
	tr := &travasFalsas{ocupadas: []bool{true, true, true}}
	r, linhas := runnerTrava(t, context.Background(), tr)
	if err := r.Run("touch", marca); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marca); err != nil {
		t.Error("o comando não rodou depois da liberação")
	}
	if tr.n != 4 {
		t.Errorf("%d conferências, esperado 4 (3 ocupadas e a livre)", tr.n)
	}
	if contem(*linhas, "ocupado por unattended-upgr (PID 1234)") != 1 || contem(*linhas, "foi liberado") != 1 {
		t.Errorf("avisos = %q", *linhas)
	}
}

// Livre de primeira, o comando roda sem aviso (quem decide se o comando é de
// um gerenciador de pacotes é o Travas), e o dry-run não confere.
func TestRunSemTrava(t *testing.T) {
	tempoCurto(t, time.Minute)
	tr := &travasFalsas{}
	r, linhas := runnerTrava(t, context.Background(), tr)
	if err := r.Run("true"); err != nil || contem(*linhas, "ocupado") != 0 || tr.n != 1 || tr.nomes[0] != "true" {
		t.Errorf("err = %v, linhas = %q, conferências = %d", err, *linhas, tr.n)
	}
	r.DryRun = true
	if err := r.Run("apt-get", "install", "x"); err != nil || tr.n != 1 {
		t.Errorf("o dry-run conferiu a trava: err = %v, conferências = %d", err, tr.n)
	}
}

// Depois de limiteTrava, o comando falha sem rodar, com quem segura a trava.
func TestRunTravaLimite(t *testing.T) {
	tempoCurto(t, 20*time.Millisecond)
	marca := filepath.Join(t.TempDir(), "rodou")
	tr := &travasFalsas{ocupadas: make([]bool, 1_000_000)}
	for i := range tr.ocupadas {
		tr.ocupadas[i] = true
	}
	r, _ := runnerTrava(t, context.Background(), tr)
	err := r.Run("touch", marca)
	if err == nil || !strings.Contains(err.Error(), "continua ocupado por unattended-upgr (PID 1234)") {
		t.Errorf("err = %v", err)
	}
	if _, e := os.Stat(marca); e == nil {
		t.Error("o comando rodou com a trava ocupada")
	}
}

// O Ctrl+C durante a espera cancela o comando.
func TestRunTravaCancelada(t *testing.T) {
	tempoCurto(t, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	tr := &travasFalsas{ocupadas: []bool{true, true, true, true, true}}
	r, _ := runnerTrava(t, ctx, tr)
	cancel()
	if err := r.Run("true"); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, esperado o cancelamento", err)
	}
}

// Quando esperar não adianta (a trava que sobrou do pacman), o comando falha
// com o motivo, sem rodar.
func TestRunTravaErro(t *testing.T) {
	tempoCurto(t, time.Minute)
	motivo := errors.New("o /var/lib/pacman/db.lck sobrou")
	r, _ := runnerTrava(t, context.Background(), &travasFalsas{err: motivo})
	if err := r.Run("true"); !errors.Is(err, motivo) {
		t.Errorf("err = %v, esperado %v", err, motivo)
	}
}

// Se o comando falha porque a trava foi tomada depois da conferência, ele
// espera a liberação e roda de novo; uma falha com a trava livre não se
// repete.
func TestRunTravaDepoisDaFalha(t *testing.T) {
	tempoCurto(t, time.Minute)
	dir := t.TempDir()
	marca := filepath.Join(dir, "primeira")
	// Falha na primeira vez (criando a marca) e passa na segunda.
	script := "if [ -e " + marca + " ]; then exit 0; fi; touch " + marca + "; exit 1"

	tr := &travasFalsas{ocupadas: []bool{false, true, false}}
	r, linhas := runnerTrava(t, context.Background(), tr)
	if err := r.Run("sh", "-c", script); err != nil {
		t.Errorf("err = %v, esperado passar na segunda vez", err)
	}
	if contem(*linhas, "Executando de novo") != 1 {
		t.Errorf("linhas = %q", *linhas)
	}

	os.Remove(marca)
	tr = &travasFalsas{}
	r, _ = runnerTrava(t, context.Background(), tr)
	var ec *ErroComando
	if err := r.Run("sh", "-c", script); !errors.As(err, &ec) || tr.n != 2 {
		t.Errorf("err = %v, conferências = %d; esperado a falha, sem repetir", err, tr.n)
	}
}
