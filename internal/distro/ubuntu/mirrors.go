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

// toleranciaAtraso é há quanto tempo, no máximo, pode ter saído a
// publicação mais antiga que falta num mirror (veja filtrarAtualizados). Os
// mirrors sincronizam a cada poucas horas: um dia sem a atualização já é um
// mirror parado.
const toleranciaAtraso = 24 * time.Hour

// limiteAbandono descarta, qualquer que seja o atraso estimado, o mirror que
// está mais que isso atrás do mais atualizado: com poucos mirrors medidos, a
// estimativa erra para menos (veja filtrarAtualizados).
const limiteAbandono = 7 * 24 * time.Hour

// agora é o relógio do filtro de mirrors (trocado nos testes).
var agora = time.Now

// archiveUbuntu é o arquivo oficial do Ubuntu. Ele é sempre medido: além de
// candidato, serve de referência para a data dos outros.
const archiveUbuntu = "http://archive.ubuntu.com/ubuntu/"

func otimizarMirrors(c *core.Ctx) error {
	cod := c.Sys.Codename
	atuais := mirrorsAtuais(c, cod)
	if len(atuais) == 0 {
		c.Log.Infof("Nenhum repositório do Ubuntu (%[1]s, %[1]s-updates...) nos arquivos de fontes do APT: nada a trocar.", cod)
		_, err := gravarFontes(c, "", cod)
		return err
	}
	c.Log.Infof("Mirror atual: %s", strings.Join(atuais, ", "))

	// O mirror atual entra na disputa: se ele for o melhor, nada muda.
	cands, statusLP := candidatosMirror(c)
	medidas := medirMirrors(c, append(cands, append(atuais, archiveUbuntu)...))
	for _, atual := range atuais {
		if _, ok := medidas[atual]; !ok && strings.HasPrefix(atual, "http") {
			c.Log.Warnf("O mirror atual %s não respondeu ao teste (ou não tem o Release da %s-updates).", atual, cod)
		}
	}
	aceitos, descartados := filtrarAtualizados(medidas, toleranciaAtraso, agora())
	if len(descartados) > 0 {
		c.Log.Infof("Descartados por estarem há mais de %d horas sem as últimas atualizações do Ubuntu: %s", int(toleranciaAtraso.Hours()), strings.Join(descartados, ", "))
	}
	// O prober do Launchpad é uma segunda opinião: ele não vê tudo (marca
	// como em dia mirrors parados há meses), mas o que ele diz atrasado sai.
	var foraLP []string
	for cand := range aceitos {
		if st := statusLP[cand]; atrasadoNoLaunchpad(st) {
			foraLP = append(foraLP, cand+" ("+st+")")
			delete(aceitos, cand)
		}
	}
	if len(foraLP) > 0 {
		slices.Sort(foraLP)
		c.Log.Infof("Descartados por estarem atrasados segundo o Launchpad: %s", strings.Join(foraLP, ", "))
	}

	// Sem nenhum mirror respondendo, os repositórios ficam como estão. Só o
	// security.ubuntu.com volta, se uma versão anterior o tiver trocado.
	mirror := escolherMirror(aceitos)
	switch {
	case mirror == "" && len(medidas) > 0:
		c.Log.Warnf("Nenhum dos mirrors que responderam está em dia: mantendo os repositórios atuais.")
		_, err := gravarFontes(c, "", cod)
		return err
	case mirror == "":
		c.Log.Warnf("Não foi possível testar a velocidade dos mirrors (sem rede?): mantendo os repositórios atuais.")
		_, err := gravarFontes(c, "", cod)
		return err
	case len(atuais) == 1 && atuais[0] == mirror:
		c.Log.Successf("O mirror atual (%s) já é o mais rápido entre os atualizados: nada a trocar.", mirror)
		_, err := gravarFontes(c, "", cod)
		return err
	case strings.HasPrefix(mirror, "https://"):
		c.Log.Successf("Mirror mais rápido nos testes: %s", mirror)
	default:
		c.Log.Successf("Mirror mais rápido nos testes: %s (nenhum dos testados respondeu por HTTPS; o apt confere a assinatura dos pacotes de qualquer forma)", mirror)
	}
	mudou, err := gravarFontes(c, mirror, cod)
	if err != nil {
		return err
	}
	if mudou && !c.DryRun {
		c.Log.Infof("Os arquivos de fontes anteriores ficaram em %s: para voltar ao mirror antigo, copie-os de volta e rode \"sudo apt update\".", c.DirBackup())
	}
	c.Log.Successf("APT otimizado: repositórios apontando para o mirror com melhor tempo de resposta medido agora (as atualizações de segurança seguem no security.ubuntu.com).")
	return nil
}

