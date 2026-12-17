package repo

import (
	"slices"
	"testing"
)

func TestDepsSRCINFO(t *testing.T) {
	srcinfo := `pkgbase = php-sqlsrv
	pkgver = 5.13.0
	arch = x86_64
	makedepends = php>=8.1
	depends = php
	depends = msodbcsql
	depends_x86_64 = libfoo.so=1-64
	depends_aarch64 = so-no-arm
	checkdepends = phpunit

pkgname = php-sqlsrv
	depends = unixodbc
`
	got, err := DepsSRCINFO(srcinfo)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"php", "msodbcsql", "libfoo.so", "unixodbc"}
	if !slices.Equal(got, want) {
		t.Errorf("DepsSRCINFO = %v, quer %v", got, want)
	}
	// Um nome que viraria opção do pacman é recusado.
	if _, err := DepsSRCINFO("\tdepends = --overwrite=*\n"); err == nil {
		t.Error("aceitou uma dependência que começa com -")
	}
}

func TestVersaoSRCINFO(t *testing.T) {
	for srcinfo, want := range map[string]string{
		"pkgbase = x\n\tpkgver = 1.2\n\tpkgrel = 3\n":              "1.2-3",
		"pkgbase = x\n\tpkgver = 1.2\n\tpkgrel = 3\n\tepoch = 2\n": "2:1.2-3",
		"pkgbase = x\n\tpkgver = 1.2\n\tpkgrel = 3\n\tepoch = 0\n": "1.2-3",
	} {
		if got := VersaoSRCINFO(srcinfo); got != want {
			t.Errorf("VersaoSRCINFO(%q) = %q, quer %q", srcinfo, got, want)
		}
	}
}

func TestConteudoRepoRPM(t *testing.T) {
	conteudo := ConteudoRepoRPM("exemplo", "Exemplo", "https://exemplo.test/rpm", "/etc/pki/rpm-gpg/exemplo.asc")
	if conteudo != `[exemplo]
name=Exemplo
baseurl=https://exemplo.test/rpm
enabled=1
gpgcheck=1
gpgkey=file:///etc/pki/rpm-gpg/exemplo.asc
` {
		t.Errorf("repo:\n%s", conteudo)
	}
}

func TestClonarFixado(t *testing.T) {
	got := ClonarFixado("https://exemplo.test/x.git", "abc'1", `"$dir/x"`)
	want := "git clone --quiet 'https://exemplo.test/x.git' \"$dir/x\"\n" +
		"git -C \"$dir/x\" -c advice.detachedHead=false checkout --quiet 'abc'\\''1'\n"
	if got != want {
		t.Errorf("ClonarFixado:\n%s\nesperado:\n%s", got, want)
	}
}
