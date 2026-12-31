package core

import (
	"errors"
	"strings"
	"unicode"
)

// IdentidadeGit é o autor dos commits do usuário alvo: o user.name e o
// user.email da configuração global do Git dele.
type IdentidadeGit struct {
	Nome  string
	Email string
}

// Vazia diz se não há identidade (a do usuário não é alterada).
func (i IdentidadeGit) Vazia() bool { return i == IdentidadeGit{} }

// String é a identidade como o Git a mostra: Nome <email>.
func (i IdentidadeGit) String() string { return i.Nome + " <" + i.Email + ">" }

// Conferir diz se a identidade serve para os commits. A vazia vale: é a que
// não altera nada.
func (i IdentidadeGit) Conferir() error {
	if i.Vazia() {
		return nil
	}
	if i.Nome == "" || i.Email == "" {
		return errors.New("informe o nome e o e-mail do Git, ou nenhum dos dois")
	}
	// O Git descarta esses caracteres ao gravar o autor no commit.
	invalido := func(r rune) bool { return r == '<' || r == '>' || unicode.IsControl(r) }
	if strings.ContainsFunc(i.Nome, invalido) {
		return errors.New("o nome do Git não pode ter <, > nem caracteres de controle")
	}
	antes, depois, _ := strings.Cut(i.Email, "@")
	if antes == "" || depois == "" || strings.Contains(depois, "@") ||
		strings.ContainsFunc(i.Email, func(r rune) bool { return invalido(r) || unicode.IsSpace(r) }) {
		return errors.New("e-mail do Git inválido: use o formato nome@dominio")
	}
	return nil
}
