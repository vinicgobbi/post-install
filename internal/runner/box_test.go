package runner

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/runlog"
)

// hostBox grava as consultas recebidas e responde só as da lista.
type hostBox struct {
	respostas map[string]string
	vistas    []string
}

func (h *hostBox) Consultar(name string, args []string) ([]byte, []byte, error) {
	k := strings.Join(append([]string{name}, args...), " ")
	h.vistas = append(h.vistas, k)
	for sufixo, out := range h.respostas {
		if strings.HasSuffix(k, sufixo) {
			return []byte(out), nil, nil
		}
	}
	return nil, nil, errors.New("exit status 1")
}

func (h *hostBox) LookPath(string) (string, error) { return "/usr/bin/x", nil }
func (h *hostBox) FS() fs.FS                       { return fstest.MapFS{} }
func (h *hostBox) Transport() http.RoundTripper    { return nil }
func (h *hostBox) ultima() string                  { return h.vistas[len(h.vistas)-1] }
func runnerBox(t *testing.T, h Host) (*Runner, *[]string) {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	var linhas []string
	log.SetSink(func(e runlog.Entry) { linhas = append(linhas, e.Text) })
	r := &Runner{Ctx: context.Background(), Log: log, User: "ana", DryRun: true, WorkDir: "/tmp/pi-1", Host: h}
	return r.NaBox("dev"), &linhas
}

// Os comandos na box passam pelo su do usuário e pelo distrobox enter; os
// que alteram o sistema usam o sudo da box, e os caminhos do WorkDir viram
// os de /run/host.
func TestComandoBox(t *testing.T) {
	r, _ := runnerBox(t, &hostBox{})
	name, args := r.comandoBox([]string{"ACCEPT_EULA=Y"}, true, "install", "-m", "0644", "/tmp/pi-1/chave.asc", "/etc/pki/rpm-gpg/chave asc")
	if name != "su" || args[0] != "-s" || args[3] != "ana" {
		t.Fatalf("comando inesperado: %s %q", name, args)
	}
	script := args[len(args)-1]
	want := "distrobox enter --no-tty --no-workdir --name dev -- sudo env ACCEPT_EULA=Y install -m 0644 /run/host/tmp/pi-1/chave.asc '/etc/pki/rpm-gpg/chave asc'"
	if !strings.HasSuffix(script, want) {
		t.Errorf("script = %q\nesperado o final %q", script, want)
	}
	_, args = r.comandoBox(nil, false, "rpm", "-q", "git")
	if s := args[len(args)-1]; !strings.HasSuffix(s, "-- rpm -q git") || strings.Contains(s, "sudo") {
		t.Errorf("consulta na box não deveria usar o sudo: %q", s)
	}
}

func TestBoxDryRun(t *testing.T) {
	r, linhas := runnerBox(t, &hostBox{})
	for _, f := range []func() error{
		func() error { return r.Run("dnf", "install", "-y", "git") },
		func() error { return r.WriteFile("/etc/yum.repos.d/x.repo", "abc", 0o644) },
		func() error { return r.MkdirAll("/opt/x", 0o755) },
		func() error { return r.Symlink("/usr/bin/a", "/usr/local/bin/b") },
		func() error { return r.AsUser("echo /tmp/pi-1/arquivo") },
		func() error { return r.Download("https://exemplo.test/a", "/tmp/pi-1/a") },
	} {
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"[dry-run] [box dev] dnf install -y git",
		"[dry-run] [box dev] escrever /etc/yum.repos.d/x.repo (3 bytes)",
		"[dry-run] [box dev] mkdir -p -m 755 /opt/x",
		"[dry-run] [box dev] ln -sfn /usr/bin/a /usr/local/bin/b",
		"[dry-run] [box dev] como ana: echo /run/host/tmp/pi-1/arquivo",
		// O download continua no host.
		"[dry-run] baixar https://exemplo.test/a -> /tmp/pi-1/a",
	}
	if !slices.Equal(*linhas, want) {
		t.Errorf("log =\n%s\nesperado\n%s", strings.Join(*linhas, "\n"), strings.Join(want, "\n"))
	}
}

// As consultas (Probe, LookPath, ReadFile...) vão para dentro da box, e o
// NoHost volta para o host.
func TestBoxConsultas(t *testing.T) {
	h := &hostBox{respostas: map[string]string{
		"-- sh -c 'command -v \"$1\"' sh git": "/usr/bin/git\n",
		"-- cat /etc/os-release":              "ID=fedora\n",
	}}
	r, _ := runnerBox(t, h)
	if p, err := r.LookPath("git"); err != nil || p != "/usr/bin/git" {
		t.Errorf("LookPath(git) na box = %q, %v", p, err)
	}
	if r.Exists("zsh") {
		t.Error("zsh não deveria existir na box")
	}
	if b, err := r.ReadFile("/etc/os-release"); err != nil || string(b) != "ID=fedora\n" {
		t.Errorf("ReadFile na box = %q, %v", b, err)
	}
	if _, err := r.ReadFile("/nada"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("arquivo ausente na box deveria ser fs.ErrNotExist: %v", err)
	}
	if r.FileExists("/etc/passwd") {
		t.Error("FileExists deveria consultar a box")
	}
	if !strings.Contains(h.ultima(), "distrobox enter") || !strings.Contains(h.ultima(), "-- test -e /etc/passwd") {
		t.Errorf("FileExists não consultou a box: %q", h.ultima())
	}
	if _, err := r.Stat("/etc"); !errors.Is(err, errNaoNaBox) {
		t.Errorf("Stat na box deveria falhar com errNaoNaBox: %v", err)
	}
	r.NoHost().Probe("rpm", "-q", "git")
	if h.ultima() != "rpm -q git" {
		t.Errorf("NoHost deveria consultar o host: %q", h.ultima())
	}
}

func TestCitar(t *testing.T) {
	for in, want := range map[string]string{
		"git":       "git",
		"a b":       "'a b'",
		"it's":      `'it'\''s'`,
		"/x/y-z.rc": "/x/y-z.rc",
		"$HOME":     "'$HOME'",
	} {
		if got := citar(in); got != want {
			t.Errorf("citar(%q) = %q, esperado %q", in, got, want)
		}
	}
}
