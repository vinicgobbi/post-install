package runner

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Com Runner.Box preenchido, o runner trabalha dentro de uma distrobox (no
// Fedora Silverblue, a box de desenvolvimento), como o usuário alvo, que é o
// dono do container (Podman rootless):
//
//   - Run/Try/Shell rodam com o sudo da box (sem senha, configurado pelo
//     distrobox); Probe/Output, sem ele;
//   - AsUser roda o script num bash de login da box (com a home dela);
//   - WriteFile grava um temporário no host e o copia para dentro com o
//     install; MkdirAll, Chmod, Symlink e RemoveAll viram comandos na box;
//   - LookPath/Exists/ReadFile/FileExists consultam a box;
//   - Download, Get e VerifyKey continuam no host: o arquivo baixado fica no
//     WorkDir, que a box enxerga em /run/host (o distrobox monta a raiz do
//     host lá). Os caminhos do WorkDir nos comandos e nos scripts são
//     traduzidos para esse ponto de montagem.

// raizHostNaBox é onde o distrobox monta a raiz do host dentro da box.
const raizHostNaBox = "/run/host"

// NaBox devolve uma cópia do runner que trabalha dentro da distrobox nome.
func (r *Runner) NaBox(nome string) *Runner {
	rr := *r
	rr.Box = nome
	return &rr
}

// NoHost devolve uma cópia do runner que trabalha no host.
func (r *Runner) NoHost() *Runner {
	if r.Box == "" {
		return r
	}
	rr := *r
	rr.Box = ""
	return &rr
}

// CaminhoDoHost devolve o caminho de um arquivo do host como ele é visto de
// onde o runner trabalha: na box, pela raiz do host montada em /run/host.
func (r *Runner) CaminhoDoHost(p string) string {
	if r.Box == "" {
		return p
	}
	return raizHostNaBox + p
}

// descBox marca a linha do log como executada na box.
func (r *Runner) descBox(desc string) string {
	return "[box " + r.Box + "] " + r.traduzir(desc)
}

// traduzir troca os caminhos do WorkDir (no host) pelos vistos de dentro da
// box.
func (r *Runner) traduzir(s string) string {
	if r.WorkDir == "" {
		return s
	}
	return strings.ReplaceAll(s, r.WorkDir, raizHostNaBox+r.WorkDir)
}

// entrarBox é o início de todo comando na box: sem TTY (não há terminal) e
// sem tentar entrar no diretório atual do host.
func (r *Runner) entrarBox() string {
	return "distrobox enter --no-tty --no-workdir --name " + citar(r.Box) + " -- "
}

// comandoBox monta o "su" que roda name/args dentro da box como o usuário
// alvo; root usa o sudo da box (env vira "sudo env K=V").
func (r *Runner) comandoBox(env []string, root bool, name string, args ...string) (string, []string) {
	var partes []string
	if root {
		partes = append(partes, "sudo")
	}
	if len(env) > 0 {
		partes = append(partes, "env")
		partes = append(partes, env...)
	}
	partes = append(partes, name)
	partes = append(partes, args...)
	for i, p := range partes {
		partes[i] = citar(r.traduzir(p))
	}
	return "su", r.suArgs(r.entrarBox() + strings.Join(partes, " "))
}

// scriptBox roda um script como o usuário num bash de login da box.
func (r *Runner) scriptBox(script string) string {
	return r.entrarBox() + "bash -lc " + citar(emSubshell(r.traduzir(script)))
}

// escreverNaBox grava o conteúdo num temporário do WorkDir (legível pela
// box) e o instala no destino, dentro da box, com a permissão pedida.
func (r *Runner) escreverNaBox(path, content string, perm os.FileMode) error {
	if r.DryRun {
		r.Log.Infof("[dry-run] %s", r.descBox(fmt.Sprintf("escrever %s (%d bytes)", path, len(content))))
		r.registrarGravacao(path, content)
		return nil
	}
	f, err := os.CreateTemp(r.WorkDir, "box-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil {
		return err
	}
	return r.Run("install", "-D", "-m", fmt.Sprintf("%04o", perm), f.Name(), path)
}

// errNaoNaBox: consultas que não fazem sentido de fora da box.
var errNaoNaBox = errors.New("operação não suportada dentro da box")

func (r *Runner) naoNaBox(op, path string) error {
	return fmt.Errorf("%s %s (box %s): %w", op, path, r.Box, errNaoNaBox)
}

var reSeguro = regexp.MustCompile(`^[A-Za-z0-9_./=:@%+,-]+$`)

// citar protege um valor para o shell (sem aspas quando não precisa, para
// o log ficar legível).
func citar(s string) string {
	if reSeguro.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
