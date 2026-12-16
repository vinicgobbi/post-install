package fedora

import "github.com/vinicgobbi/post-install/internal/core"

// Mirrors faz o dnf escolher o mirror de menor latência e baixar 10 pacotes
// em paralelo.
func Mirrors() core.Module {
	return core.Module{
		ID:    "mirrors",
		Grupo: core.GrupoSistema,
		Title: "Otimizar mirrors",
		Desc:  "Faz o dnf escolher o mirror de menor latência (fastestmirror) e baixar 10 pacotes em paralelo",
		Run:   otimizarMirrors,
	}
}

// confDnf é um arquivo de configuração extra do dnf5: o diretório é lido
// antes do /etc/dnf/dnf.conf, então o que estiver configurado lá à mão
// continua valendo. Apagar o arquivo volta ao padrão.
const confDnf = "/etc/dnf/libdnf5.conf.d/50-post-install.conf"

const confDnfConteudo = `# Mirror de menor latência e downloads em paralelo — post-install
[main]
fastestmirror=True
max_parallel_downloads=10
`

// otimizarMirrors: o Fedora já escolhe os mirrors pelo metalink; o
// fastestmirror passa a preferir, entre eles, o de menor latência medida,
// e o padrão de 3 downloads simultâneos sobe para 10.
func otimizarMirrors(c *core.Ctx) error {
	c.Log.Infof("Otimizando a seleção de espelhos (mirrors) do dnf...")
	if err := c.MkdirAll("/etc/dnf/libdnf5.conf.d", 0o755); err != nil {
		return err
	}
	if err := c.WriteFile(confDnf, confDnfConteudo, 0o644); err != nil {
		return err
	}
	c.Log.Successf("dnf configurado (%s): mirror de menor latência e 10 downloads em paralelo.", confDnf)
	return nil
}
