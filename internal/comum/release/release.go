// Package release baixa arquivos das releases do GitHub, conferindo o
// SHA-256 publicado.
package release

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// ConferirSHA256 compara o arquivo com o .sha256 publicado na release
// (formato do sha256sum: "<hash>  <nome>").
func ConferirSHA256(c *core.Ctx, sumURL, arquivo string) error {
	body, err := c.Get(sumURL, 30*time.Second)
	if err != nil {
		return err
	}
	campos := strings.Fields(string(body))
	if len(campos) == 0 {
		return fmt.Errorf("arquivo de SHA-256 vazio: %s", sumURL)
	}
	return runner.VerifySHA256(arquivo, campos[0])
}

// Asset é um arquivo de uma release do GitHub. SHA256 vem do campo
// "digest" que o GitHub calcula no upload (vazio em releases antigas).
type Asset struct {
	Name   string
	URL    string
	SHA256 string
}

// UltimoAsset devolve o primeiro asset da última release de um
// repositório do GitHub que satisfaça match.
func UltimoAsset(c *core.Ctx, repo string, match func(name string) bool) (Asset, error) {
	body, err := c.Get("https://api.github.com/repos/"+repo+"/releases/latest", 30*time.Second)
	if err != nil {
		return Asset{}, err
	}
	var rel struct {
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return Asset{}, err
	}
	for _, a := range rel.Assets {
		if match(a.Name) {
			sha, _ := strings.CutPrefix(a.Digest, "sha256:")
			return Asset{Name: a.Name, URL: a.URL, SHA256: sha}, nil
		}
	}
	return Asset{}, fmt.Errorf("nenhum asset compatível na última release de %s", repo)
}

// Baixar baixa um asset de release conferindo o SHA-256 publicado
// pelo GitHub, quando houver.
func Baixar(c *core.Ctx, a Asset, dest string) error {
	if a.SHA256 == "" {
		c.Log.Warnf("%s não tem SHA-256 publicado na release: baixando sem conferência de integridade.", a.Name)
		return c.Download(a.URL, dest)
	}
	return c.DownloadVerified(a.URL, dest, a.SHA256)
}
