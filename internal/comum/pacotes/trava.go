package pacotes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// travasApt são as travas do apt e do dpkg: a da interface (lock-frontend),
// a do dpkg, a das listas (o update) e a do cache dos pacotes baixados.
var travasApt = []string{
	"/var/lib/dpkg/lock-frontend",
	"/var/lib/dpkg/lock",
	"/var/lib/apt/lists/lock",
	"/var/cache/apt/archives/lock",
}

// travasRpm são as travas do banco do rpm (no caminho novo e no antigo) e
// a da transação do dnf5, que o PackageKit (a loja) também segura.
var travasRpm = []string{
	"/usr/lib/sysimage/rpm/.rpm.lock",
	"/var/lib/rpm/.rpm.lock",
	"/run/dnf/rpmtransaction.lock",
}

// travaPacman é a trava do pacman: um arquivo que existe enquanto ele (ou
// outro programa da libalpm, como o pamac) mexe nos pacotes.
const travaPacman = "/var/lib/pacman/db.lck"

// Travas reconhece, na máquina real, quando um gerenciador de pacotes está
// ocupado por outro programa (implementa runner.Travas). As funções são
// trocáveis nos testes.
type Travas struct {
	ler       func(string) ([]byte, error)
	inode     func(string) (maior, menor, ino uint64, ok bool)
	processos func() []int
	rpmOstree func() ([]byte, error)
	proprio   int
}

// NovasTravas devolve as Travas da máquina real.
func NovasTravas() *Travas {
	return &Travas{
		ler:       os.ReadFile,
		inode:     inodeReal,
		processos: processosReais,
		rpmOstree: statusRpmOstree,
		proprio:   os.Getpid(),
	}
}

// Ocupada diz se o comando name precisa de uma trava ocupada e quem a segura.
func (t *Travas) Ocupada(name string, args []string) (string, bool, error) {
	switch filepath.Base(name) {
	case "apt-get", "apt", "dpkg", "aptitude":
		dono, ok := t.porArquivo(travasApt)
		return dono, ok, nil
	case "dnf", "dnf5", "yum", "rpm":
		dono, ok := t.porArquivo(travasRpm)
		return dono, ok, nil
	case "pacman":
		return t.pacman()
	case "rpm-ostree":
		if len(args) > 0 && args[0] == "status" {
			return "", false, nil
		}
		dono, ok := t.transacaoRpmOstree()
		return dono, ok, nil
	}
	return "", false, nil
}

// porArquivo procura, no /proc/locks, outro processo segurando uma das
// travas dadas. A trava é reconhecida pelo dispositivo e pelo inode do
// arquivo, como o /proc/locks os mostra; assim não depende do lslocks, que
// não vem em toda instalação.
func (t *Travas) porArquivo(caminhos []string) (string, bool) {
	dados, err := t.ler("/proc/locks")
	if err != nil {
		return "", false
	}
	type chave struct{ maior, menor, ino uint64 }
	alvos := map[chave]bool{}
	for _, c := range caminhos {
		if maior, menor, ino, ok := t.inode(c); ok {
			alvos[chave{maior, menor, ino}] = true
		}
	}
	for _, linha := range strings.Split(string(dados), "\n") {
		campos := strings.Fields(linha)
		// "1: POSIX ADVISORY WRITE 130 00:5b:13504004 0 EOF"; quem espera
		// pela trava aparece com "->" depois do número e não a segura.
		if len(campos) < 6 || campos[1] == "->" {
			continue
		}
		pid, err := strconv.Atoi(campos[4])
		if err != nil || pid == t.proprio {
			continue
		}
		partes := strings.Split(campos[5], ":")
		if len(partes) != 3 {
			continue
		}
		maior, e1 := strconv.ParseUint(partes[0], 16, 64)
		menor, e2 := strconv.ParseUint(partes[1], 16, 64)
		ino, e3 := strconv.ParseUint(partes[2], 10, 64)
		if e1 != nil || e2 != nil || e3 != nil || !alvos[chave{maior, menor, ino}] {
			continue
		}
		return t.nomeProcesso(pid), true
	}
	return "", false
}

// pacman: com o db.lck, espera se algum programa da libalpm estiver rodando.
// Sem nenhum, a trava sobrou de um pacman interrompido e esperar não adianta:
// o erro diz como apagá-la, o que fica com o usuário.
func (t *Travas) pacman() (string, bool, error) {
	if _, err := t.ler(travaPacman); err != nil {
		return "", false, nil
	}
	for _, pid := range t.processos() {
		if pid == t.proprio {
			continue
		}
		if mapas, err := t.ler(fmt.Sprintf("/proc/%d/maps", pid)); err == nil && bytes.Contains(mapas, []byte("/libalpm.so")) {
			return t.nomeProcesso(pid), true, nil
		}
	}
	if _, err := t.ler(travaPacman); err != nil { // liberada durante a busca
		return "", false, nil
	}
	return "", false, fmt.Errorf("o %s sobrou de um pacman que não está mais rodando; confira se nenhum gerenciador de pacotes está aberto e apague-o com: sudo rm %s", travaPacman, travaPacman)
}

// transacaoRpmOstree lê a transação em andamento no "rpm-ostree status
// --json" (null quando não há nenhuma).
func (t *Travas) transacaoRpmOstree() (string, bool) {
	saida, err := t.rpmOstree()
	if err != nil {
		return "", false
	}
	var status struct {
		Transaction []string `json:"transaction"`
	}
	if json.Unmarshal(saida, &status) != nil || len(status.Transaction) == 0 {
		return "", false
	}
	return fmt.Sprintf("uma transação %q do rpm-ostree", status.Transaction[0]), true
}

// nomeProcesso é "nome (PID n)", ou só o PID se o processo já terminou.
func (t *Travas) nomeProcesso(pid int) string {
	if pid <= 0 {
		return "outro programa"
	}
	if nome, err := t.ler(fmt.Sprintf("/proc/%d/comm", pid)); err == nil && len(bytes.TrimSpace(nome)) > 0 {
		return fmt.Sprintf("%s (PID %d)", bytes.TrimSpace(nome), pid)
	}
	return fmt.Sprintf("o processo %d", pid)
}

// inodeReal devolve o dispositivo (maior e menor, na codificação do Linux) e
// o inode do arquivo.
func inodeReal(caminho string) (maior, menor, ino uint64, ok bool) {
	fi, err := os.Stat(caminho)
	if err != nil {
		return 0, 0, 0, false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, 0, false
	}
	dev := uint64(st.Dev) // o tipo do campo muda entre as arquiteturas
	maior = (dev>>8)&0xfff | (dev>>32)&^uint64(0xfff)
	menor = dev&0xff | (dev>>12)&^uint64(0xff)
	return maior, menor, uint64(st.Ino), true
}

// processosReais lista os PIDs em /proc.
func processosReais() []int {
	entradas, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var pids []int
	for _, e := range entradas {
		if pid, err := strconv.Atoi(e.Name()); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}

// statusRpmOstree roda o "rpm-ostree status --json", com prazo: o daemon
// pode demorar a responder, mas não deve prender a conferência.
func statusRpmOstree() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "rpm-ostree", "status", "--json").Output()
}
