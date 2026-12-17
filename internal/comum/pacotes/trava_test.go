package pacotes

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// travasFalsas monta Travas sobre arquivos falsos: inodes dá o dispositivo e
// o inode de cada trava que existe, e pids, os processos rodando.
func travasFalsas(arquivos map[string]string, inodes map[string][3]uint64, pids []int, rpmOstree string) *Travas {
	return &Travas{
		ler: func(p string) ([]byte, error) {
			if d, ok := arquivos[p]; ok {
				return []byte(d), nil
			}
			return nil, fs.ErrNotExist
		},
		inode: func(p string) (uint64, uint64, uint64, bool) {
			i, ok := inodes[p]
			return i[0], i[1], i[2], ok
		},
		processos: func() []int { return pids },
		rpmOstree: func() ([]byte, error) {
			if rpmOstree == "" {
				return nil, errors.New("sem rpm-ostree")
			}
			return []byte(rpmOstree), nil
		},
		proprio: 99,
	}
}

// Linhas reais do /proc/locks com o apt-get instalando (num contêiner do
// Ubuntu 24.04): lock (…003), lock-frontend (…004) e o cache (…540).
const locksApt = `69: POSIX  ADVISORY  WRITE 130 00:5b:13504003 0 EOF
70: POSIX  ADVISORY  WRITE 130 00:5b:13504004 0 EOF
149: POSIX  ADVISORY  WRITE 130 00:5b:13503540 0 EOF
`

var inodesApt = map[string][3]uint64{
	"/var/lib/dpkg/lock-frontend":  {0, 0x5b, 13504004},
	"/var/lib/dpkg/lock":           {0, 0x5b, 13504003},
	"/var/lib/apt/lists/lock":      {0, 0x5b, 13771086},
	"/var/cache/apt/archives/lock": {0, 0x5b, 13503540},
}

func TestTravasPorArquivo(t *testing.T) {
	for _, cc := range []struct {
		nome    string
		locks   string
		comando string
		dono    string // vazio: livre
	}{
		{"apt-get com o apt ocupado", locksApt, "apt-get", "apt-get (PID 130)"},
		{"dpkg com o apt ocupado", locksApt, "/usr/bin/dpkg", "apt-get (PID 130)"},
		{"outro comando não confere", locksApt, "flatpak", ""},
		{"sem travas", "", "apt-get", ""},
		{"só as listas", "3: POSIX  ADVISORY  WRITE 4321 00:5b:13771086 0 EOF\n", "apt-get", "apt.systemd.d (PID 4321)"},
		{"outro arquivo travado", "3: POSIX  ADVISORY  WRITE 4321 00:5b:999 0 EOF\n", "apt-get", ""},
		{"o mesmo inode em outro dispositivo", "3: POSIX  ADVISORY  WRITE 4321 08:01:13504004 0 EOF\n", "apt-get", ""},
		{"quem espera não segura a trava", "3: -> POSIX  ADVISORY  WRITE 4321 00:5b:13504004 0 EOF\n", "apt-get", ""},
		{"a trava do próprio post-install", "3: POSIX  ADVISORY  WRITE 99 00:5b:13504004 0 EOF\n", "apt-get", ""},
		{"processo que já terminou", "3: POSIX  ADVISORY  WRITE 777 00:5b:13504004 0 EOF\n", "apt-get", "o processo 777"},
		{"linha estranha", "3: POSIX\nlixo\n", "apt-get", ""},
	} {
		arquivos := map[string]string{
			"/proc/locks":     cc.locks,
			"/proc/130/comm":  "apt-get\n",
			"/proc/4321/comm": "apt.systemd.d\n",
		}
		dono, ocupada, err := travasFalsas(arquivos, inodesApt, nil, "").Ocupada(cc.comando, []string{"install", "-y", "x"})
		if err != nil || ocupada != (cc.dono != "") || dono != cc.dono {
			t.Errorf("%s: (%q, %v, %v), esperado %q", cc.nome, dono, ocupada, err, cc.dono)
		}
	}
}

// O dnf e o rpm conferem as travas do rpm e a da transação do dnf5 (a do
// PackageKit, a loja, é a mesma).
func TestTravasRpm(t *testing.T) {
	inodes := map[string][3]uint64{
		"/usr/lib/sysimage/rpm/.rpm.lock": {0xfd, 0, 5000},
		"/run/dnf/rpmtransaction.lock":    {0, 0x19, 42},
	}
	arquivos := map[string]string{
		"/proc/locks":     "1: POSIX  ADVISORY  WRITE 2222 00:19:42 0 EOF\n",
		"/proc/2222/comm": "packagekitd\n",
	}
	for _, comando := range []string{"dnf", "dnf5", "rpm"} {
		if dono, ok, _ := travasFalsas(arquivos, inodes, nil, "").Ocupada(comando, nil); !ok || dono != "packagekitd (PID 2222)" {
			t.Errorf("%s: (%q, %v), esperado o packagekitd", comando, dono, ok)
		}
	}
	if _, ok, _ := travasFalsas(arquivos, inodes, nil, "").Ocupada("apt-get", nil); ok {
		t.Error("o apt-get não depende das travas do rpm")
	}
}

