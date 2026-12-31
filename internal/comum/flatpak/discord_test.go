package flatpak

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// rodarRichPresence roda o script duas vezes (a segunda não pode falhar) numa
// home vazia, com um systemctl falso que sai com o código dado.
func rodarRichPresence(t *testing.T, saida, runtime string) (home string) {
	t.Helper()
	for _, bin := range []string{"bash", "systemd-tmpfiles"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " não encontrado")
		}
	}
	home = t.TempDir()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte("#!/bin/sh\nexit "+saida+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		cmd := exec.Command("bash", "-c", scriptRichPresence)
		cmd.Env = append(os.Environ(), "HOME="+home, "XDG_RUNTIME_DIR="+runtime, "PATH="+bin+":"+os.Getenv("PATH"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("script falhou: %v\n%s", err, out)
		}
	}
	return home
}

func conferirLink(t *testing.T, link, want string) {
	t.Helper()
	if got, err := os.Readlink(link); err != nil || got != want {
		t.Errorf("%s -> %q (%v), esperado %q", link, got, err, want)
	}
}

// Na sessão: o link do socket é criado na hora.
func TestRichPresenceNaSessao(t *testing.T) {
	runtime := t.TempDir()
	home := rodarRichPresence(t, "0", runtime)

	conferirLink(t, filepath.Join(runtime, "discord-ipc-0"), "app/com.discordapp.Discord/discord-ipc-0")
	b, err := os.ReadFile(filepath.Join(home, ".config/user-tmpfiles.d/discord-rpc.conf"))
	if want := "L %t/discord-ipc-0 - - - - app/com.discordapp.Discord/discord-ipc-0\n"; err != nil || string(b) != want {
		t.Errorf("discord-rpc.conf = %q (%v), esperado %q", b, err, want)
	}
}

// Fora da sessão: o serviço é habilitado à mão, para o próximo login.
func TestRichPresenceForaDaSessao(t *testing.T) {
	home := rodarRichPresence(t, "1", "")

	conferirLink(t, filepath.Join(home, ".config/systemd/user/basic.target.wants/systemd-tmpfiles-setup.service"),
		"/usr/lib/systemd/user/systemd-tmpfiles-setup.service")
}