// mirrorsAtuais devolve os mirrors para os quais os repositórios do Ubuntu
// apontam hoje (veja trocarFontes), normalizados.
func mirrorsAtuais(c *core.Ctx, cod string) []string {
	var atuais []string
	for _, arquivo := range arquivosFontes {
		if data, err := c.ReadFile(arquivo); err == nil {
			trocarFontes(string(data), cod, func(uri string) string {
				atuais = append(atuais, normalizarMirror(uri))
				return uri
			})
		}
	}
	slices.Sort(atuais)
	return slices.Compact(atuais)
}

// gravarFontes aponta os arquivos de fontes para o mirror (vazio: nenhum) e
// devolve o security.ubuntu.com, gravando só os que mudam. O WriteFile
// guarda o conteúdo anterior em DirBackup. Diz se algum arquivo mudou.
func gravarFontes(c *core.Ctx, mirror, cod string) (bool, error) {
	mudou := false
	for _, arquivo := range arquivosFontes {
		info, err := c.Stat(arquivo)
		if err != nil {
			continue
		}
		data, err := c.ReadFile(arquivo)
		if err != nil {
			return mudou, err
		}
		novo := trocarMirror(string(data), mirror, cod)
		if novo == string(data) {
			continue
		}
		if err := c.WriteFile(arquivo, novo, info.Mode().Perm()); err != nil {
			return mudou, err
		}
		mudou = true
	}
	return mudou, nil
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

// securityUbuntu é o endereço das atualizações de segurança do Ubuntu.
const securityUbuntu = "http://security.ubuntu.com/ubuntu/"

// trocarMirror aponta os repositórios do Ubuntu para o mirror (vazio = não
// troca), qualquer que seja o endereço de hoje, e devolve ao
// security.ubuntu.com as entradas -security que uma versão anterior tenha
// trocado (veja restaurarSecurity).
func trocarMirror(conteudo, mirror, cod string) string {
	if mirror != "" {
		conteudo = trocarFontes(conteudo, cod, func(uri string) string {
			if normalizarMirror(uri) == mirror {
				return uri
			}
			return mirror
		})
	}
	return restaurarSecurity(conteudo)
}

// trocarFontes passa por troca o endereço de cada repositório do Ubuntu e
// devolve o conteúdo com o que ela devolver. Um repositório é do Ubuntu
// pela suíte (cod, cod-updates, cod-backports ou cod-proposed), e não pelo
// endereço: assim um mirror qualquer, escolhido à mão ou numa execução
// anterior, também entra. Ficam de fora o security.ubuntu.com (as
// atualizações de segurança saem dele primeiro, e um mirror pode levar
// horas para sincronizar), o ubuntu-ports, o parceiro da Canonical e os
// repositórios do Mint, que têm outra suíte.
func trocarFontes(conteudo, cod string, troca func(uri string) string) string {
	if cod == "" {
		return conteudo
	}
	conteudo = reLinhaFonte.ReplaceAllStringFunc(conteudo, func(m string) string {
		p := reLinhaFonte.FindStringSubmatch(m)
		if !pocketArquivo(p[4], cod) || !uriTrocavel(p[2]) {
			return m
		}
		return p[1] + troca(p[2]) + p[3] + p[4]
	})
	blocos := strings.SplitAfter(conteudo, "\n\n")
	for i, bloco := range blocos {
		blocos[i] = trocarFontesDeb822(bloco, cod, troca)
	}
	return strings.Join(blocos, "")
}

// trocarFontesDeb822 faz o trocarFontes numa entrada deb822: ela é do
// Ubuntu se todas as suítes forem dele (a -security junto, como no 22.04
// convertido, vai com as outras) e ao menos uma não for a -security.
func trocarFontesDeb822(bloco, cod string, troca func(uri string) string) string {
	linhas := strings.Split(bloco, "\n")
	iURIs, arquivo, todas := -1, false, false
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
			todas = len(suites) > 0
			for _, s := range suites {
				arquivo = arquivo || pocketArquivo(s, cod)
				todas = todas && (pocketArquivo(s, cod) || s == cod+"-security")
			}
		}
	}
	if iURIs < 0 || !arquivo || !todas {
		return bloco
	}
	_, valor, _ := strings.Cut(linhas[iURIs], ":")
	uris := strings.Fields(valor)
	if len(uris) == 0 {
		return bloco
	}
	var novos []string
	for _, u := range uris {
		if !uriTrocavel(u) {
			return bloco
		}
		if n := troca(u); !slices.Contains(novos, n) {
			novos = append(novos, n)
		}
	}
	if slices.Equal(novos, uris) {
		return bloco
	}
	linhas[iURIs] = "URIs: " + strings.Join(novos, " ")
	return strings.Join(linhas, "\n")
}

