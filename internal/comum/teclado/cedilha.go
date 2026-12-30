// Package teclado tem os ajustes do teclado que não dependem da distribuição
// nem do desktop.
package teclado

import (
	"fmt"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

// scriptCedilha copia ORIGEM para o ~/.XCompose. Igual, não faz nada;
// diferente, guarda o anterior num backup datado. O -L cobre um link
// quebrado, que o -e não vê e em que o cp se recusa a escrever.
const scriptCedilha = `set -e
src=%s
dst="$HOME/.XCompose"
if [ -e "$dst" ] && cmp -s "$src" "$dst"; then
  echo "O ~/.XCompose já tem a cedilha."
  exit 0
fi
if [ -e "$dst" ] || [ -L "$dst" ]; then
  bak="$dst.bak-$(date +%%Y%%m%%d-%%H%%M%%S)"
  mv "$dst" "$bak"
  echo "Backup do ~/.XCompose anterior: $bak"
fi
cp "$src" "$dst"
`

// ScriptCedilha aplica, como o usuário, o arquivo de composição em origem.
func ScriptCedilha(origem string) string {
	return fmt.Sprintf(scriptCedilha, shQuote(origem))
}

// Cedilha faz ' + c virar ç no layout US Internacional. Quem decide é a
// tabela de composição do idioma do sistema, e a do en_US dá ć; o
// ~/.XCompose inclui essa tabela e só troca a cedilha.
func Cedilha() core.Module {
	return core.Module{
		ID:    "cedilha",
		Grupo: core.GrupoSistema,
		Title: "Cedilha no teclado US Internacional",
		Desc:  "Faz ' + c virar ç (e não ć) com o sistema em inglês, pelo ~/.XCompose, com backup do anterior; não muda o layout do teclado",
		Run:   aplicarCedilha,
	}
}

func aplicarCedilha(c *core.Ctx) error {
	origem := c.Config(core.ArqXCompose)
	if !c.FileExists(origem) {
		c.Log.Warnf("%s não existe: pulando a cedilha.", origem)
		return nil
	}
	c.Log.Infof("Configurando a cedilha no ~/.XCompose...")
	if err := c.AsUser(ScriptCedilha(origem)); err != nil {
		return err
	}
	c.Log.Successf("Cedilha configurada: saia da sessão e entre de novo para ela valer.")
	return nil
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
