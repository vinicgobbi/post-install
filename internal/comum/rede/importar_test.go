package rede

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// nmcliFalso é um nmcli de mentira que guarda as conexões em $NMCLI_ESTADO
// (uma por linha, "nome:uuid:tipo") e anota cada chamada em $NMCLI_LOG. A
// importação de um arquivo com "ruim" no nome falha.
const nmcliFalso = `#!/bin/bash
echo "$*" >> "$NMCLI_LOG"
case "$*" in
"-g NAME,UUID,TYPE connection show") cat "$NMCLI_ESTADO" ;;
"connection import type openvpn file "*)
	f=${@: -1}
	case "$f" in *ruim*) exit 1 ;; esac
	n=$(basename "$f" .ovpn)
	i=$(( $(cat "$NMCLI_ESTADO.n" 2>/dev/null || echo 1) + 1 )); echo "$i" > "$NMCLI_ESTADO.n"
	echo "$n:nova-$i:vpn" >> "$NMCLI_ESTADO" ;;
"connection delete uuid "*)
	grep -v ":${@: -1}:" "$NMCLI_ESTADO" > "$NMCLI_ESTADO.tmp"; mv "$NMCLI_ESTADO.tmp" "$NMCLI_ESTADO" ;;
"connection modify uuid "*) ;;
*) exit 2 ;;
esac
`

func ctxNmcli(t *testing.T, estado string) (*core.Ctx, string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nmcli"), []byte(nmcliFalso), 0o755); err != nil {
		t.Fatal(err)
	}
	arqEstado, arqLog := filepath.Join(dir, "estado"), filepath.Join(dir, "log")
	if err := os.WriteFile(arqEstado, []byte(estado), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("NMCLI_ESTADO", arqEstado)
	t.Setenv("NMCLI_LOG", arqLog)
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	return &core.Ctx{Runner: &runner.Runner{Ctx: context.Background(), Log: log}}, arqEstado, arqLog
}

func lerTexto(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Se a importação falha, a VPN de antes continua lá.
func TestImportarOVPNFalhaMantemAntiga(t *testing.T) {
	c, estado, log := ctxNmcli(t, "empresa:velha-1:vpn\n")
	arq := filepath.Join(t.TempDir(), "ruim", "empresa.ovpn")
	if err := os.MkdirAll(filepath.Dir(arq), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arq, []byte("remote vpn.exemplo.test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ImportarOVPN(c, []string{arq}); err != nil {
		t.Fatal(err)
	}
	if got := lerTexto(t, estado); got != "empresa:velha-1:vpn\n" {
		t.Errorf("conexões depois da falha = %q, esperado a antiga intacta", got)
	}
	if strings.Contains(lerTexto(t, log), "delete") {
		t.Errorf("apagou uma conexão mesmo com a importação falhando:\n%s", lerTexto(t, log))
	}
}

// Reimportar troca a antiga pela nova (pelo UUID), aplica o DNS na nova e
// não mexe na cabeada.
func TestImportarOVPNSubstitui(t *testing.T) {
	c, estado, log := ctxNmcli(t, "Wired connection 1:cabo-1:802-3-ethernet\nempresa:velha-1:vpn\n")
	arq := filepath.Join(t.TempDir(), "empresa.ovpn")
	if err := os.WriteFile(arq, []byte("remote vpn.exemplo.test\ndhcp-option DNS 10.0.0.1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := ImportarOVPN(c, []string{arq}); err != nil {
			t.Fatal(err)
		}
	}
	got := lerTexto(t, estado)
	if strings.Count(got, "empresa:") != 1 || strings.Contains(got, "velha-1") || !strings.Contains(got, "cabo-1") {
		t.Errorf("conexões depois de importar duas vezes:\n%s", got)
	}
	chamadas := lerTexto(t, log)
	if !strings.Contains(chamadas, "connection modify uuid nova-2 ipv4.dns 10.0.0.1") {
		t.Errorf("o DNS não foi aplicado na conexão nova pelo UUID:\n%s", chamadas)
	}
	if strings.Index(chamadas, "delete uuid velha-1") < strings.Index(chamadas, "import") {
		t.Errorf("apagou a antiga antes de importar a nova:\n%s", chamadas)
	}
}
