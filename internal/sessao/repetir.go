package sessao

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/engine"
)

// Repetir é a linha que roda de novo só os módulos que não terminaram em
// results, com as mesmas opções desta execução: sem o --modules e o --skip
// dela e com o --user escolhido (que pode ter vindo da pergunta). Vazio se
// todos terminaram ou se não há Executavel.
func (s *Sessao) Repetir(results []engine.Result) string {
	ids := engine.NaoConcluidos(results)
	if len(ids) == 0 || s.cfg.Executavel == "" {
		return ""
	}
	partes := []string{"sudo", CitarShell(s.cfg.Executavel)}
	args := s.cfg.Argumentos
	temUser := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		nome, _, comValor := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !strings.HasPrefix(a, "-") {
			nome = ""
		}
		switch nome {
		case "modules", "skip":
			if !comValor {
				i++ // o valor vem no argumento seguinte
			}
			continue
		case "user":
			temUser = true
		}
		partes = append(partes, CitarShell(a))
	}
	if user := s.esc.User; !temUser && user != "" {
		partes = append(partes, "--user", CitarShell(user))
	}
	return strings.Join(append(partes, "--modules", CitarShell(strings.Join(ids, ","))), " ")
}

// Reexecucao é a linha que executa de novo com as mesmas opções desta
// execução (depois de uma atualização, por exemplo).
func (s *Sessao) Reexecucao() string {
	partes := []string{"sudo", CitarShell(s.cfg.Executavel)}
	for _, a := range s.cfg.Argumentos {
		partes = append(partes, CitarShell(a))
	}
	return strings.Join(partes, " ")
}

// CitarShell só põe aspas quando o argumento tem algo que o shell
// interpretaria.
func CitarShell(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t\n'\"\\$`!*?[]{}()<>|&;#~") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
