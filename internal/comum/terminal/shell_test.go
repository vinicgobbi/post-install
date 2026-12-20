package terminal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
)

// O conteúdo do .zshrc sai de entre os marcadores, com o que o login shell
// ou a distrobox escreverem antes ou depois descartado.
func TestExtrairZshrc(t *testing.T) {
	saida := "Bem-vindo!\nStarting container...\n" + inicioZshrc + "plugins=(git)\nsource $ZSH/oh-my-zsh.sh\n" + fimZshrc + "lixo"
	got, err := extrairZshrc(saida)
	if err != nil {
		t.Fatal(err)
	}
	if want := "plugins=(git)\nsource $ZSH/oh-my-zsh.sh\n"; got != want {
		t.Errorf("extrairZshrc = %q, esperado %q", got, want)
	}
	if _, err := extrairZshrc("sem marcadores"); err == nil {
		t.Error("esperado erro sem os marcadores")
	}
}

// repoFalso cria o repositório git nome.git com os arquivos dados e
// devolve a URL (file://) e o commit. O allowAnySHA1InWant deixa buscar o
// commit pelo SHA, como o GitHub deixa.
func repoFalso(t *testing.T, nome string, arquivos map[string]string) repo.Pin {
	t.Helper()
	dir := filepath.Join(t.TempDir(), nome+".git")
	for arq, conteudo := range arquivos {
		p := filepath.Join(dir, arq)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(t, dir, "init", "--quiet")
	git(t, dir, "config", "uploadpack.allowAnySHA1InWant", "true")
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.name=teste", "-c", "user.email=teste@exemplo.test", "commit", "--quiet", "-m", "inicial")
	commit := strings.TrimSpace(git(t, dir, "rev-parse", "HEAD"))
	return repo.Pin{Repo: "file://" + dir, Commit: commit}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// rodarScript roda o script com home como HOME.
func rodarScript(t *testing.T, home, script string) string {
	t.Helper()
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("script falhou: %v\n%s", err, out)
	}
	return string(out)
}

func lerArquivo(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// O ScriptZsh de verdade, numa home vazia e de novo por cima dela: instala
// o Oh My Zsh e o plugin nos commits fixados, copia os arquivos para o
// custom, guarda o .zshrc que não carregava o Oh My Zsh e começa do
// template; na segunda vez, mantém o que já está instalado.
func TestScriptZsh(t *testing.T) {
	for _, bin := range []string{"bash", "git"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skipf("%s não encontrado", bin)
		}
	}
	z := Zsh{
		OhMyZsh: repoFalso(t, "ohmyzsh", map[string]string{"oh-my-zsh.sh": "# omz\n", "templates/zshrc.zsh-template": templateOMZ}),
		Plugins: []repo.Pin{repoFalso(t, "zsh-autosuggestions", map[string]string{"zsh-autosuggestions.zsh": "# plugin\n"})},
	}

	config := t.TempDir()
	if err := os.MkdirAll(filepath.Join(config, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "aliases.zsh"), []byte("alias ll='ls -l'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "themes/detail.zsh-theme"), []byte("# tema\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("# o .zshrc da distro\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := ScriptZsh(z, []string{"aliases.zsh", "themes/detail.zsh-theme"}, config)
	rodarScript(t, home, script)

	omz := filepath.Join(home, ".oh-my-zsh")
	if got := strings.TrimSpace(git(t, omz, "rev-parse", "HEAD")); got != z.OhMyZsh.Commit {
		t.Errorf("Oh My Zsh no commit %s, esperado %s", got, z.OhMyZsh.Commit)
	}
	if got := strings.TrimSpace(git(t, omz, "symbolic-ref", "--short", "HEAD")); got != "master" {
		t.Errorf("Oh My Zsh na branch %q, esperado master (a que o omz update puxa)", got)
	}
	if got := strings.TrimSpace(git(t, omz, "config", "oh-my-zsh.branch")); got != "master" {
		t.Errorf("oh-my-zsh.branch = %q", got)
	}
	pluginDir := filepath.Join(omz, "custom/plugins/zsh-autosuggestions")
	if got := strings.TrimSpace(git(t, pluginDir, "rev-parse", "HEAD")); got != z.Plugins[0].Commit {
		t.Errorf("plugin no commit %s, esperado %s", got, z.Plugins[0].Commit)
	}
	if got := lerArquivo(t, filepath.Join(omz, "custom/themes/detail.zsh-theme")); got != "# tema\n" {
		t.Errorf("tema copiado = %q", got)
	}
	if got := lerArquivo(t, filepath.Join(home, ".zshrc.pre-oh-my-zsh")); got != "# o .zshrc da distro\n" {
		t.Errorf(".zshrc.pre-oh-my-zsh = %q", got)
	}
	if got := lerArquivo(t, filepath.Join(home, ".zshrc")); got != templateOMZ {
		t.Errorf(".zshrc = %q, esperado o template", got)
	}
	if entradas, _ := filepath.Glob(filepath.Join(home, ".oh-my-zsh*.post-install-*")); len(entradas) > 0 {
		t.Errorf("sobrou pasta temporária: %v", entradas)
	}

	// Segunda vez: o .zshrc já carrega o Oh My Zsh e fica; um alias mudado
	// à mão vai para o backup e volta a ser o do pacote.
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte(templateOMZ+"# meu\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(omz, "custom/aliases.zsh"), []byte("alias x=y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := rodarScript(t, home, script)
	if !strings.Contains(out, "Oh My Zsh já instalado") || !strings.Contains(out, "Plugin zsh-autosuggestions já instalado") {
		t.Errorf("reexecução não manteve o que já estava instalado:\n%s", out)
	}
	if got := lerArquivo(t, filepath.Join(home, ".zshrc")); got != templateOMZ+"# meu\n" {
		t.Errorf(".zshrc mudou na reexecução: %q", got)
	}
	if got := lerArquivo(t, filepath.Join(omz, "custom/aliases.zsh")); got != "alias ll='ls -l'\n" {
		t.Errorf("aliases.zsh = %q", got)
	}
	if backups, _ := filepath.Glob(filepath.Join(omz, "custom/aliases.zsh.bak-*")); len(backups) != 1 {
		t.Errorf("backups do aliases.zsh = %v, esperado 1", backups)
	}
}
