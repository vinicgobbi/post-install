// Package terminal tem as peças dos módulos de terminal que mais de uma
// distribuição usa: as ferramentas e o Zsh.
package terminal

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Zsh é o código de terceiros que o módulo shell instala, nos commits
// fixados (veja o pacote pins): o Oh My Zsh e os plugins de fora dele, na
// ordem do plugins=(...) do .zshrc.
type Zsh struct {
	OhMyZsh repo.Pin
	Plugins []repo.Pin
}

// ConfigurarShell instala os pacotes, põe o Zsh como shell padrão e aplica
// o Oh My Zsh, os plugins, o tema e o .zshrc (veja AplicarZsh) e a Nerd
// Font.
func ConfigurarShell(c *core.Ctx, z Zsh, pkgs ...string) error {
	c.Log.Infof("Configurando o Zsh e o Oh My Zsh para %s...", c.User)
	if err := c.Pacotes.Instalar(c, nil, pkgs...); err != nil {
		return err
	}

	// chsh só aceita contas presentes de fato em /etc/passwd; contas de
	// domínio (AD/LDAP via sssd/winbind) resolvem por NSS, mas não estão
	// no arquivo. A resolução restrita à fonte "files" distingue os casos.
	if c.Probe("getent", "-s", "files", "passwd", c.User) {
		zsh, err := c.LookPath("zsh")
		if err != nil {
			return fmt.Errorf("zsh não encontrado: %w", err)
		}
		if err := c.Run("chsh", "-s", zsh, c.User); err != nil {
			return err
		}
	} else {
		c.Log.Warnf("'%s' é uma conta de domínio (AD/LDAP), não local: pulando 'chsh' (não dá para trocar o shell padrão por aqui nesse caso).", c.User)
	}

	if err := AplicarZsh(c, z); err != nil {
		return err
	}
	InstalarNerdFont(c)
	c.Log.Successf("Zsh e Oh My Zsh configurados para %s.", c.User)
	return nil
}

// AplicarZsh põe na home de quem c alcança (na box do Silverblue, a home
// dela) o Oh My Zsh e os plugins, os arquivos de Config/comum/zsh no
// custom do Oh My Zsh e o .zshrc com os plugins, o tema e o PATH. Os
// arquivos do pacote são lidos do host (na box, por /run/host).
func AplicarZsh(c *core.Ctx, z Zsh) error {
	if err := c.AsUser(ScriptZsh(z, arquivosZsh(c), c.CaminhoDoHost(c.Config(core.DirZsh)))); err != nil {
		return err
	}
	return ajustarZshrcDoUsuario(c)
}

// scriptBaseZsh define clonar URL COMMIT DESTINO, que baixa só o commit
// fixado (sem histórico) numa pasta temporária e a move para o destino no
// fim, para uma falha no meio não deixar uma pasta pela metade que a
// reexecução tomaria por instalada; e copiar ORIGEM RELATIVO, que copia um
// arquivo para o custom do Oh My Zsh, com backup datado de um diferente que
// já esteja lá. O umask é o do install.sh do Oh My Zsh: sem escrita para o
// grupo e os outros, senão o compinit recusa as pastas.
const scriptBaseZsh = `set -e
umask g-w,o-w
ZSH="$HOME/.oh-my-zsh"
ts=$(date +%Y%m%d-%H%M%S)
clonar() {
  tmp="$3.post-install-$$"
  rm -rf "$tmp"
  git init --quiet "$tmp"
  git -C "$tmp" remote add origin "$1"
  git -C "$tmp" fetch --quiet --depth 1 origin "$2"
  git -C "$tmp" -c advice.detachedHead=false checkout --quiet FETCH_HEAD
  mkdir -p "$(dirname "$3")"
  mv "$tmp" "$3"
}
copiar() {
  dst="$ZSH/custom/$2"
  mkdir -p "$(dirname "$dst")"
  if [ -e "$dst" ] && ! cmp -s "$1" "$dst"; then
    mv "$dst" "$dst.bak-$ts"
    echo "Backup do anterior: $dst.bak-$ts"
  fi
  cp "$1" "$dst"
}
`

