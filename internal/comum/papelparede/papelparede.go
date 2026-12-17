// Package papelparede lista as imagens oferecidas e copia a escolhida para a
// home do usuário; cada desktop diz como aplicá-la.
package papelparede

import (
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Aplicar copia a imagem escolhida e roda, como o usuário, os
// comandos que aplicar devolve para o caminho da cópia.
func Aplicar(c *core.Ctx, aplicar func(destino string) string) error {
	if c.Wallpaper == "" {
		c.Log.Infof("Nenhum papel de parede escolhido: mantendo o atual.")
		return nil
	}
	home, err := usuario.Home(c)
	if err != nil {
		return err
	}
	// Mesmo lugar onde o próprio GNOME guarda as imagens escolhidas em
	// Configurações → Plano de fundo.
	destino := filepath.Join(home, ".local/share/backgrounds", filepath.Base(c.Wallpaper))

	c.Log.Infof("Aplicando o papel de parede '%s'...", filepath.Base(c.Wallpaper))
	if err := c.AsUser("set -e\ninstall -D -m 0644 " + shQuote(c.Wallpaper) + " " + shQuote(destino) + "\n" + aplicar(destino)); err != nil {
		return err
	}
	c.Log.Successf("Papel de parede aplicado: %s", destino)
	return nil
}

// URI é a URI file:// de um caminho, como o gsettings espera.
func URI(caminho string) string {
	return (&url.URL{Scheme: "file", Path: caminho}).String()
}

// Listar devolve as imagens da pasta de papéis de parede, em ordem
// alfabética.
func Listar(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if !e.IsDir() && slices.Contains([]string{".jpg", ".jpeg", ".png", ".webp"}, ext) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
