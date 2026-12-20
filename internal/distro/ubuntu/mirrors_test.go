package ubuntu

import (
	"slices"
	"testing"
	"time"
)

// O HTTPS ganha mesmo sendo mais lento; sem nenhum, vale o HTTP mais rápido.
func TestEscolherMirror(t *testing.T) {
	ms := time.Millisecond
	casos := []struct {
		tempos map[string]time.Duration
		want   string
	}{
		{map[string]time.Duration{"http://a/ubuntu/": 10 * ms, "https://b/ubuntu/": 90 * ms, "https://c/ubuntu/": 50 * ms}, "https://c/ubuntu/"},
		{map[string]time.Duration{"http://a/ubuntu/": 30 * ms, "http://b/ubuntu/": 20 * ms}, "http://b/ubuntu/"},
		{map[string]time.Duration{"https://b/ubuntu/": 20 * ms, "https://a/ubuntu/": 20 * ms}, "https://a/ubuntu/"},
		{map[string]time.Duration{}, ""},
	}
	for _, tt := range casos {
		for range 20 { // a ordem do map muda a cada vez
			if got := escolherMirror(tt.tempos); got != tt.want {
				t.Fatalf("escolherMirror(%v) = %q, esperado %q", tt.tempos, got, tt.want)
			}
		}
	}
}

func TestMirrorsDoPais(t *testing.T) {
	page := `<tr class="head"><th colspan="2">Argentina</th></tr>
<tr><td><a href="https://ar.example/ubuntu/">x</a></td></tr>
<tr class="head"><th colspan="2">Brazil</th></tr>
<tr><td><a href="http://br1.example/ubuntu/">x</a></td></tr>
<tr><td><a href="https://br2.example/ubuntu/">x</a> <a href="rsync://br2.example/ubuntu/">r</a></td></tr>
<tr class="head"><th colspan="2">Canada</th></tr>
<tr><td><a href="https://ca.example/ubuntu/">x</a></td></tr>`
	got := mirrorsDoPais(page, "Brazil")
	if !slices.Equal(got, []string{"http://br1.example/ubuntu/", "https://br2.example/ubuntu/"}) {
		t.Errorf("got %v", got)
	}
}

