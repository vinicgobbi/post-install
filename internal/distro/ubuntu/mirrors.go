package ubuntu

import (
	"bufio"
	"io"
	"math/rand/v2"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/vinicgobbi/post-install/internal/core"
)

// Mirrors aponta o APT para o mirror do Ubuntu mais rápido medido nesta
// rede (no Mint e no Zorin, os repositórios da base Ubuntu).
func Mirrors() core.Module {
	return core.Module{
		ID:    "mirrors",
		Grupo: core.GrupoSistema,
		Title: "Otimizar mirrors",
		Desc:  "Aponta o APT para o mirror do Ubuntu mais rápido medido nesta rede (no Mint e no Zorin, os repositórios da base Ubuntu)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Otimizando a seleção de espelhos (mirrors) do APT...")
			return otimizarMirrors(c)
		},
	}
}

func otimizarMirrors(c *core.Ctx) error {
	// Numa reexecução, os repositórios já apontam para o mirror escolhido da
	// outra vez: nada a medir nem a trocar (só o security, se for o caso).
	if !temFonteTrocavel(c) {
		c.Log.Infof("Nenhum repositório aponta para o archive.ubuntu.com (nem para um regional, como o br.archive.ubuntu.com): os mirrors atuais ficam como estão, provavelmente escolhidos numa execução anterior.")
		return gravarFontes(c, "")
	}
	// Sem nenhum mirror respondendo, os repositórios ficam como estão (antes
	// iam para o mirror://, que baixa a lista de mirrors por HTTP). Só o
	// security.ubuntu.com volta, se uma versão anterior o tiver trocado.
	mirror, ok := mirrorMaisRapido(c)
	switch {
	case !ok:
		c.Log.Warnf("Não foi possível testar a velocidade dos mirrors (sem rede?): mantendo os repositórios atuais.")
	case strings.HasPrefix(mirror, "https://"):
		c.Log.Successf("Mirror mais rápido nos testes: %s", mirror)
	default:
		c.Log.Successf("Mirror mais rápido nos testes: %s (nenhum dos testados respondeu por HTTPS; o apt confere a assinatura dos pacotes de qualquer forma)", mirror)
	}
	if err := gravarFontes(c, mirror); err != nil {
		return err
	}
	if ok {
		c.Log.Successf("APT otimizado: repositórios apontando para o mirror com melhor tempo de resposta medido agora (as atualizações de segurança seguem no security.ubuntu.com).")
	}
	return nil
}

// temFonteTrocavel diz se algum arquivo de fontes aponta para um endereço
// padrão do Ubuntu (veja reFonte).
func temFonteTrocavel(c *core.Ctx) bool {
	for _, arquivo := range arquivosFontes {
		if data, err := c.ReadFile(arquivo); err == nil && reFonte.Match(data) {
			return true
		}
	}
	return false
}

// gravarFontes aponta os arquivos de fontes para o mirror (vazio: nenhum) e
// devolve o security.ubuntu.com, gravando só os que mudam.
func gravarFontes(c *core.Ctx, mirror string) error {
	for _, arquivo := range arquivosFontes {
		info, err := c.Stat(arquivo)
		if err != nil {
			continue
		}
		data, err := c.ReadFile(arquivo)
		if err != nil {
			return err
		}
		novo := trocarMirror(string(data), mirror)
		if novo == string(data) {
			continue
		}
		if err := c.WriteFile(arquivo, novo, info.Mode().Perm()); err != nil {
			return err
		}
	}
	return nil
}

// arquivosFontes são os arquivos do APT com os repositórios do Ubuntu:
// os do próprio Ubuntu (o formato de uma linha até o 22.04 e o deb822 do
// 24.04 em diante) e o do Linux Mint, que junta os repositórios dele aos da
// base Ubuntu (o do Mint não muda): de uma linha até o Mint 22, e o
// mintsources já aceita o deb822 (.sources), que o Mint 27 pode adotar. O
// Zorin usa os do Ubuntu.
var arquivosFontes = []string{
	"/etc/apt/sources.list",
	"/etc/apt/sources.list.d/ubuntu.sources",
	"/etc/apt/sources.list.d/official-package-repositories.list",
	"/etc/apt/sources.list.d/official-package-repositories.sources",
}

// reFonte acha os endereços padrão do Ubuntu, com ou sem a barra final
// (o Mint escreve "http://archive.ubuntu.com/ubuntu noble ..."), inclusive
// os regionais que o instalador escolhe pelo país (br.archive.ubuntu.com),
// e o mirror:// que versões anteriores gravavam quando o teste falhava. O
// security.ubuntu.com fica de fora: as atualizações de segurança saem dele
// primeiro, e um mirror pode levar horas para sincronizar.
var reFonte = regexp.MustCompile(`(?:http://(?:[a-z]{2}\.)?archive\.ubuntu\.com/ubuntu/?|mirror://mirrors\.ubuntu\.com/mirrors\.txt)(?:\s|$)`)

