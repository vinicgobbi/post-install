package gnome

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/gvariant"
	"github.com/vinicgobbi/post-install/internal/comum/menu"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e",
	"í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")

// idPasta gera o ID (nome da chave no dconf) a partir do nome:
// "Comunicação" -> "comunicacao".
func idPasta(nome string) string {
	var b strings.Builder
	for _, r := range semAcento.Replace(strings.ToLower(nome)) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// gvStrv é strv com o tipo explícito quando vazia: no "dconf load" não há
// schema, e "[]" sozinho não diz que é uma lista de strings.
func gvStrv(items []string) string {
	if len(items) == 0 {
		return "@as []"
	}
	return gvariant.Strv(items)
}

// diretorioExiste diz se um arquivo .directory está instalado (o GNOME
// procura em desktop-directories dos diretórios de dados do XDG).
func diretorioExiste(a arquivos, nome string) bool {
	for _, d := range []string{"/usr/local/share/desktop-directories", "/usr/share/desktop-directories"} {
		if existe(a, filepath.Join(d, nome)) {
			return true
		}
	}
	return false
}

// dconfPastas monta o conteúdo para "dconf load /org/gnome/desktop/app-folders/".
// Todas as pastas são definidas, mesmo as vazias: o GNOME não mostra pasta
// vazia, e ela passa a aparecer quando um app da categoria for instalado.
// Com o .directory da pasta instalado, o nome é o dele (translate=true: o
// GNOME mostra a tradução do idioma do sistema); sem ele, o nome fixo — sem
// o arquivo, o GNOME mostraria "X.directory" literalmente.
func dconfPastas(pastas []menu.Pasta, org []menu.Organizacao, existe func(string) bool) string {
	ids := make([]string, len(pastas))
	for i, p := range pastas {
		ids[i] = idPasta(p.Nome)
	}
	var b strings.Builder
	b.WriteString("[/]\nfolder-children=" + gvStrv(ids) + "\n")
	for i, p := range pastas {
		b.WriteString("\n[folders/" + ids[i] + "]\n")
		if p.Diretorio != "" && existe(p.Diretorio) {
			b.WriteString("name=" + gvariant.String(p.Diretorio) + "\ntranslate=true\n")
		} else {
			b.WriteString("name=" + gvariant.String(p.Nome) + "\ntranslate=false\n")
		}
		b.WriteString("categories=" + gvStrv(p.Categorias) + "\n")
		b.WriteString("apps=" + gvStrv(org[i].Apps) + "\n")
		b.WriteString("excluded-apps=" + gvStrv(org[i].Excluidos) + "\n")
	}
	return b.String()
}

// Menu fixa os favoritos e recria as pastas do menu de apps. desktops são os
// nomes que o desktop usa em OnlyShowIn/NotShowIn (o Ubuntu acrescenta
// "ubuntu", como em XDG_CURRENT_DESKTOP=ubuntu:GNOME).
func Menu(desktops []string) core.Module {
	return core.Module{
		ID:    "menu_apps",
		Grupo: core.GrupoDesktop,
		Title: "Favoritos e pastas do menu de apps",
		Desc:  "Fixa os apps de GNOME/favoritos.txt na barra de favoritos e recria as pastas do menu de apps por categoria (GNOME/pastas.txt), conforme os apps instalados na máquina",
		Run: func(c *core.Ctx) error {
			if _, err := c.LookPath("gnome-shell"); err != nil {
				c.Log.Warnf("GNOME Shell não instalado: pulando favoritos e pastas.")
				return nil
			}
			home, err := usuario.Home(c)
			if err != nil {
				return err
			}
			apps := menu.Instalados(c, menu.Dirs(home), desktops)
			c.Log.Infof("%d apps visíveis no menu.", len(apps))

			var script strings.Builder
			script.WriteString("set -e\n")
			script.WriteString(usuario.BackupDconf("/org/gnome/shell/"))
			script.WriteString(usuario.BackupDconf("/org/gnome/desktop/app-folders/"))

			if favs, err := menu.LerFavoritos(c, filepath.Join(c.GNOMEDir, "favoritos.txt")); errors.Is(err, os.ErrNotExist) {
				c.Log.Warnf("GNOME/favoritos.txt não encontrado: mantendo os favoritos atuais.")
			} else if err != nil {
				return err
			} else {
				escolhidos := menu.EscolherFavoritos(favs, apps)
				c.Log.Infof("Favoritos: %s", strings.Join(escolhidos, ", "))
				script.WriteString("gsettings set org.gnome.shell favorite-apps " + shQuote(gvariant.Strv(escolhidos)) + "\n")
			}

			pastas, err := menu.LerPastas(c, filepath.Join(c.GNOMEDir, "pastas.txt"))
			if errors.Is(err, os.ErrNotExist) {
				c.Log.Warnf("GNOME/pastas.txt não encontrado: mantendo as pastas atuais.")
			} else if err != nil {
				return err
			} else {
				org := menu.Organizar(pastas, apps)
				for i, p := range pastas {
					if n := len(org[i].Membros); n > 0 {
						c.Log.Infof("Pasta %s: %d apps", p.Nome, n)
					}
				}
				if soltos := menu.Soltos(org, apps); len(soltos) > 0 {
					c.Log.Infof("Fora das pastas (sem categoria conhecida): %s", strings.Join(soltos, ", "))
				}
				// Do zero: apaga as pastas atuais (inclusive as da distro, como
				// System/Utilities do Ubuntu) e zera a disposição do menu, para o
				// GNOME reordenar tudo.
				script.WriteString("dconf reset -f /org/gnome/desktop/app-folders/\n")
				script.WriteString("dconf load /org/gnome/desktop/app-folders/ <<'POST_INSTALL_PASTAS'\n")
				script.WriteString(dconfPastas(pastas, org, func(nome string) bool { return diretorioExiste(c, nome) }))
				script.WriteString("POST_INSTALL_PASTAS\n")
				script.WriteString("gsettings reset org.gnome.shell app-picker-layout\n")
			}

			if err := c.AsUser(script.String()); err != nil {
				return err
			}
			c.Log.Successf("Favoritos e pastas do menu de apps aplicados.")
			return nil
		},
	}
}
