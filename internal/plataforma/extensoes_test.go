package plataforma

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// verificarNaMaquina roda a verificação de extensões, antes da interface,
// na máquina falsa h com a lista de extensões dos golden tests.
func verificarNaMaquina(t *testing.T, h *hostFalso) (string, []string, error) {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	r := &runner.Runner{Ctx: context.Background(), Log: log, DryRun: true, Host: h}
	shell, exts, err := VerificarExtensoes(&sysinfo.Info{Desktop: sysinfo.GNOME}, dirPacote+"/Config/"+core.ArqExtensoes)(r)
	var uuids []string
	for _, e := range exts {
		uuids = append(uuids, e.UUID+" até "+e.MaiorShell)
	}
	return shell, uuids, err
}

// A verificação consulta a máquina e o extensions.gnome.org pelo Host: as
// extensões do git e as do sistema não são consultadas.
func TestVerificarExtensoesPelaMaquina(t *testing.T) {
	h := ubuntuLimpo(t, "26.04").host

	shell, exts, err := verificarNaMaquina(t, h)

	if err != nil || shell != "50" || !slices.Equal(exts, []string{"incompativel@exemplo.test até 41"}) {
		t.Errorf("VerificarExtensoes = %q, %q, %v", shell, exts, err)
	}
	if len(h.semResposta) != 0 {
		t.Errorf("consultas sem resposta na máquina falsa: %v", h.semResposta)
	}
}

// Uma consulta que falha (rede, resposta inválida) vira erro, sem perder as
// extensões que deu para verificar.
func TestVerificarExtensoesComFalha(t *testing.T) {
	casos := []struct {
		nome  string
		mudar func(h *hostFalso)
		erro  string
	}{
		{"sem resposta", func(h *hostFalso) {
			delete(h.http, "https://extensions.gnome.org/extension-info/?uuid=compativel%40exemplo.test")
		}, "compativel@exemplo.test"},
		{"resposta inválida", func(h *hostFalso) {
			h.http["https://extensions.gnome.org/extension-info/?uuid=compativel%40exemplo.test"] = "<html>"
		}, "compativel@exemplo.test"},
		{"sem a versão do GNOME Shell", func(h *hostFalso) { delete(h.comandos, "gnome-shell --version") }, "gnome-shell --version"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			h := ubuntuLimpo(t, "26.04").host
			c.mudar(h)

			_, exts, err := verificarNaMaquina(t, h)

			if err == nil || !strings.Contains(err.Error(), c.erro) {
				t.Errorf("erro %v, queria um que cite %q", err, c.erro)
			}
			if c.erro != "gnome-shell --version" && !slices.Equal(exts, []string{"incompativel@exemplo.test até 41"}) {
				t.Errorf("perdeu as extensões verificadas: %q", exts)
			}
		})
	}
}

// Fora do GNOME (sem o gnome-shell) ou sem a lista, não há o que verificar.
func TestVerificarExtensoesSemGNOME(t *testing.T) {
	h := ubuntuLimpo(t, "26.04").host
	delete(h.binarios, "gnome-shell")

	shell, exts, err := verificarNaMaquina(t, h)

	if err != nil || shell != "" || exts != nil {
		t.Errorf("VerificarExtensoes = %q, %q, %v; queria nada", shell, exts, err)
	}
}

// Só o GNOME tem extensões do GNOME Shell a verificar: no Cinnamon, cujo
// módulo de applets também se chama extensoes, e no KDE, não há
// verificação (e a sessão não pergunta nem avisa nada sobre ela).
func TestVerificarExtensoesSoNoGNOME(t *testing.T) {
	for _, d := range []sysinfo.Desktop{sysinfo.Cinnamon, sysinfo.KDE} {
		if VerificarExtensoes(&sysinfo.Info{Desktop: d}, core.ArqExtensoes) != nil {
			t.Errorf("%s: há verificação das extensões do GNOME", d)
		}
	}
	if VerificarExtensoes(&sysinfo.Info{Desktop: sysinfo.GNOME}, core.ArqExtensoes) == nil {
		t.Error("GNOME: sem verificação das extensões")
	}
}