// scriptOhMyZsh instala o Oh My Zsh como o install.sh dele faria (mesma
// configuração do git e a branch master, que o "omz update" puxa), mas no
// commit fixado. Já instalado, fica como está: ele se atualiza sozinho.
const scriptOhMyZsh = `if [ -d "$ZSH" ]; then
  echo "Oh My Zsh já instalado em $ZSH: mantendo (ele se atualiza sozinho)."
else
  clonar %[1]s %[2]s "$ZSH"
  git -C "$ZSH" config core.eol lf
  git -C "$ZSH" config core.autocrlf false
  git -C "$ZSH" config fsck.zeroPaddedFilemode ignore
  git -C "$ZSH" config fetch.fsck.zeroPaddedFilemode ignore
  git -C "$ZSH" config receive.fsck.zeroPaddedFilemode ignore
  git -C "$ZSH" config oh-my-zsh.remote origin
  git -C "$ZSH" config oh-my-zsh.branch master
  git -C "$ZSH" checkout --quiet -b master
  echo "Oh My Zsh instalado em $ZSH."
fi
`

// scriptPlugin instala um plugin no custom do Oh My Zsh; um já instalado
// fica como está.
const scriptPlugin = `if [ -d "$ZSH/custom/plugins/%[1]s" ]; then
  echo "Plugin %[1]s já instalado: mantendo."
else
  clonar %[2]s %[3]s "$ZSH/custom/plugins/%[1]s"
fi
`

// scriptTemplateZshrc faz o que o install.sh do Oh My Zsh faz com o
// .zshrc, mas só quando ele não existe ou não carrega o Oh My Zsh: guarda o
// atual em .zshrc.pre-oh-my-zsh (o nome que o uninstall.sh dele procura;
// havendo um, o novo leva a data) e começa do template.
const scriptTemplateZshrc = `if [ ! -e "$HOME/.zshrc" ] || ! grep -q 'oh-my-zsh\.sh' "$HOME/.zshrc"; then
  if [ -e "$HOME/.zshrc" ] || [ -h "$HOME/.zshrc" ]; then
    antigo="$HOME/.zshrc.pre-oh-my-zsh"
    [ -e "$antigo" ] && antigo="$antigo-$ts"
    mv "$HOME/.zshrc" "$antigo"
    echo "O ~/.zshrc anterior não carregava o Oh My Zsh: guardado em $antigo."
  fi
  cp "$ZSH/templates/zshrc.zsh-template" "$HOME/.zshrc"
fi
`

// ScriptZsh instala, como o usuário, o Oh My Zsh e os plugins de z, copia
// os arquivos (relativos a dir) para o custom do Oh My Zsh e garante um
// .zshrc que carrega o Oh My Zsh.
func ScriptZsh(z Zsh, arquivos []string, dir string) string {
	var b strings.Builder
	b.WriteString(scriptBaseZsh)
	fmt.Fprintf(&b, scriptOhMyZsh, shQuote(z.OhMyZsh.Repo), shQuote(z.OhMyZsh.Commit))
	for _, p := range z.Plugins {
		fmt.Fprintf(&b, scriptPlugin, nomePlugin(p), shQuote(p.Repo), shQuote(p.Commit))
	}
	for _, rel := range arquivos {
		fmt.Fprintf(&b, "copiar %s %s\n", shQuote(path.Join(filepath.ToSlash(dir), rel)), shQuote(rel))
	}
	b.WriteString(scriptTemplateZshrc)
	return b.String()
}

// nomePlugin é o nome do plugin (o da pasta e o do plugins=(...)): o do
// repositório, sem o .git.
func nomePlugin(p repo.Pin) string {
	return path.Base(strings.TrimSuffix(p.Repo, ".git"))
}

