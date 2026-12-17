package dev

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// InstalarClaudeCode instala o Claude Code com instalar e copia a
// configuração. Antes era sempre o "curl | bash" do instalador nativo, sem
// nada conferido; agora, onde há repositório oficial assinado (apt e dnf,
// canal stable, chave conferida pelo fingerprint), é por ele. Quem já tem
// o instalador nativo (~/.local/bin/claude, que se atualiza sozinho) fica
// com ele: as duas instalações juntas só confundiriam o PATH.
func InstalarClaudeCode(c *core.Ctx, instalar func() error) error {
	c.Log.Infof("Instalando o Claude Code...")
	// Na box do Silverblue, a home é a mesma do host: consulta por ele.
	hc := c.NoHost()
	home, err := usuario.Home(hc)
	if err != nil {
		return err
	}
	if nativo := filepath.Join(home, ".local/bin/claude"); hc.FileExists(nativo) {
		c.Log.Infof("Claude Code já instalado pelo instalador nativo (%s, que se atualiza sozinho): mantendo.", nativo)
	} else if err := instalar(); err != nil {
		return err
	} else {
		c.Log.Successf("Claude Code instalado para %s.", c.User)
	}
	return copiarConfigClaude(c)
}

// scriptCopiarClaude define copiar ORIGEM RELATIVO, que copia um arquivo
// para ~/.claude/RELATIVO. Um arquivo diferente que já esteja lá vai antes
// para um backup com a data; um igual é só regravado.
const scriptCopiarClaude = `set -e
ts=$(date +%Y%m%d-%H%M%S)
copiar() {
  dst="$HOME/.claude/$2"
  mkdir -p "$(dirname "$dst")"
  if [ -e "$dst" ] && ! cmp -s "$1" "$dst"; then
    mv "$dst" "$dst.bak-$ts"
    echo "Backup do anterior: $dst.bak-$ts"
  fi
  cp "$1" "$dst"
}
`

// copiarConfigClaude copia o conteúdo de ClaudeDir (menos o README.md da
// raiz) para ~/.claude do usuário alvo, mantendo as subpastas. No
// Silverblue, roda na box (a home dela), lendo os arquivos do host por
// /run/host.
func copiarConfigClaude(c *core.Ctx) error {
	arquivos := arquivosClaude(c)
	if len(arquivos) == 0 {
		c.Log.Warnf("Nenhum arquivo em %s — pulando a configuração do Claude Code.", c.ClaudeDir)
		return nil
	}
	c.Log.Infof("Copiando a configuração de %s para ~/.claude...", c.ClaudeDir)
	var b strings.Builder
	b.WriteString(scriptCopiarClaude)
	for _, rel := range arquivos {
		origem := c.CaminhoDoHost(filepath.Join(c.ClaudeDir, rel))
		fmt.Fprintf(&b, "copiar %s %s\n", shQuote(origem), shQuote(rel))
	}
	if err := c.AsUser(b.String()); err != nil {
		return err
	}
	c.Log.Successf("Configuração do Claude Code copiada (%d arquivo(s)).", len(arquivos))
	return nil
}

// arquivosClaude lista, relativos a ClaudeDir, os arquivos comuns a copiar
// (sem links e sem o README.md da raiz), sempre lidos do host.
func arquivosClaude(c *core.Ctx) []string {
	if c.ClaudeDir == "" {
		return nil
	}
	var out []string
	_ = c.NoHost().WalkDir(c.ClaudeDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(c.ClaudeDir, p)
		if err != nil || rel == "README.md" {
			return nil
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return out
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