func TestTrocarMirrorUbuntu(t *testing.T) {
	const m = "http://mirror.exemplo.br/ubuntu/"
	casos := []struct{ cod, in, want string }{
		// Ubuntu 22.04 (uma linha) e o deb822 do 24.04 em diante. O
		// security.ubuntu.com fica.
		{"jammy", "deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n", "deb " + m + " jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n"},
		{"noble", "Types: deb\nURIs: http://archive.ubuntu.com/ubuntu/\nSuites: noble noble-updates\n\nTypes: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n", "Types: deb\nURIs: " + m + "\nSuites: noble noble-updates\n\nTypes: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n"},
		// O security que uma versão anterior trocou pelo mirror volta.
		{"jammy", "deb [arch=amd64] http://outro.exemplo/ubuntu/ jammy-security main\n", "deb [arch=amd64] http://security.ubuntu.com/ubuntu/ jammy-security main\n"},
		{"noble", "URIs: " + m + "\nSuites: noble noble-updates\n\nURIs: mirror://mirrors.ubuntu.com/mirrors.txt\nSuites: noble-security\n", "URIs: " + m + "\nSuites: noble noble-updates\n\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n"},
		// Uma entrada que junta a -security com outras vai junto para o mirror.
		{"noble", "URIs: http://outro.exemplo/ubuntu/\nSuites: noble noble-security\n", "URIs: " + m + "\nSuites: noble noble-security\n"},
		// A -security sozinha, a do ubuntu-ports e o parceiro da Canonical não mudam.
		{"noble", "deb http://ports.ubuntu.com/ubuntu-ports noble-security main\n", "deb http://ports.ubuntu.com/ubuntu-ports noble-security main\n"},
		{"noble", "deb http://ports.ubuntu.com/ubuntu-ports noble main\n", "deb http://ports.ubuntu.com/ubuntu-ports noble main\n"},
		{"noble", "deb http://archive.canonical.com/ubuntu/ noble partner\n", "deb http://archive.canonical.com/ubuntu/ noble partner\n"},
		{"noble", "URIs: http://archive.ubuntu.com/ubuntu/\nSuites: noble\n", "URIs: " + m + "\nSuites: noble\n"},
		{"noble", "URIs: mirror://mirrors.ubuntu.com/mirrors.txt\nSuites: noble noble-updates\n", "URIs: " + m + "\nSuites: noble noble-updates\n"},
		// Linux Mint: sem a barra final, e o repositório do Mint fica.
		{"noble", "deb http://packages.linuxmint.com zara main upstream import backport\ndeb http://archive.ubuntu.com/ubuntu noble main\n", "deb http://packages.linuxmint.com zara main upstream import backport\ndeb " + m + " noble main\n"},
		// Os regionais e qualquer outro mirror (escolhido à mão ou numa
		// execução anterior) também vão para o escolhido.
		{"noble", "deb http://br.archive.ubuntu.com/ubuntu/ noble main\n", "deb " + m + " noble main\n"},
		{"resolute", "deb https://deb.campolargo.pr.gov.br/ubuntu/archive resolute main\ndeb https://deb.campolargo.pr.gov.br/ubuntu/archive resolute-updates main\n", "deb " + m + " resolute main\ndeb " + m + " resolute-updates main\n"},
		{"resolute", "Types: deb\nURIs: https://a.exemplo/ubuntu/ https://b.exemplo/ubuntu/\nSuites: resolute resolute-updates\n", "Types: deb\nURIs: " + m + "\nSuites: resolute resolute-updates\n"},
		// O mirror escolhido, com ou sem a barra final, não muda.
		{"noble", "deb " + m + " noble main\n", "deb " + m + " noble main\n"},
		{"noble", "deb http://mirror.exemplo.br/ubuntu noble main\n", "deb http://mirror.exemplo.br/ubuntu noble main\n"},
		// Linhas comentadas e suítes de outra versão ficam.
		{"noble", "# deb http://archive.ubuntu.com/ubuntu/ noble main\n", "# deb http://archive.ubuntu.com/ubuntu/ noble main\n"},
		{"noble", "deb http://archive.ubuntu.com/ubuntu/ jammy main\n", "deb http://archive.ubuntu.com/ubuntu/ jammy main\n"},
	}
	for _, tt := range casos {
		if got := trocarMirror(tt.in, m, tt.cod); got != tt.want {
			t.Errorf("trocarMirror(%q, %s) = %q, esperado %q", tt.in, tt.cod, got, tt.want)
		}
	}
	// Sem mirror (nenhum respondeu), só o security volta.
	in := "deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb " + m + " jammy-security main\n"
	want := "deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n"
	if got := trocarMirror(in, "", "jammy"); got != want {
		t.Errorf("trocarMirror sem mirror = %q, esperado %q", got, want)
	}
}

// O mirror atual é lido pela suíte, e não pelo endereço, e vem normalizado.
func TestMirrorsAtuaisPelaSuite(t *testing.T) {
	in := "deb http://packages.linuxmint.com zara main\n" +
		"deb https://deb.campolargo.pr.gov.br/ubuntu/archive resolute main\n" +
		"deb https://deb.campolargo.pr.gov.br/ubuntu/archive/ resolute-updates main\n" +
		"deb http://security.ubuntu.com/ubuntu/ resolute-security main\n"
	var got []string
	trocarFontes(in, "resolute", func(uri string) string {
		got = append(got, normalizarMirror(uri))
		return uri
	})
	want := []string{"https://deb.campolargo.pr.gov.br/ubuntu/archive/", "https://deb.campolargo.pr.gov.br/ubuntu/archive/"}
	if !slices.Equal(got, want) {
		t.Errorf("mirrors lidos = %v, esperado %v", got, want)
	}
}