// arquivosZsh lista, relativos a Config/comum/zsh, os arquivos comuns a
// copiar para o custom do Oh My Zsh (sem links), sempre lidos do host.
func arquivosZsh(c *core.Ctx) []string {
	dir := c.Config(core.DirZsh)
	var out []string
	_ = c.NoHost().WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if rel, err := filepath.Rel(dir, p); err == nil {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	if len(out) == 0 {
		c.Log.Warnf("Nenhum arquivo em %s: o Oh My Zsh fica sem os aliases e o tema do autor.", dir)
	}
	return out
}

// lerZshrc é a consulta do .zshrc do usuário. O conteúdo vem entre dois
// marcadores: o login shell do su (o .profile do usuário) e a entrada na
// distrobox podem escrever no stdout, e isso não pode ir parar no .zshrc.
const (
	inicioZshrc = "<<<post-install:zshrc>>>\n"
	fimZshrc    = "<<<post-install:fim>>>"
	lerZshrc    = `printf '%s\n' '<<<post-install:zshrc>>>'; cat "$HOME/.zshrc"; printf '%s' '<<<post-install:fim>>>'`
)

// extrairZshrc tira o conteúdo do .zshrc da saída de lerZshrc.
func extrairZshrc(saida string) (string, error) {
	_, depois, ok := strings.Cut(saida, inicioZshrc)
	if !ok {
		return "", fmt.Errorf("saída sem o marcador de início: %q", saida)
	}
	conteudo, _, ok := strings.Cut(depois, fimZshrc)
	if !ok {
		return "", fmt.Errorf("saída sem o marcador de fim: %q", saida)
	}
	return conteudo, nil
}

// scriptGravarZshrc grava o novo .zshrc (seguindo um link, se for um), com
// backup datado do anterior.
const scriptGravarZshrc = `set -e
ts=$(date +%%Y%%m%%d-%%H%%M%%S)
cp "$HOME/.zshrc" "$HOME/.zshrc.bak-$ts"
printf '%%s' %s > "$HOME/.zshrc"
echo "Backup do ~/.zshrc anterior: $HOME/.zshrc.bak-$ts"
`

// ajustarZshrcDoUsuario lê o .zshrc do usuário, aplica AjustarZshrc e, se
// mudou, grava o resultado. No dry-run o script anterior não rodou (o
// .zshrc pode nem existir ainda): sem conseguir ler, só descreve o passo.
func ajustarZshrcDoUsuario(c *core.Ctx) error {
	saida, err := c.OutputAsUser(lerZshrc)
	if err != nil {
		if c.DryRun {
			c.Log.Infof("[dry-run] ajustar o ~/.zshrc: %s, %s e %s", linhaPlugins, linhaTema, linhaPath)
			return nil
		}
		return fmt.Errorf("lendo o ~/.zshrc: %w", err)
	}
	atual, err := extrairZshrc(saida)
	if err != nil {
		return fmt.Errorf("lendo o ~/.zshrc: %w", err)
	}
	novo, err := AjustarZshrc(atual)
	if err != nil {
		return err
	}
	if novo == atual {
		c.Log.Infof("O ~/.zshrc já tem os plugins, o tema e o PATH.")
		return nil
	}
	return c.AsUser(fmt.Sprintf(scriptGravarZshrc, shQuote(novo)))
}

// Shell é o módulo do Zsh e do Oh My Zsh; pkgs são os pacotes que cada
// distribuição precisa (o Fedora acrescenta o util-linux, que traz o chsh).
func Shell(z Zsh, pkgs ...string) core.Module {
	return core.Module{
		ID:    "shell",
		Grupo: core.GrupoTerminal,
		Title: "Zsh e Oh My Zsh",
		Desc:  "Zsh como shell padrão, com o Oh My Zsh, os plugins (autosuggestions, syntax-highlighting e zoxide), o tema, os aliases do autor e a FiraCode Nerd Font (ícones do ls)",
		Run: func(c *core.Ctx) error {
			return ConfigurarShell(c, z, pkgs...)
		},
	}
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
