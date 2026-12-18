package openlogi

import "testing"

func TestAsset(t *testing.T) {
	for nome, want := range map[string]bool{
		"openlogi-v0.9.0-linux-amd64.deb":                 true,
		"openlogi-v0.9.0-linux-amd64.deb.minisig":         false,
		"openlogi-v0.9.0-linux-arm64.deb":                 false,
		"openlogi-v0.9.0-linux-amd64.rpm":                 false,
		"OpenLogi-v0.9.0-windows-x86_64.msi":              false,
		"openlogi-v0.9.0-linux-amd64.pkg.tar.zst":         false,
		"openlogi-v0.9.0-linux-amd64.pkg.tar.zst.minisig": false,
	} {
		if got := asset(nome, "amd64", ".deb"); got != want {
			t.Errorf("asset(%q, amd64, .deb) = %v, esperado %v", nome, got, want)
		}
	}
	if !asset("openlogi-v0.9.0-linux-arm64.pkg.tar.zst", "arm64", ".pkg.tar.zst") {
		t.Error("o .pkg.tar.zst do arm64 deveria casar")
	}
}
