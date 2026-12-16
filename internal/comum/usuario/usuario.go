// Package usuario trata do usuário alvo da execução: a home dele e as cópias
// da configuração dele que a execução substitui.
package usuario

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// dirBackup é onde ficam, no home do usuário alvo, as cópias da
// configuração dele que a execução substitui (dumps do dconf, arquivos do
// Plasma). Expandido pelo shell do c.AsUser.
func dirBackup() string {
	return `"$HOME/.local/share/post-install/backups/` + runner.Marca + `"`
}

// BackupDconf devolve o trecho de script (para c.AsUser, com set -e) que
// guarda o dump de um caminho do dconf antes de ele ser alterado. Só a
// primeira cópia da execução fica, que é a do estado original. Para
// restaurar: dconf reset -f <caminho> e dconf load <caminho> < <arquivo>.
func BackupDconf(caminho string) string {
	nome := strings.Trim(strings.ReplaceAll(caminho, "/", "_"), "_") + ".dconf"
	d := dirBackup()
	return "mkdir -p " + d + "\n" +
		"[ -e " + d + "/" + nome + " ] || dconf dump " + shQuote(caminho) + " > " + d + "/" + nome + "\n"
}

// BackupArquivo é o BackupDconf para um arquivo do usuário (se existir).
func BackupArquivo(arquivo string) string {
	d := dirBackup()
	destino := d + "/" + filepath.Base(arquivo)
	return "if [ -f " + shQuote(arquivo) + " ] && [ ! -e " + destino + " ]; then mkdir -p " + d + " && cp -p " + shQuote(arquivo) + " " + destino + "; fi\n"
}

// Home devolve a home do usuário alvo (via NSS, cobrindo contas de domínio).
func Home(c *core.Ctx) (string, error) {
	return HomeDe(c, c.User)
}

// HomeDe devolve a home de um usuário (via NSS).
func HomeDe(c *core.Ctx, usuario string) (string, error) {
	out, err := c.Output("getent", "passwd", usuario)
	if err != nil {
		return "", err
	}
	campos := strings.Split(strings.TrimSpace(out), ":")
	if len(campos) < 6 || campos[5] == "" {
		return "", fmt.Errorf("não foi possível descobrir a home de %s", usuario)
	}
	return campos[5], nil
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
