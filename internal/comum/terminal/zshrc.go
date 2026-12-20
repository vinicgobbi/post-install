package terminal

import (
	"errors"
	"regexp"
	"strings"
)

// O que o módulo shell garante no ~/.zshrc, por cima do template do Oh My
// Zsh: os plugins, o tema e o ~/.local/bin no PATH.
const (
	linhaPlugins = "plugins=(git zsh-autosuggestions zoxide zsh-syntax-highlighting)"
	linhaTema    = `ZSH_THEME="detail"`
	// O zsh não lê o ~/.profile, que nas distros é quem põe o ~/.local/bin
	// no PATH, e é lá que ficam o claude (instalador nativo) e o
	// deploy-dev. Vem antes do "source $ZSH/oh-my-zsh.sh", para os plugins
	// já acharem o que estiver nessa pasta.
	linhaPath = `export PATH="$HOME/.local/bin:$PATH"`
)

var (
	rePlugins = regexp.MustCompile(`(?m)^plugins=\([^)]*\)[^\n]*$`)
	reTema    = regexp.MustCompile(`(?m)^ZSH_THEME=[^\n]*$`)
	reExport  = regexp.MustCompile(`(?m)^export ZSH=[^\n]*$`)
	reSource  = regexp.MustCompile(`(?m)^source \$ZSH/oh-my-zsh\.sh[^\n]*$`)
)

// errSemOhMyZsh: o .zshrc não carrega o Oh My Zsh, então não há onde pôr
// os plugins e o tema (o módulo troca esse .zshrc pelo template antes).
var errSemOhMyZsh = errors.New(`o ~/.zshrc não tem a linha "source $ZSH/oh-my-zsh.sh"`)

// AjustarZshrc devolve o .zshrc com os plugins, o tema e o PATH do módulo
// shell: troca as linhas plugins=(...) e ZSH_THEME=... que já existirem
// (a de plugins pode ocupar várias linhas) e, faltando alguma, a põe antes
// do "source $ZSH/oh-my-zsh.sh". A linha do PATH vai logo depois do
// "export ZSH=" (ou, sem ele, antes do source). Aplicar de novo não muda
// nada.
func AjustarZshrc(conteudo string) (string, error) {
	if !reSource.MatchString(conteudo) {
		return "", errSemOhMyZsh
	}
	s := trocarOuInserir(conteudo, rePlugins, linhaPlugins)
	s = trocarOuInserir(s, reTema, linhaTema)
	if !strings.Contains(s, linhaPath) {
		if loc := reExport.FindStringIndex(s); loc != nil {
			s = s[:loc[1]] + "\n\n" + linhaPath + s[loc[1]:]
		} else {
			s = antesDoSource(s, linhaPath)
		}
	}
	return s, nil
}

// trocarOuInserir troca a primeira linha que casa com re por linha ou, se
// nenhuma casar, insere linha antes do source do Oh My Zsh.
func trocarOuInserir(s string, re *regexp.Regexp, linha string) string {
	loc := re.FindStringIndex(s)
	if loc == nil {
		return antesDoSource(s, linha)
	}
	return s[:loc[0]] + linha + s[loc[1]:]
}

// antesDoSource insere linha (e uma linha em branco) antes do "source
// $ZSH/oh-my-zsh.sh".
func antesDoSource(s, linha string) string {
	loc := reSource.FindStringIndex(s)
	return s[:loc[0]] + linha + "\n\n" + s[loc[0]:]
}
