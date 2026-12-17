// Package kde tem os módulos do KDE Plasma: painéis, atalhos, papel de
// parede (com as telas de bloqueio e de login) e o Dolphin. Não sabe a
// distribuição: o que muda nela (os nomes dos pacotes) vem de quem monta a
// lista de módulos.
package kde

import "strings"

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// step encadeia passos, parando no primeiro erro (como o "set -e" do bash).
func step(fns ...func() error) error {
	for _, fn := range fns {
		if err := fn(); err != nil {
			return err
		}
	}
	return nil
}