// securityUbuntu é o endereço das atualizações de segurança do Ubuntu.
const securityUbuntu = "http://security.ubuntu.com/ubuntu/"

// trocarMirror troca os endereços padrão do Ubuntu pelo mirror (vazio
// = não troca) e devolve ao security.ubuntu.com as entradas -security que
// uma versão anterior tenha trocado (veja restaurarSecurity).
func trocarMirror(conteudo, mirror string) string {
	if mirror != "" {
		conteudo = reFonte.ReplaceAllStringFunc(conteudo, func(m string) string {
			return mirror + m[len(strings.TrimRightFunc(m, unicode.IsSpace)):]
		})
	}
	return restaurarSecurity(conteudo)
}

// restaurarSecurity devolve ao security.ubuntu.com as entradas só de
// suítes -security que apontem para um mirror do Ubuntu: até esta versão, o
// módulo trocava o security.ubuntu.com pelo mirror escolhido. Uma entrada
// deb822 que junte a -security com outras suítes fica como está.
func restaurarSecurity(conteudo string) string {
	conteudo = reLinhaSecurity.ReplaceAllStringFunc(conteudo, func(m string) string {
		p := reLinhaSecurity.FindStringSubmatch(m)
		if p[2] == securityUbuntu || !reMirrorUbuntu.MatchString(p[2]) {
			return m
		}
		return p[1] + securityUbuntu + p[3]
	})
	blocos := strings.SplitAfter(conteudo, "\n\n")
	for i, bloco := range blocos {
		blocos[i] = restaurarSecurityDeb822(bloco)
	}
	return strings.Join(blocos, "")
}

// restaurarSecurityDeb822 faz o restaurarSecurity numa entrada deb822.
func restaurarSecurityDeb822(bloco string) string {
	linhas := strings.Split(bloco, "\n")
	iURIs, soSecurity := -1, false
	for i, l := range linhas {
		campo, valor, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(campo) {
		case "URIs":
			iURIs = i
		case "Suites":
			suites := strings.Fields(valor)
			soSecurity = len(suites) > 0
			for _, s := range suites {
				soSecurity = soSecurity && strings.HasSuffix(s, "-security")
			}
		}
	}
	if iURIs < 0 || !soSecurity {
		return bloco
	}
	_, valor, _ := strings.Cut(linhas[iURIs], ":")
	uris := strings.Fields(valor)
	if len(uris) != 1 || uris[0] == securityUbuntu || !reMirrorUbuntu.MatchString(uris[0]) {
		return bloco
	}
	linhas[iURIs] = "URIs: " + securityUbuntu
	return strings.Join(linhas, "\n")
}

// candidatosMirror monta a lista de candidatos a testar:
//  1. o pick do GeoIP da Canonical (http:// simples: o https:// desse host
//     não responde). Devolve UMA linha só — serve de baseline. Um atacante na
//     rede pode trocar a resposta, mas no máximo escolhe o mirror: o apt
//     confere a assinatura do Release de qualquer mirror.
//  2. os mirrors do próprio país do IP público (país consultado por HTTPS no
//     ifconfig.co, no formato em inglês que o Launchpad usa), extraídos da página de
//     mirrors do Launchpad (organizada em seções por país). É essencial: uma
//     amostra aleatória global tem grande chance de nunca incluir o mirror
//     local de fato mais rápido.
//  3. uma amostra aleatória global do feed RSS do Launchpad, como
//     complemento caso a seção do país não exista ou venha vazia.
func candidatosMirror(c *core.Ctx) []string {
	var cands []string

	if body, err := c.Get("http://mirrors.ubuntu.com/mirrors.txt", 5*time.Second); err == nil {
		cands = append(cands, strings.Fields(string(body))...)
	}

	if body, err := c.Get("https://ifconfig.co/country", 5*time.Second); err == nil {
		if pais := strings.TrimSpace(string(body)); pais != "" {
			if page, err := c.Get("https://launchpad.net/ubuntu/+archivemirrors", 12*time.Second); err == nil {
				cands = append(cands, mirrorsDoPais(string(page), pais)...)
			}
		}
	}

	if rss, err := c.Get("https://launchpad.net/ubuntu/+archivemirrors-rss", 12*time.Second); err == nil {
		var globais []string
		for _, m := range reRSSUbuntu.FindAllStringSubmatch(string(rss), -1) {
			globais = append(globais, m[1])
		}
		slices.Sort(globais)
		globais = slices.Compact(globais)
		rand.Shuffle(len(globais), func(i, j int) { globais[i], globais[j] = globais[j], globais[i] })
		cands = append(cands, globais[:min(8, len(globais))]...)
	}

	// Cada mirror http:// também é testado por https://: muitos atendem
	// pelos dois, e o HTTPS é o preferido (veja escolherMirror).
	for _, cand := range cands {
		if resto, ok := strings.CutPrefix(cand, "http://"); ok {
			cands = append(cands, "https://"+resto)
		}
	}
	slices.Sort(cands)
	return slices.Compact(cands)
}

