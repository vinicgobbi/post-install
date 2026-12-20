package terminal

import (
	"errors"
	"strings"
	"testing"
)

// templateOMZ é o trecho do templates/zshrc.zsh-template do Oh My Zsh que
// importa ao módulo.
const templateOMZ = `# Path to your Oh My Zsh installation.
export ZSH="$HOME/.oh-my-zsh"

# ZSH_THEME_RANDOM_CANDIDATES=( "robbyrussell" "agnoster" )
ZSH_THEME="robbyrussell"

plugins=(git)

source $ZSH/oh-my-zsh.sh
`

func TestAjustarZshrcNoTemplate(t *testing.T) {
	got, err := AjustarZshrc(templateOMZ)
	if err != nil {
		t.Fatal(err)
	}
	want := `# Path to your Oh My Zsh installation.
export ZSH="$HOME/.oh-my-zsh"

export PATH="$HOME/.local/bin:$PATH"

# ZSH_THEME_RANDOM_CANDIDATES=( "robbyrussell" "agnoster" )
ZSH_THEME="detail"

plugins=(git zsh-autosuggestions zoxide zsh-syntax-highlighting)

source $ZSH/oh-my-zsh.sh
`
	if got != want {
		t.Errorf("AjustarZshrc =\n%s\nesperado\n%s", got, want)
	}
}

// Rodar de novo (a reexecução do post-install) não muda nada.
func TestAjustarZshrcIdempotente(t *testing.T) {
	uma, err := AjustarZshrc(templateOMZ)
	if err != nil {
		t.Fatal(err)
	}
	duas, err := AjustarZshrc(uma)
	if err != nil {
		t.Fatal(err)
	}
	if uma != duas {
		t.Errorf("segunda aplicação mudou o .zshrc:\n%s\n---\n%s", uma, duas)
	}
}

// A lista de plugins em várias linhas vira a linha do módulo.
func TestAjustarZshrcPluginsEmVariasLinhas(t *testing.T) {
	in := "export ZSH=\"$HOME/.oh-my-zsh\"\nplugins=(\n  git\n  docker\n)\nsource $ZSH/oh-my-zsh.sh\n"
	got, err := AjustarZshrc(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "\n"+linhaPlugins+"\n") || strings.Contains(got, "docker") {
		t.Errorf("plugins não trocados:\n%s", got)
	}
}

// Sem as linhas de tema, plugins e export ZSH, tudo vai antes do source, e
// o que vem depois dele fica como está.
func TestAjustarZshrcSemAsLinhas(t *testing.T) {
	in := "source $ZSH/oh-my-zsh.sh\nalias ll='ls -l'\n"
	got, err := AjustarZshrc(in)
	if err != nil {
		t.Fatal(err)
	}
	want := linhaPlugins + "\n\n" + linhaTema + "\n\n" + linhaPath + "\n\n" + in
	if got != want {
		t.Errorf("AjustarZshrc =\n%s\nesperado\n%s", got, want)
	}
}

// Um .zshrc que não carrega o Oh My Zsh é erro (o módulo troca esse .zshrc
// pelo template antes de ajustar).
func TestAjustarZshrcSemOhMyZsh(t *testing.T) {
	if _, err := AjustarZshrc("alias ll='ls -l'\n"); !errors.Is(err, errSemOhMyZsh) {
		t.Errorf("erro = %v, esperado errSemOhMyZsh", err)
	}
}
