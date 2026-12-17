package previa

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

type fs struct {
	dev   uint64
	livre uint64
}

func maquina(dirs map[string]fs, rede error) Maquina {
	return Maquina{
		Livre: func(d string) (uint64, uint64, error) {
			f, ok := dirs[d]
			if !ok {
				return 0, 0, errors.New("não existe")
			}
			return f.dev, f.livre, nil
		},
		Rede: func() error { return rede },
	}
}

const gb = 1 << 30

func TestVerificar(t *testing.T) {
	semRede := errors.New("github.com não respondeu em 5 s")
	casos := []struct {
		nome   string
		dirs   map[string]fs
		rede   error
		avisos []string // trechos, na ordem
		erro   string
	}{
		{"tudo certo", map[string]fs{"/": {1, 50 * gb}, "/var": {1, 50 * gb}, "/home": {2, 200 * gb}}, nil, nil, ""},
		// O mesmo sistema de arquivos só é conferido (e avisado) uma vez.
		{"pouco espaço no /", map[string]fs{"/": {1, 3 * gb}, "/var": {1, 3 * gb}, "/home": {1, 3 * gb}}, nil, []string{"3.0 GiB livres em /:"}, ""},
		{"/home separado e cheio", map[string]fs{"/": {1, 50 * gb}, "/var": {1, 50 * gb}, "/home": {2, gb / 2}}, nil, nil, "só 0.5 GiB livres em /home"},
		{"sem rede", map[string]fs{"/": {1, 50 * gb}}, semRede, []string{"Sem acesso à internet (github.com não respondeu em 5 s)"}, ""},
		{"pasta que não existe", map[string]fs{"/var": {1, 50 * gb}}, nil, nil, ""},
	}
	for _, cc := range casos {
		avisos, err := Verificar(maquina(cc.dirs, cc.rede), []string{"/", "/var", "/home"})
		if len(avisos) != len(cc.avisos) {
			t.Errorf("%s: avisos = %q, esperado %q", cc.nome, avisos, cc.avisos)
		}
		for i := range min(len(avisos), len(cc.avisos)) {
			if !strings.Contains(avisos[i], cc.avisos[i]) {
				t.Errorf("%s: aviso %q sem %q", cc.nome, avisos[i], cc.avisos[i])
			}
		}
		if (err != nil) != (cc.erro != "") || err != nil && !strings.Contains(err.Error(), cc.erro) {
			t.Errorf("%s: erro = %v, esperado %q", cc.nome, err, cc.erro)
		}
	}
}

// No Silverblue o / é só leitura: o espaço é o do /sysroot.
func TestDirs(t *testing.T) {
	if d := Dirs(&sysinfo.Info{Familia: sysinfo.FedoraAtomico}); !slices.Contains(d, "/sysroot") || slices.Contains(d, "/") {
		t.Errorf("Silverblue: %v", d)
	}
	if d := Dirs(&sysinfo.Info{Familia: sysinfo.Ubuntu}); d[0] != "/" {
		t.Errorf("Ubuntu: %v", d)
	}
}

// Na máquina de verdade, o / sempre existe e tem algum espaço.
func TestLivreReal(t *testing.T) {
	if _, l, err := livre("/"); err != nil || l == 0 {
		t.Errorf("livre(/) = %d, %v", l, err)
	}
}