// mirrorsDoPais extrai os mirrors da seção de um país na página
// +archivemirrors: do cabeçalho <th colspan="2">País</th> até a próxima
// linha <tr class="head">.
func mirrorsDoPais(page, pais string) []string {
	var bloco strings.Builder
	dentro := false
	sc := bufio.NewScanner(strings.NewReader(page))
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		linha := sc.Text()
		if !dentro {
			if strings.Contains(linha, `<th colspan="2">`+pais+`</th>`) {
				dentro = true
			}
			continue
		}
		if strings.Contains(linha, `<tr class="head">`) {
			break
		}
		bloco.WriteString(linha + "\n")
	}
	var out []string
	for _, m := range reHrefUbuntu.FindAllStringSubmatch(bloco.String(), -1) {
		out = append(out, m[1])
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// mirrorMaisRapido testa o tempo de download do Release de cada
// candidato em paralelo e escolhe pelo tempo medido de verdade nesta rede
// (escolherMirror), em vez de confiar em GeoIP de terceiros.
func mirrorMaisRapido(c *core.Ctx) (string, bool) {
	const timeoutCandidato = 4 * time.Second
	var (
		mu     sync.Mutex
		tempos = map[string]time.Duration{}
		wg     sync.WaitGroup
	)
	client := c.HTTPClient(timeoutCandidato)

	for _, cand := range candidatosMirror(c) {
		wg.Add(1)
		go func(cand string) {
			defer wg.Done()
			url := strings.TrimSuffix(cand, "/") + "/dists/" + c.Sys.Codename + "/Release"
			req, err := http.NewRequestWithContext(c.Ctx, http.MethodGet, url, nil)
			if err != nil {
				return
			}
			inicio := time.Now()
			resp, err := client.Do(req)
			if err != nil {
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode >= 400 {
				return
			}
			if _, err := io.Copy(io.Discard, resp.Body); err != nil {
				return
			}
			d := time.Since(inicio)
			mu.Lock()
			tempos[cand] = d
			mu.Unlock()
		}(cand)
	}
	wg.Wait()
	melhor := escolherMirror(tempos)
	return melhor, melhor != ""
}

// escolherMirror fica com o mirror mais rápido entre os que responderam por
// HTTPS; só sem nenhum deles, com o mais rápido por HTTP. O apt confere a
// assinatura dos pacotes nos dois casos, mas o HTTPS não deixa quem está na
// rede ver ou trocar o que é baixado. No empate, o primeiro em ordem
// alfabética, para o resultado não depender da ordem do map.
func escolherMirror(tempos map[string]time.Duration) string {
	melhor := ""
	for cand, d := range tempos {
		switch {
		case melhor == "":
		case strings.HasPrefix(cand, "https://") != strings.HasPrefix(melhor, "https://"):
			if !strings.HasPrefix(cand, "https://") {
				continue
			}
		case d > tempos[melhor] || (d == tempos[melhor] && cand > melhor):
			continue
		}
		melhor = cand
	}
	return melhor
}

var (
	// reLinhaSecurity: "deb [opções] URI suíte-security ..." no formato de
	// uma linha.
	reLinhaSecurity = regexp.MustCompile(`(?m)^(\s*deb(?:-src)?\s+(?:\[[^\]]*\]\s+)?)(\S+)(\s+[a-z]+-security(?:\s|$))`)
	// reMirrorUbuntu: um endereço que uma versão anterior pode ter gravado
	// (um mirror do arquivo principal do Ubuntu ou o mirror://), e não o
	// ports.ubuntu.com (ubuntu-ports) nem um repositório de terceiros.
	reMirrorUbuntu = regexp.MustCompile(`^(?:https?://[^\s/]+(?:/[^\s]*)?/ubuntu/?|mirror://mirrors\.ubuntu\.com/mirrors\.txt)$`)
)

var (
	reHrefUbuntu = regexp.MustCompile(`href="(https?://[^"]+/ubuntu/)"`)
	reRSSUbuntu  = regexp.MustCompile(`<link>(https?://[^<]+/ubuntu/)</link>`)
)
