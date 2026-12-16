package rede

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

// ImportarOVPN importa cada .ovpn no NetworkManager, substituindo a VPN de
// mesmo nome de uma execução anterior.
func ImportarOVPN(c *core.Ctx, arquivos []string) error {
	for _, arquivo := range arquivos {
		nome := strings.TrimSuffix(filepath.Base(arquivo), ".ovpn")
		avisarPermissaoOVPN(c, arquivo)

		// Reimporta para continuar idempotente em reexecuções, mas só
		// substitui uma conexão com esse nome que seja mesmo uma VPN,
		// para não levar junto uma conexão cabeada/Wi-Fi homônima.
		antes := conexoesNM(c)
		antigas, outroTipo := vpnsComNome(antes, nome)
		if outroTipo != "" {
			c.Log.Warnf("Já existe uma conexão '%s' do tipo %s (não VPN): pulando %s para não sobrescrevê-la.", nome, outroTipo, filepath.Base(arquivo))
			continue
		}
		// A antiga só sai depois de a nova estar importada: se a
		// importação falhar, o usuário não fica sem a VPN.
		if !c.Try("nmcli", "connection", "import", "type", "openvpn", "file", arquivo) {
			c.Log.Warnf("Falha ao importar %s, pulando (a conexão atual, se houver, foi mantida).", arquivo)
			continue
		}
		uuid := conexaoNova(antes, conexoesNM(c), nome)
		switch {
		case uuid == "" && c.DryRun:
			uuid = "<uuid da importada>"
		case uuid == "":
			c.Log.Warnf("Não encontrei a conexão '%s' importada; as anteriores com esse nome foram mantidas.", nome)
			continue
		}

		// DNS e domínio de busca nem sempre são preenchidos pela importação
		// automática do plugin; quando o .ovpn declara essas diretivas,
		// aplica manualmente.
		conteudo, err := c.ReadFile(arquivo)
		if err != nil {
			return err
		}
		dns, dominios := opcoesDNS(string(conteudo))
		if len(dns) > 0 {
			c.Try("nmcli", "connection", "modify", "uuid", uuid, "ipv4.dns", strings.Join(dns, " "))
		}
		if len(dominios) > 0 {
			c.Try("nmcli", "connection", "modify", "uuid", uuid, "ipv4.dns-search", strings.Join(dominios, " "))
		}
		for _, antiga := range antigas {
			if !c.Try("nmcli", "connection", "delete", "uuid", antiga) {
				c.Log.Warnf("Não foi possível remover a conexão '%s' anterior (%s): ficaram duas com esse nome.", nome, antiga)
			}
		}
		c.Log.Successf("Perfil '%s' importado.", nome)
	}
	return nil
}

// conexaoNM é uma conexão do NetworkManager.
type conexaoNM struct{ nome, uuid, tipo string }

// conexoesNM lista as conexões do NetworkManager.
func conexoesNM(c *core.Ctx) []conexaoNM {
	saida, _ := c.Output("nmcli", "-g", "NAME,UUID,TYPE", "connection", "show")
	return lerConexoesNM(saida)
}

// lerConexoesNM interpreta a saída de "nmcli -g NAME,UUID,TYPE connection
// show". No modo -g, ":" e "\" dentro dos valores vêm escapados com "\".
func lerConexoesNM(saida string) []conexaoNM {
	var out []conexaoNM
	for _, linha := range strings.Split(saida, "\n") {
		if linha == "" {
			continue
		}
		var campos []string
		var atual strings.Builder
		for i := 0; i < len(linha); i++ {
			switch {
			case linha[i] == '\\' && i+1 < len(linha):
				i++
				atual.WriteByte(linha[i])
			case linha[i] == ':':
				campos = append(campos, atual.String())
				atual.Reset()
			default:
				atual.WriteByte(linha[i])
			}
		}
		campos = append(campos, atual.String())
		if len(campos) == 3 {
			out = append(out, conexaoNM{campos[0], campos[1], campos[2]})
		}
	}
	return out
}

// vpnsComNome devolve os UUIDs das VPNs com esse nome e, se houver uma
// conexão de outro tipo com o mesmo nome, o tipo dela.
func vpnsComNome(conexoes []conexaoNM, nome string) (uuids []string, outroTipo string) {
	for _, cx := range conexoes {
		switch {
		case cx.nome != nome:
		case cx.tipo == "vpn":
			uuids = append(uuids, cx.uuid)
		default:
			outroTipo = cx.tipo
		}
	}
	return uuids, outroTipo
}

// conexaoNova devolve o UUID da VPN com esse nome que aparece em depois e
// não em antes (vazio se não houver exatamente uma).
func conexaoNova(antes, depois []conexaoNM, nome string) string {
	velhas := map[string]bool{}
	for _, cx := range antes {
		velhas[cx.uuid] = true
	}
	var novas []string
	for _, cx := range depois {
		if cx.nome == nome && cx.tipo == "vpn" && !velhas[cx.uuid] {
			novas = append(novas, cx.uuid)
		}
	}
	if len(novas) != 1 {
		return ""
	}
	return novas[0]
}

// avisarPermissaoOVPN avisa quando um .ovpn (que costuma trazer chave privada
// e certificados embutidos) pode ser lido por qualquer usuário da máquina.
func avisarPermissaoOVPN(c *core.Ctx, arquivo string) {
	if info, err := c.Stat(arquivo); err == nil && info.Mode().Perm()&0o004 != 0 {
		c.Log.Warnf("%s pode ser lido por qualquer usuário (permissão %o) e costuma conter chaves privadas: considere 'chmod 600'.", filepath.Base(arquivo), info.Mode().Perm())
	}
}

var (
	reDNS    = regexp.MustCompile(`(?m)^\s*dhcp-option\s+DNS\s+(\S+)`)
	reDomain = regexp.MustCompile(`(?m)^\s*dhcp-option\s+DOMAIN(?:-SEARCH)?\s+(\S+)`)
)

// opcoesDNS extrai as diretivas "dhcp-option DNS" e "dhcp-option DOMAIN" /
// "DOMAIN-SEARCH" de um arquivo .ovpn.
func opcoesDNS(conteudo string) (dns, dominios []string) {
	for _, m := range reDNS.FindAllStringSubmatch(conteudo, -1) {
		dns = append(dns, m[1])
	}
	for _, m := range reDomain.FindAllStringSubmatch(conteudo, -1) {
		dominios = append(dominios, m[1])
	}
	return dns, dominios
}

// OVPN é o módulo que importa os .ovpn de c.OVPNDir no NetworkManager;
// plugin instala o plugin OpenVPN do NetworkManager da distribuição.
func OVPN(plugin func(*core.Ctx) error) core.Module {
	return core.Module{
		ID:    "ovpn",
		Grupo: core.GrupoRede,
		Title: "Importar perfis OpenVPN",
		Desc:  "Instala o plugin OpenVPN do NetworkManager e importa os .ovpn de ./OVPN (aplicando DNS/domínio quando presentes no arquivo)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Importando perfis OpenVPN para o NetworkManager...")
			if err := plugin(c); err != nil {
				return err
			}

			arquivos, _ := c.Glob(filepath.Join(c.OVPNDir, "*.ovpn"))
			if len(arquivos) == 0 {
				c.Log.Warnf("Nenhum arquivo .ovpn encontrado em %s — pulando importação.", c.OVPNDir)
				return nil
			}

			return ImportarOVPN(c, arquivos)
		},
	}
}
