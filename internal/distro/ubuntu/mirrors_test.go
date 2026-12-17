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
	casos := map[string]string{
		// Ubuntu 22.04 (uma linha) e o deb822 do 24.04 em diante. O
		// security.ubuntu.com fica.
		"deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n":                                                     "deb " + m + " jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n",
		"Types: deb\nURIs: http://archive.ubuntu.com/ubuntu/\nSuites: noble noble-updates\n\nTypes: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n": "Types: deb\nURIs: " + m + "\nSuites: noble noble-updates\n\nTypes: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n",
		// O security que uma versão anterior trocou pelo mirror volta.
		"deb [arch=amd64] http://outro.exemplo/ubuntu/ jammy-security main\n":                                                     "deb [arch=amd64] http://security.ubuntu.com/ubuntu/ jammy-security main\n",
		"URIs: " + m + "\nSuites: noble noble-updates\n\nURIs: mirror://mirrors.ubuntu.com/mirrors.txt\nSuites: noble-security\n": "URIs: " + m + "\nSuites: noble noble-updates\n\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n",
		// Uma entrada que junta a -security com outras fica como está.
		"URIs: http://outro.exemplo/ubuntu/\nSuites: noble noble-security\n": "URIs: http://outro.exemplo/ubuntu/\nSuites: noble noble-security\n",
		// A -security de terceiros e a do ubuntu-ports não mudam.
		"deb http://ports.ubuntu.com/ubuntu-ports noble-security main\n": "deb http://ports.ubuntu.com/ubuntu-ports noble-security main\n",
		"URIs: http://archive.ubuntu.com/ubuntu/\nSuites: noble\n":       "URIs: " + m + "\nSuites: noble\n",
		"URIs: mirror://mirrors.ubuntu.com/mirrors.txt":                  "URIs: " + m,
		// Linux Mint: sem a barra final, e o repositório do Mint fica.
		"deb http://packages.linuxmint.com zara main upstream import backport\ndeb http://archive.ubuntu.com/ubuntu noble main\n": "deb http://packages.linuxmint.com zara main upstream import backport\ndeb " + m + " noble main\n",
		// Os regionais, que o instalador escolhe pelo país, também.
		"deb http://br.archive.ubuntu.com/ubuntu/ noble main\n":       "deb " + m + " noble main\n",
		"URIs: http://br.archive.ubuntu.com/ubuntu/\nSuites: noble\n": "URIs: " + m + "\nSuites: noble\n",
		// Outros endereços não mudam, nem o mirror de uma execução anterior.
		"deb " + m + " noble main\n":                                    "deb " + m + " noble main\n",
		"deb http://br.archive.ubuntu.com.exemplo/ubuntu/ noble main\n": "deb http://br.archive.ubuntu.com.exemplo/ubuntu/ noble main\n",
		"deb http://archive.ubuntu.com/ubuntu-ports noble main\n":       "deb http://archive.ubuntu.com/ubuntu-ports noble main\n",
	}
	for in, want := range casos {
		if got := trocarMirror(in, m); got != want {
			t.Errorf("trocarMirrorUbuntu(%q) = %q, esperado %q", in, got, want)
		}
	}
	// Sem mirror (nenhum respondeu), só o security volta.
	in := "deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb " + m + " jammy-security main\n"
	want := "deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n"
	if got := trocarMirror(in, ""); got != want {
		t.Errorf("trocarMirrorUbuntu sem mirror = %q, esperado %q", got, want)
	}
}