// O atraso conta de quando saiu a publicação mais antiga que falta no
// mirror, e não da diferença de data para o mais atualizado.
func TestFiltrarAtualizados(t *testing.T) {
	h := time.Hour
	pub := time.Date(2026, 12, 20, 15, 43, 36, 0, time.UTC) // a última publicação
	ontem := pub.Add(-26 * h)                               // a anterior, 26 horas antes
	medidas := map[string]medida{
		"https://novo/ubuntu/":       {tempo: 50 * time.Millisecond, data: pub},
		"https://um-atras/ubuntu/":   {tempo: 10 * time.Millisecond, data: ontem},
		"https://dois-atras/ubuntu/": {tempo: 5 * time.Millisecond, data: ontem.Add(-30 * h)},
		"https://parado/ubuntu/":     {tempo: 1 * time.Millisecond, data: pub.AddDate(0, -2, 0)},
	}
	casos := []struct {
		agora   time.Time
		aceitos []string
	}{
		// Três horas depois da publicação: o que só não tem ela fica, e o
		// que não tem a de ontem (26 horas atrás) sai.
		{pub.Add(3 * h), []string{"https://novo/ubuntu/", "https://um-atras/ubuntu/"}},
		// Mais de um dia depois, sem publicação nova: só o em dia fica.
		{pub.Add(25 * h), []string{"https://novo/ubuntu/"}},
	}
	for _, tt := range casos {
		aceitos, descartados := filtrarAtualizados(medidas, 24*h, tt.agora)
		var got []string
		for cand := range aceitos {
			got = append(got, cand)
		}
		slices.Sort(got)
		if !slices.Equal(got, tt.aceitos) {
			t.Errorf("agora=%v: aceitos = %v, esperado %v", tt.agora, got, tt.aceitos)
		}
		if len(got)+len(descartados) != len(medidas) {
			t.Errorf("agora=%v: descartados = %v", tt.agora, descartados)
		}
	}
	// Com só dois medidos, logo depois da publicação, o parado há meses
	// pareceria em dia: o limite de abandono o tira.
	dois := map[string]medida{"https://novo/ubuntu/": medidas["https://novo/ubuntu/"], "https://parado/ubuntu/": medidas["https://parado/ubuntu/"]}
	if _, descartados := filtrarAtualizados(dois, 24*h, pub.Add(h)); !slices.Equal(descartados, []string{"https://parado/ubuntu/"}) {
		t.Errorf("descartados = %v, esperado o parado", descartados)
	}
	// O mais rápido aceito ganha, e não o mais rápido de todos.
	aceitos, _ := filtrarAtualizados(medidas, 24*h, pub.Add(3*h))
	if got := escolherMirror(aceitos); got != "https://um-atras/ubuntu/" {
		t.Errorf("escolhido = %q", got)
	}
}

func TestDataRelease(t *testing.T) {
	corpo := []byte("Origin: Ubuntu\nLabel: Ubuntu\nSuite: resolute-updates\nDate: Sun, 20 Dec 2026 15:43:36 UTC\nArchitectures: amd64\n")
	got, ok := dataRelease(corpo)
	if !ok || !got.Equal(time.Date(2026, 12, 20, 15, 43, 36, 0, time.UTC)) {
		t.Errorf("dataRelease = %v, %v", got, ok)
	}
	if got, ok := dataRelease([]byte("Date: Wed, 25 Mar 2026  6:54:38 UTC\n")); !ok || got.Hour() != 6 {
		t.Errorf("dataRelease com a hora de um dígito = %v, %v", got, ok)
	}
	if _, ok := dataRelease([]byte("Origin: Ubuntu\n")); ok {
		t.Error("dataRelease sem Date: deveria falhar")
	}
}

// O status de cada mirror sai da linha dele na página do Launchpad, para
// todos os endereços http(s) dela.
func TestStatusLaunchpad(t *testing.T) {
	page := `<table><tr class="head"><th colspan="2">Brazil</th></tr>
<tr>
  <td><a href="/ubuntu/+mirror/a-archive">A</a></td>
  <td><a href="http://a.exemplo/ubuntu/">http</a> <a href="https://a.exemplo/ubuntu">https</a> <a href="rsync://a.exemplo/ubuntu/">rsync</a></td>
  <td><span class="distromirrorstatusUP">Up to date</span></td>
</tr>
<tr>
  <td><a href="/ubuntu/+mirror/b-archive">B</a></td>
  <td><a href="https://b.exemplo/ubuntu/archive/">https</a></td>
  <td><span class="distromirrorstatusTWODAYSBEHIND">Two days behind</span></td>
</tr></table>`
	got := statusLaunchpad(page)
	want := map[string]string{
		"http://a.exemplo/ubuntu/":          "Up to date",
		"https://a.exemplo/ubuntu/":         "Up to date",
		"https://b.exemplo/ubuntu/archive/": "Two days behind",
	}
	if len(got) != len(want) {
		t.Fatalf("status = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("status[%s] = %q, esperado %q", k, got[k], v)
		}
	}
}

func TestAtrasadoNoLaunchpad(t *testing.T) {
	for st, want := range map[string]bool{
		"Up to date": false, "One hour behind": false, "Six hours behind": false, "Last update unknown": false, "": false,
		"One day behind": true, "Two days behind": true, "One week behind": true,
	} {
		if got := atrasadoNoLaunchpad(st); got != want {
			t.Errorf("atrasadoNoLaunchpad(%q) = %v", st, got)
		}
	}
}
