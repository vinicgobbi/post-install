package rede

import (
	"slices"
	"testing"
)

func TestOpcoesDNS(t *testing.T) {
	dns, dom := opcoesDNS(`client
remote vpn.example.com 1194
dhcp-option DNS 10.0.0.1
  dhcp-option DNS 10.0.0.2
dhcp-option DOMAIN corp.local
dhcp-option DOMAIN-SEARCH lab.local
# dhcp-option DNS 9.9.9.9
`)
	if !slices.Equal(dns, []string{"10.0.0.1", "10.0.0.2"}) {
		t.Errorf("dns = %v", dns)
	}
	if !slices.Equal(dom, []string{"corp.local", "lab.local"}) {
		t.Errorf("dominios = %v", dom)
	}
}

func TestLerConexoesNM(t *testing.T) {
	saida := "Wired connection 1:a-1:802-3-ethernet\nvpn\\:corp:b-2:vpn\nempresa:c-3:vpn\nempresa:d-4:vpn\n"
	got := lerConexoesNM(saida)
	want := []conexaoNM{{"Wired connection 1", "a-1", "802-3-ethernet"}, {"vpn:corp", "b-2", "vpn"}, {"empresa", "c-3", "vpn"}, {"empresa", "d-4", "vpn"}}
	if !slices.Equal(got, want) {
		t.Errorf("lerConexoesNM = %v, esperado %v", got, want)
	}
	if uuids, outro := vpnsComNome(got, "empresa"); !slices.Equal(uuids, []string{"c-3", "d-4"}) || outro != "" {
		t.Errorf("vpnsComNome = %v, %q", uuids, outro)
	}
	if _, outro := vpnsComNome(got, "Wired connection 1"); outro != "802-3-ethernet" {
		t.Errorf("vpnsComNome não acusou a conexão cabeada homônima: %q", outro)
	}
}