// O pacman espera com o db.lck e um programa da libalpm rodando; sem nenhum,
// a trava sobrou e esperar não adianta.
func TestTravasPacman(t *testing.T) {
	alpm := "7f00-7f10 r-xp 00000000 fd:00 123 /usr/lib/libalpm.so.15.0.0\n"
	outro := "7f00-7f10 r-xp 00000000 fd:00 456 /usr/lib/libc.so.6\n"
	for _, cc := range []struct {
		nome     string
		arquivos map[string]string
		dono     string
		erro     bool
	}{
		{"sem a trava", map[string]string{"/proc/10/maps": alpm}, "", false},
		{"pacman rodando", map[string]string{travaPacman: "", "/proc/5/maps": outro, "/proc/10/maps": alpm, "/proc/10/comm": "pacman\n"}, "pacman (PID 10)", false},
		{"pamac rodando", map[string]string{travaPacman: "", "/proc/11/maps": alpm, "/proc/11/comm": "pamac-daemon\n"}, "pamac-daemon (PID 11)", false},
		{"só o próprio post-install", map[string]string{travaPacman: "", "/proc/99/maps": alpm}, "", true},
		{"trava que sobrou", map[string]string{travaPacman: "", "/proc/5/maps": outro}, "", true},
	} {
		dono, ok, err := travasFalsas(cc.arquivos, nil, []int{5, 10, 11, 99}, "").Ocupada("pacman", []string{"-S", "x"})
		if dono != cc.dono || ok != (cc.dono != "") || (err != nil) != cc.erro {
			t.Errorf("%s: (%q, %v, %v)", cc.nome, dono, ok, err)
		}
		if err != nil && !strings.Contains(err.Error(), "sudo rm "+travaPacman) {
			t.Errorf("%s: o erro não diz como apagar a trava: %v", cc.nome, err)
		}
	}
}

// O rpm-ostree espera a transação em andamento; o status não precisa dela.
func TestTravasRpmOstree(t *testing.T) {
	ocupado := `{"deployments": [], "transaction": ["upgrade", "client(id:cli dbus:1.30 unit:session-2.scope uid:0)", "/org/projectatomic/rpmostree1/fedora"]}`
	livre := `{"deployments": [], "transaction": null}`
	for _, cc := range []struct {
		nome   string
		status string
		args   []string
		dono   string
	}{
		{"transação em andamento", ocupado, []string{"install", "x"}, `uma transação "upgrade" do rpm-ostree`},
		{"sem transação", livre, []string{"install", "x"}, ""},
		{"o status não espera", ocupado, []string{"status"}, ""},
		{"rpm-ostree que não responde", "", []string{"upgrade"}, ""},
		{"saída estranha", "não é json", []string{"upgrade"}, ""},
	} {
		dono, ok, err := travasFalsas(nil, nil, nil, cc.status).Ocupada("rpm-ostree", cc.args)
		if err != nil || dono != cc.dono || ok != (cc.dono != "") {
			t.Errorf("%s: (%q, %v, %v), esperado %q", cc.nome, dono, ok, err, cc.dono)
		}
	}
}

// O inode real vem do stat, na mesma codificação do /proc/locks.
func TestInodeReal(t *testing.T) {
	if _, _, ino, ok := inodeReal("/proc/self/exe"); !ok || ino == 0 {
		t.Errorf("inodeReal(/proc/self/exe) = %d, %v", ino, ok)
	}
	if _, _, _, ok := inodeReal("/caminho/que/nao/existe"); ok {
		t.Error("inodeReal de um caminho que não existe")
	}
}

// Uma trava de verdade (fcntl, como a do apt e a do rpm) num arquivo
// temporário aparece no /proc/locks com o dispositivo e o inode do stat.
func TestTravaReal(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "lock")
	f, err := os.Create(caminho)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_WRLCK}); err != nil {
		t.Skipf("sem fcntl neste sistema de arquivos: %v", err)
	}
	tr := NovasTravas()
	tr.proprio = -1 // a trava é deste processo, que aqui conta como outro
	dono, ok := tr.porArquivo([]string{caminho})
	if !ok || !strings.Contains(dono, fmt.Sprintf("(PID %d)", os.Getpid())) {
		t.Errorf("porArquivo = (%q, %v), esperado este processo", dono, ok)
	}
	tr.proprio = os.Getpid()
	if _, ok := tr.porArquivo([]string{caminho}); ok {
		t.Error("a trava do próprio processo não deveria contar")
	}
}