// pocketArquivo diz se a suíte é do arquivo principal do Ubuntu (e não a
// -security).
func pocketArquivo(suite, cod string) bool {
	switch suite {
	case cod, cod + "-updates", cod + "-backports", cod + "-proposed":
		return true
	}
	return false
}

// uriTrocavel diz se o endereço pode ir para o mirror escolhido: http(s) ou
// o mirror:// que versões anteriores gravavam, e não o security.ubuntu.com,
// o ubuntu-ports (outras arquiteturas) nem o parceiro da Canonical.
func uriTrocavel(uri string) bool {
	switch {
	case !strings.HasPrefix(uri, "http://") && !strings.HasPrefix(uri, "https://") && !strings.HasPrefix(uri, "mirror://"):
		return false
	case strings.Contains(uri, "security.ubuntu.com"), strings.Contains(uri, "ubuntu-ports"), strings.Contains(uri, "archive.canonical.com"):
		return false
	}
	return true
}

// normalizarMirror põe a barra final num endereço http(s), para comparar o
// mirror atual com os candidatos (o Mint escreve sem ela).
func normalizarMirror(uri string) string {
	if strings.HasPrefix(uri, "http://") || strings.HasPrefix(uri, "https://") {
		return strings.TrimSuffix(uri, "/") + "/"
	}
	return uri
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
//
// Devolve também o status de cada mirror na mesma página do Launchpad
// (veja statusLaunchpad).
func candidatosMirror(c *core.Ctx) ([]string, map[string]string) {
	var cands []string
	var status map[string]string

	if body, err := c.Get("http://mirrors.ubuntu.com/mirrors.txt", 5*time.Second); err == nil {
		cands = append(cands, strings.Fields(string(body))...)
	}

	if page, err := c.Get("https://launchpad.net/ubuntu/+archivemirrors", 12*time.Second); err == nil {
		status = statusLaunchpad(string(page))
		if body, err := c.Get("https://ifconfig.co/country", 5*time.Second); err == nil {
			if pais := strings.TrimSpace(string(body)); pais != "" {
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
	for i, cand := range cands {
		cands[i] = normalizarMirror(cand)
	}
	slices.Sort(cands)
	return slices.Compact(cands), status
}

// statusLaunchpad lê, da página +archivemirrors, o status que o prober do
// Launchpad dá a cada mirror ("Up to date", "One day behind"...), por
// endereço http(s) normalizado. Cada mirror é uma linha <tr> da tabela, com
// os endereços e o <span class="distromirrorstatus...">.
func statusLaunchpad(page string) map[string]string {
	status := map[string]string{}
	for _, linha := range strings.Split(page, "<tr")[1:] {
		st := reStatusLaunchpad.FindStringSubmatch(linha)
		if st == nil {
			continue
		}
		for _, h := range reHrefMirror.FindAllStringSubmatch(linha, -1) {
			status[normalizarMirror(h[1])] = strings.TrimSpace(st[1])
		}
	}
	return status
}

// atrasadoNoLaunchpad diz se o status do Launchpad é de um dia ou mais de
// atraso ("One day behind", "Two days behind", "One week behind"...). Sem
// status ou com "Last update unknown", fica só a medição.
func atrasadoNoLaunchpad(status string) bool {
	s := strings.ToLower(status)
	return strings.Contains(s, "behind") && (strings.Contains(s, "day") || strings.Contains(s, "week") || strings.Contains(s, "month"))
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

// medida é o resultado do teste de um mirror: quanto tempo o Release da
// -updates levou para baixar e a data dele (Date:).
type medida struct {
	tempo time.Duration
	data  time.Time
}

// medirMirrors baixa em paralelo o Release da suíte -updates de cada
// candidato e mede o tempo nesta rede, em vez de confiar em GeoIP de
// terceiros. A -updates muda a cada publicação do Ubuntu, e a data dela diz
// se o mirror está em dia (veja filtrarAtualizados); o Release da suíte base
// é de quando a versão saiu e não muda mais.
func medirMirrors(c *core.Ctx, cands []string) map[string]medida {
	const timeoutCandidato = 4 * time.Second
	var (
		mu      sync.Mutex
		medidas = map[string]medida{}
		wg      sync.WaitGroup
	)
	client := c.HTTPClient(timeoutCandidato)

	slices.Sort(cands)
	for _, cand := range slices.Compact(cands) {
		if !strings.HasPrefix(cand, "http://") && !strings.HasPrefix(cand, "https://") {
			continue
		}
		wg.Add(1)
		go func(cand string) {
			defer wg.Done()
			url := cand + "dists/" + c.Sys.Codename + "-updates/Release"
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
			corpo, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			if err != nil {
				return
			}
			d := time.Since(inicio)
			data, ok := dataRelease(corpo)
			if !ok {
				return
			}
			mu.Lock()
			medidas[cand] = medida{tempo: d, data: data}
			mu.Unlock()
		}(cand)
	}
	wg.Wait()
	return medidas
}

// dataRelease lê o campo Date: do cabeçalho de um arquivo Release.
func dataRelease(corpo []byte) (time.Time, bool) {
	sc := bufio.NewScanner(strings.NewReader(string(corpo)))
	for sc.Scan() {
		valor, ok := strings.CutPrefix(sc.Text(), "Date:")
		if !ok {
			continue
		}
		t, err := time.Parse(time.RFC1123, strings.TrimSpace(valor))
		return t, err == nil
	}
	return time.Time{}, false
}

// filtrarAtualizados fica com os mirrors em dia e devolve os outros, em
// ordem, como descartados. O Ubuntu publica a -updates em intervalos
// irregulares (no fim de semana, às vezes um dia inteiro entre duas), então
// a diferença de data para o mais atualizado não é o atraso: um mirror que
// só não tem a publicação de uma hora atrás estaria "um dia atrás". O
// atraso é há quanto tempo saiu a publicação mais antiga que falta no
// mirror, e ela é estimada pela data mais antiga, entre os medidos, que seja
// mais nova que a dele. A estimativa erra para menos quando há poucos
// medidos; por isso quem está mais de limiteAbandono atrás do mais
// atualizado sai de qualquer forma.
func filtrarAtualizados(medidas map[string]medida, tol time.Duration, agora time.Time) (map[string]time.Duration, []string) {
	var ref time.Time
	for _, m := range medidas {
		if m.data.After(ref) {
			ref = m.data
		}
	}
	aceitos := map[string]time.Duration{}
	var descartados []string
	for cand, m := range medidas {
		prox := ref
		for _, outro := range medidas {
			if outro.data.After(m.data) && outro.data.Before(prox) {
				prox = outro.data
			}
		}
		if m.data.Before(ref) && (agora.Sub(prox) > tol || ref.Sub(m.data) > limiteAbandono) {
			descartados = append(descartados, cand)
			continue
		}
		aceitos[cand] = m.tempo
	}
	slices.Sort(descartados)
	return aceitos, descartados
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
	// reLinhaFonte: "deb [opções] URI suíte ..." no formato de uma linha.
	reLinhaFonte = regexp.MustCompile(`(?m)^(\s*deb(?:-src)?\s+(?:\[[^\]]*\]\s+)?)(\S+)(\s+)(\S+)`)
	// reLinhaSecurity: "deb [opções] URI suíte-security ..." no formato de
	// uma linha.
	reLinhaSecurity = regexp.MustCompile(`(?m)^(\s*deb(?:-src)?\s+(?:\[[^\]]*\]\s+)?)(\S+)(\s+[a-z]+-security(?:\s|$))`)
	// reMirrorUbuntu: um endereço que uma versão anterior pode ter gravado
	// (um mirror do arquivo principal do Ubuntu ou o mirror://), e não o
	// ports.ubuntu.com (ubuntu-ports) nem um repositório de terceiros.
	reMirrorUbuntu = regexp.MustCompile(`^(?:https?://[^\s/]+(?:/[^\s]*)?/ubuntu/?|mirror://mirrors\.ubuntu\.com/mirrors\.txt)$`)
)

var (
	reStatusLaunchpad = regexp.MustCompile(`<span class="distromirrorstatus[A-Z]*">([^<]+)</span>`)
	reHrefMirror      = regexp.MustCompile(`href="(https?://[^"]+)"`)
	reHrefUbuntu      = regexp.MustCompile(`href="(https?://[^"]+/ubuntu/)"`)
	reRSSUbuntu       = regexp.MustCompile(`<link>(https?://[^<]+/ubuntu/)</link>`)
)
