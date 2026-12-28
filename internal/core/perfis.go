package core

import (
	"fmt"
	"strings"
)

// Perfil decide quais módulos vêm marcados (--perfil). --modules escolhe à
// mão e ignora o perfil; --skip desmarca por cima dele.
type Perfil string

const (
	// PerfilEssencial é o padrão: sistema, terminal, aplicativos, desktop e
	// a limpeza, sem os módulos com cuidado (veja Cuidados).
	PerfilEssencial Perfil = "essencial"
	// PerfilDev é o essencial mais o grupo Desenvolvimento.
	PerfilDev Perfil = "dev"
	// PerfilCompleto é tudo, inclusive a rede e a virtualização e os
	// módulos com cuidado.
	PerfilCompleto Perfil = "completo"
)

// Perfis são os perfis aceitos, na ordem da ajuda.
var Perfis = []Perfil{PerfilEssencial, PerfilDev, PerfilCompleto}

// Cuidados são os módulos que removem algo, trocam uma configuração do
// usuário ou instalam algo pessoal do autor, com o motivo: ficam fora dos
// perfis essencial e dev e aparecem com ⚠ na seleção e na confirmação.
var Cuidados = map[string]string{
	"remover_libreoffice": "remove o LibreOffice instalado",
	"flatpaks_jogos":      "instala lojas e launchers de jogos",
	"shell":               "troca o shell padrão e aplica o tema do autor no ~/.zshrc",
	"deploy_dev":          "ferramenta de deploy dos projetos do autor",
	"menu_apps":           "substitui os favoritos e as pastas do menu (no KDE, os painéis)",
	"openlogi_config":     "troca a configuração do OpenLogi pela do mouse do autor",
	"ptyxis":              "troca o terminal padrão do Cinnamon pelo Ptyxis",
	"gf75":                "só serve ao teclado Epomaker x Aula F75, e a regra UDEV deixa os programas do usuário lerem parte da digitação",
}

// NoPerfil diz se o módulo m vem marcado no perfil p.
func NoPerfil(m Module, p Perfil) bool {
	if p == PerfilCompleto {
		return true
	}
	if _, ok := Cuidados[m.ID]; ok {
		return false
	}
	switch m.Grupo {
	case GrupoRede:
		return false
	case GrupoDesenvolvimento:
		return p == PerfilDev
	}
	return true
}

// LerPerfil converte o valor do --perfil.
func LerPerfil(s string) (Perfil, error) {
	for _, p := range Perfis {
		if string(p) == s {
			return p, nil
		}
	}
	nomes := make([]string, len(Perfis))
	for i, p := range Perfis {
		nomes[i] = string(p)
	}
	return "", fmt.Errorf("perfil desconhecido: %q (use %s)", s, strings.Join(nomes, ", "))
}
