package plataforma

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Numa reexecução, as fontes já apontam para o mirror escolhido da outra
// vez: o módulo não mede os mirrors, não grava nada e não diz que otimizou.
// O security trocado por uma versão antiga ainda volta.
func TestMirrorsReexecucao(t *testing.T) {
	h := &hostFalso{
		arquivos: fstest.MapFS{
			"etc/apt/sources.list.d/ubuntu.sources": arq("Types: deb\nURIs: https://mirror.exemplo.br/ubuntu/\nSuites: noble noble-updates\n\nTypes: deb\nURIs: https://mirror.exemplo.br/ubuntu/\nSuites: noble-security\n"),
		},
		binarios: map[string]bool{}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{},
	}
	c, linhas := ctxDryRun(t, sysinfo.Ubuntu, h)
	if err := ubuntu.Mirrors().Run(c); err != nil {
		t.Fatal(err)
	}
	log := strings.Join(*linhas, "\n")
	for _, nao := range []string{"APT otimizado", "Não foi possível testar"} {
		if strings.Contains(log, nao) {
			t.Errorf("o log não deveria ter %q:\n%s", nao, log)
		}
	}
	if !strings.Contains(log, "os mirrors atuais ficam como estão") {
		t.Errorf("falta o aviso de que os mirrors ficam:\n%s", log)
	}
	if !strings.Contains(log, "escrever /etc/apt/sources.list.d/ubuntu.sources") || strings.Count(log, "escrever ") != 1 {
		t.Errorf("só o ubuntu.sources deveria ser gravado (para o security voltar):\n%s", log)
	}
}
