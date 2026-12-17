package terminal

import (
	"encoding/json"
	"fmt"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/vinicgobbi/post-install/internal/core"
)

// InstalarFerramentas tenta tudo numa chamada só; se falhar (algum pacote
// ausente na versão), instala um por um e só avisa dos que faltarem, sem
// derrubar o módulo.
//
// pacotes é chamada depois da mensagem: no Ubuntu, ela consulta o apt-cache.
func InstalarFerramentas(c *core.Ctx, nomes string, pacotes func(*core.Ctx) []string) {
	c.Log.Infof("Instalando ferramentas de terminal (%s)...", nomes)
	pkgs := pacotes(c)
	if c.Pacotes.Instalar(c, nil, pkgs...) == nil {
		return
	}
	for _, p := range pkgs {
		if err := c.Pacotes.Instalar(c, nil, p); err != nil {
			c.Log.Warnf("Não foi possível instalar %s: %v", p, err)
		}
	}
}

// TeaAntigo é onde as versões anteriores instalavam o tea, o Gitea CLI
// antigo: ele foi arquivado e substituído pelo gt.
const TeaAntigo = "/usr/local/bin/tea"

// reTagGitea é o formato das tags do gitea/cli (ex.: v0.12.0).
var reTagGitea = regexp.MustCompile(`^v?[0-9]+(\.[0-9]+){1,3}$`)

// instalarGiteaCLI instala o Gitea CLI (gt) pelo binário da última release
// em gitea.com, conferindo o SHA-256 publicado: o Ubuntu e o Fedora não têm
// pacote dele. O tea instalado por versões anteriores é removido.
func instalarGiteaCLI(c *core.Ctx) error {
	body, err := c.Get("https://gitea.com/api/v1/repos/gitea/cli/releases/latest", 30*time.Second)
	if err != nil {
		return err
	}
	var rel struct {
		Tag string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return err
	}
	// A tag entra na URL e no nome do arquivo.
	if !reTagGitea.MatchString(rel.Tag) {
		return fmt.Errorf("tag inesperada na última release do gitea/cli: %q", rel.Tag)
	}
	// Só o .xz tem .sha256 publicado (o binário solto não).
	nome := "gitea-cli-" + strings.TrimPrefix(rel.Tag, "v") + "-linux-" + runtime.GOARCH + ".xz"
	base := "https://gitea.com/gitea/cli/releases/download/" + rel.Tag + "/"
	sum, err := c.Get(base+nome+".sha256", 30*time.Second)
	if err != nil {
		return err
	}
	campos := strings.Fields(string(sum))
	if len(campos) == 0 {
		return fmt.Errorf("arquivo de SHA-256 vazio: %s", base+nome+".sha256")
	}
	xz := c.Temp(nome)
	return step(
		func() error { return c.DownloadVerified(base+nome, xz, campos[0]) },
		// Descompacta no host: dentro da box, o WorkDir é só leitura.
		func() error { return c.NoHost().Run("xz", "-df", xz) },
		func() error {
			return c.Run("install", "-m", "0755", strings.TrimSuffix(xz, ".xz"), "/usr/local/bin/gt")
		},
		func() error { return removerTeaAntigo(c) },
	)
}

// removerTeaAntigo apaga o tea que as versões anteriores instalavam. A
// configuração dele (~/.config/tea) fica: o gt não a lê, mas ela guarda os
// logins.
func removerTeaAntigo(c *core.Ctx) error {
	// test -e passa pela box no Silverblue, onde o tea foi instalado.
	if !c.Probe("test", "-e", TeaAntigo) {
		return nil
	}
	c.Log.Infof("Removendo o tea, arquivado e substituído pelo gt...")
	return c.RemoveAll(TeaAntigo)
}

// InstalarGiteaCLIOuAvisar: sem o gt, o resto das ferramentas continua
// valendo.
func InstalarGiteaCLIOuAvisar(c *core.Ctx) {
	c.Log.Infof("Instalando o Gitea CLI (gt)...")
	if err := instalarGiteaCLI(c); err != nil {
		c.Log.Warnf("Não foi possível instalar o gt: %v", err)
		return
	}
	AvisarLoginGiteaCLI(c)
}

// AvisarLoginGiteaCLI: o gt não lê a configuração do tea, então os logins
// precisam ser refeitos.
func AvisarLoginGiteaCLI(c *core.Ctx) {
	c.Log.Infof("Gitea CLI (gt) instalado; ele não lê os logins do tea: entre de novo com \"gt auth login\".")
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
