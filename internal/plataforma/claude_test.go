package plataforma

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Ubuntu: pelo repositório apt assinado, sem curl | bash. Com o instalador
// nativo já em ~/.local/bin/claude, nada é instalado.
func TestClaudeCodeRepositorio(t *testing.T) {
	for _, nativo := range []bool{false, true} {
		h := &hostFalso{arquivos: fstest.MapFS{}, binarios: map[string]bool{}, semResposta: map[string]bool{}, http: map[string]string{},
			comandos: map[string]string{"getent passwd ana": "ana:x:1000:1000:Ana:/home/ana:/bin/bash\n"}}
		if nativo {
			h.arquivos["home/ana/.local/bin/claude"] = &fstest.MapFile{Data: []byte("bin")}
		}
		c, linhas := ctxDryRun(t, sysinfo.Ubuntu, h)
		if err := ubuntu.ClaudeCode().Run(c); err != nil {
			t.Fatal(err)
		}
		log := strings.Join(*linhas, "\n")
		if strings.Contains(log, "install.sh") {
			t.Errorf("nativo=%v: ainda usa o curl | bash:\n%s", nativo, log)
		}
		if instalou := strings.Contains(log, "apt install -y claude-code"); instalou == nativo {
			t.Errorf("nativo=%v: instalou pelo apt = %v:\n%s", nativo, instalou, log)
		}
	}
}
