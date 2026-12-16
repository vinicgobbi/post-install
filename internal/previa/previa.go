// Package previa confere, antes da execução, o que faria os módulos falharem
// no meio do caminho: pouco espaço em disco e falta de rede.
package previa

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"syscall"
	"time"

	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Limites do espaço livre em cada sistema de arquivos conferido: abaixo de
// minimo, a execução não começa (um disco cheio no meio do dpkg deixa
// pacotes pela metade); abaixo de recomendado, só um aviso (os Flatpaks, o
// VSCode e as ferramentas de desenvolvimento somam alguns GiB).
const (
	minimo      = 1 << 30
	recomendado = 5 << 30
)

// Maquina é por onde a verificação lê o sistema (trocada nos testes).
type Maquina struct {
	// Livre devolve o dispositivo de dir (para não conferir duas vezes o
	// mesmo sistema de arquivos) e os bytes livres para quem não é root.
	Livre func(dir string) (dispositivo uint64, livre uint64, err error)
	// Rede devolve erro se a internet não responder.
	Rede func() error
}

// Real é a máquina de verdade.
func Real() Maquina {
	return Maquina{Livre: livre, Rede: rede}
}

// Dirs são as pastas cujo espaço livre é conferido. No Silverblue, o / é
// só leitura e não diz o espaço do disco: os deployments ficam no /sysroot.
func Dirs(sys *sysinfo.Info) []string {
	if sys.Familia == sysinfo.FedoraAtomico {
		return []string{"/sysroot", "/var", "/home"}
	}
	return []string{"/", "/var", "/home"}
}

// Verificar confere o espaço livre em dirs e a rede. Devolve os avisos e,
// se algum sistema de arquivos tiver menos que o mínimo, um erro.
func Verificar(m Maquina, dirs []string) (avisos []string, err error) {
	vistos := map[uint64]bool{}
	var erros []error
	for _, d := range dirs {
		dev, livre, e := m.Livre(d)
		if e != nil {
			continue // a pasta pode não existir (ex.: sem /sysroot)
		}
		if vistos[dev] {
			continue
		}
		vistos[dev] = true
		switch {
		case livre < minimo:
			erros = append(erros, fmt.Errorf("só %s livres em %s: libere espaço antes (o mínimo é %s)", gib(livre), d, gib(minimo)))
		case livre < recomendado:
			avisos = append(avisos, fmt.Sprintf("Só %s livres em %s: com todos os módulos, pode faltar espaço (o recomendado é %s).", gib(livre), d, gib(recomendado)))
		}
	}
	if e := m.Rede(); e != nil {
		avisos = append(avisos, fmt.Sprintf("Sem acesso à internet (%v): os módulos que baixam algo vão falhar.", e))
	}
	return avisos, errors.Join(erros...)
}

// gib formata bytes em GiB, com uma casa.
func gib(b uint64) string {
	return fmt.Sprintf("%.1f GiB", float64(b)/(1<<30))
}

func livre(dir string) (uint64, uint64, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return 0, 0, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, fmt.Errorf("sem informação do dispositivo de %s", dir)
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(dir, &fs); err != nil {
		return 0, 0, err
	}
	return uint64(st.Dev), fs.Bavail * uint64(fs.Bsize), nil
}

// enderecoRede é consultado para saber se há internet: quase todo módulo
// baixa algo do GitHub ou passa por ele.
const enderecoRede = "https://github.com"

func rede() error {
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: runner.SemDowngrade}
	resp, err := client.Head(enderecoRede)
	if err != nil {
		return fmt.Errorf("%s não respondeu em 5 s", enderecoRede)
	}
	resp.Body.Close()
	return nil
}
