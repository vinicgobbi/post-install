// Package gvariant monta e lê os valores em texto do GVariant que o gsettings
// e o dconf usam (GNOME e Cinnamon).
package gvariant

import "strings"

// ParseStrv interpreta a saída do gsettings para listas de strings, como
// "['a', 'b']" ou "@as []".
func ParseStrv(s string) []string {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "@as"))
	s = strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	var out []string
	for _, item := range strings.Split(s, ",") {
		if item = strings.Trim(strings.TrimSpace(item), `'"`); item != "" {
			out = append(out, item)
		}
	}
	return out
}

var escape = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

// String monta uma string GVariant, escapando "\" e "'" (sintaxe de texto
// do GVariant), para um valor estranho não quebrar o gsettings/dconf.
func String(s string) string { return "'" + escape.Replace(s) + "'" }

// Strv monta uma lista GVariant de strings (veja String).
func Strv(items []string) string {
	quoted := make([]string, len(items))
	for i, it := range items {
		quoted[i] = String(it)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}
