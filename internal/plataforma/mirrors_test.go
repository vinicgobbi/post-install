package plataforma

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// fontesReexecucao são as fontes de uma máquina em que o post-install já
// escolheu o mirror.exemplo.br, com o security trocado por uma versão antiga.
const fontesReexecucao = "Types: deb\nURIs: https://mirror.exemplo.br/ubuntu/\nSuites: noble noble-updates\n\nTypes: deb\nURIs: https://mirror.exemplo.br/ubuntu/\nSuites: noble-security\n"

// rodarMirrors roda o módulo em dry-run e devolve o log e o que ele gravaria
// em cada arquivo.
func rodarMirrors(t *testing.T, http map[string]string) (string, map[string]string) {
	t.Helper()
	gravados := map[string]string{}
	h := &hostFalso{
		gravado:  func(path, content string) { gravados[path] = content },
		arquivos: fstest.MapFS{"etc/apt/sources.list.d/ubuntu.sources": arq(fontesReexecucao)},
		binarios: map[string]bool{}, comandos: map[string]string{}, http: http, semResposta: map[string]bool{},
	}
	c, linhas := ctxDryRun(t, sysinfo.Ubuntu, h)
	c.Sys.Codename = "noble"
	if err := ubuntu.Mirrors().Run(c); err != nil {
		t.Fatal(err)
	}
	return strings.Join(*linhas, "\n"), gravados
}

// Numa reexecução, o mirror atual entra na disputa: sendo o melhor, ele
// fica, e só o security trocado por uma versão antiga volta.
func TestMirrorsReexecucaoAtualFica(t *testing.T) {
	log, gravados := rodarMirrors(t, map[string]string{
		"https://mirror.exemplo.br/ubuntu/dists/noble-updates/Release": "Date: Sun, 20 Dec 2026 15:43:36 UTC\n",
	})
	for _, nao := range []string{"APT otimizado", "Não foi possível testar"} {
		if strings.Contains(log, nao) {
			t.Errorf("o log não deveria ter %q:\n%s", nao, log)
		}
	}
	if !strings.Contains(log, "O mirror atual (https://mirror.exemplo.br/ubuntu/) já é o mais rápido") {
		t.Errorf("falta o aviso de que o mirror atual fica:\n%s", log)
	}
	want := strings.Replace(fontesReexecucao, "URIs: https://mirror.exemplo.br/ubuntu/\nSuites: noble-security", "URIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security", 1)
	if len(gravados) != 1 || gravados["/etc/apt/sources.list.d/ubuntu.sources"] != want {
		t.Errorf("só o security deveria mudar no ubuntu.sources: %q", gravados)
	}
}

// Um mirror atual parado (mesmo escolhido à mão ou numa execução anterior)
// é trocado pelo melhor em dia.
func TestMirrorsReexecucaoAtualParado(t *testing.T) {
	log, gravados := rodarMirrors(t, map[string]string{
		"http://mirrors.ubuntu.com/mirrors.txt":                        "https://br.exemplo/ubuntu/\n",
		"https://mirror.exemplo.br/ubuntu/dists/noble-updates/Release": "Date: Tue, 20 Oct 2026 15:43:36 UTC\n",
		"https://br.exemplo/ubuntu/dists/noble-updates/Release":        "Date: Sun, 20 Dec 2026 15:43:36 UTC\n",
	})
	for _, want := range []string{
		"Descartados por estarem há mais de 24 horas sem as últimas atualizações do Ubuntu: https://mirror.exemplo.br/ubuntu/",
		"Mirror mais rápido nos testes: https://br.exemplo/ubuntu/",
		"APT otimizado",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("falta %q no log:\n%s", want, log)
		}
	}
	want := "Types: deb\nURIs: https://br.exemplo/ubuntu/\nSuites: noble noble-updates\n\nTypes: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n"
	if got := gravados["/etc/apt/sources.list.d/ubuntu.sources"]; got != want {
		t.Errorf("ubuntu.sources = %q, esperado %q", got, want)
	}
}
