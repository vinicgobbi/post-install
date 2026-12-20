// Package runner executa comandos externos, downloads e escritas de arquivo
// em nome dos módulos, mandando toda a saída para o log.
//
// Em modo DryRun, tudo que altera o sistema (comandos "Run"/"Try", escrita de
// arquivos, downloads) só é registrado no log; consultas somente-leitura
// (Output/Probe/requisições HTTP) continuam sendo executadas de verdade, para
// o fluxo dos módulos seguir o mesmo caminho que seguiria numa execução real.
package runner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/vinicgobbi/post-install/internal/runlog"
)

type Runner struct {
	Ctx    context.Context
	Log    *runlog.Logger
	User   string // usuário alvo (para AsUser)
	DryRun bool
	// WorkDir é um diretório temporário exclusivo desta execução, removido
	// pelo módulo de limpeza.
	WorkDir string
	// Host substitui a máquina real nas consultas (nil = máquina real).
	// Veja host.go.
	Host Host
	// Backup substitui a pasta dos backups de WriteFile (vazio = a padrão,
	// veja DirBackup).
	Backup string
	// Box é a distrobox onde os comandos e as escritas de arquivo acontecem
	// (vazio = o próprio host). Veja box.go.
	Box string
	// Travas reconhece o gerenciador de pacotes ocupado por outro programa:
	// o comando espera a liberação, avisando no terminal (nil = não espera).
	// Veja trava.go.
	Travas Travas
}

// baseEnv é aplicado a todo comando: execução sem prompts do apt.
var baseEnv = []string{"DEBIAN_FRONTEND=noninteractive"}

func (r *Runner) command(env []string, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(r.Ctx, name, args...)
	cmd.Env = append(append(os.Environ(), baseEnv...), env...)
	// Grupo de processos próprio: no Ctrl+C mata também os filhos (ex.: o
	// "sh" de um instalador e o curl que ele disparou).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// describe monta a linha "$ comando args" mostrada no log. Scripts de várias
// linhas (bash -c / su -c) viram uma linha só, separada por "; ".
func describe(name string, args []string) string {
	parts := []string{name}
	for _, a := range args {
		if strings.Contains(a, "\n") {
			var linhas []string
			for _, l := range strings.Split(a, "\n") {
				if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
					linhas = append(linhas, l)
				}
			}
			a = "'" + strings.Join(linhas, "; ") + "'"
		}
		parts = append(parts, a)
	}
	return strings.Join(parts, " ")
}

// Run executa um comando que altera o sistema, transmitindo a saída para o
// log. Falha se o comando sair com código diferente de zero.
func (r *Runner) Run(name string, args ...string) error {
	return r.RunEnv(nil, name, args...)
}

// RunEnv é Run com variáveis de ambiente extras (ex.: ACCEPT_EULA=Y).
//
// Com o gerenciador de pacotes ocupado por outro programa (veja Travas), o
// comando espera a liberação antes de rodar; se ele falhar e a trava tiver
// sido tomada nesse meio-tempo, espera de novo e roda outra vez.
func (r *Runner) RunEnv(env []string, name string, args ...string) error {
	desc := describe(name, args)
	if len(env) > 0 {
		desc = strings.Join(env, " ") + " " + desc
	}
	nome, argumentos := name, args
	if r.Box != "" {
		desc = r.descBox(desc)
		name, args = r.comandoBox(env, true, name, args...)
		env = nil
	}
	var e esperaTrava
	for {
		if _, err := r.esperarTrava(&e, nome, argumentos); err != nil {
			return err
		}
		err := r.executar(env, desc, name, args...)
		if err == nil || r.Ctx.Err() != nil {
			return err
		}
		esperou, errTrava := r.esperarTrava(&e, nome, argumentos)
		if errTrava != nil {
			return errTrava
		}
		if !esperou {
			return err
		}
		r.Log.Infof("Executando de novo: %s", desc)
	}
}

// executar roda o comando já montado; desc é a linha mostrada no log.
func (r *Runner) executar(env []string, desc, name string, args ...string) error {
	if r.DryRun {
		r.Log.Infof("[dry-run] %s", desc)
		return nil
	}
	w := r.Log.OutputWriter()
	defer w.Close()
	fmt.Fprintf(w, "$ %s\n", desc)

	cmd := r.command(env, name, args...)
	// O mesmo writer nas duas saídas: o exec usa um só pipe, e a ordem das
	// linhas se mantém.
	fim := &fimSaida{limite: limiteFimSaida}
	saida := io.MultiWriter(w, fim)
	cmd.Stdout, cmd.Stderr = saida, saida
	if err := cmd.Run(); err != nil {
		if r.Ctx.Err() != nil {
			return r.Ctx.Err()
		}
		return &ErroComando{Desc: desc, Err: err, Saida: string(fim.buf)}
	}
	return nil
}

// ErroComando é o erro de um comando que saiu com código diferente de zero.
// A mensagem é "desc: causa"; Saida guarda o fim da saída do comando (stdout
// e stderr juntos), para quem precisa reconhecer o motivo da falha (ex.: o
// apt-get update com um espelho no meio da sincronização).
type ErroComando struct {
	Desc  string
	Err   error
	Saida string
}

func (e *ErroComando) Error() string { return e.Desc + ": " + e.Err.Error() }
func (e *ErroComando) Unwrap() error { return e.Err }

// limiteFimSaida é quanto do fim da saída o ErroComando guarda: o bastante
// para as mensagens de erro, que vêm no fim, sem guardar um log inteiro.
const limiteFimSaida = 8 << 10

// fimSaida guarda os últimos limite bytes escritos nele.
type fimSaida struct {
	buf    []byte
	limite int
}

func (f *fimSaida) Write(p []byte) (int, error) {
	f.buf = append(f.buf, p...)
	if excesso := len(f.buf) - f.limite; excesso > 0 {
		f.buf = f.buf[:copy(f.buf, f.buf[excesso:])]
	}
	return len(p), nil
}

// Try executa um comando que altera o sistema sem mostrar a saída na tela
// (só no .raw.log) e devolve se deu certo. Equivale a "cmd &>/dev/null".
func (r *Runner) Try(name string, args ...string) bool {
	if r.DryRun {
		desc := describe(name, args)
		if r.Box != "" {
			desc = r.descBox(desc)
		}
		r.Log.Infof("[dry-run] %s", desc)
		return true
	}
	if r.Box != "" {
		name, args = r.comandoBox(nil, true, name, args...)
	}
	return r.quiet(name, args...) == nil
}

// Probe executa uma consulta somente-leitura (ex.: "dpkg -s pacote") e devolve
// se ela teve sucesso. Roda mesmo em DryRun.
func (r *Runner) Probe(name string, args ...string) bool {
	if r.Box != "" {
		name, args = r.comandoBox(nil, false, name, args...)
	}
	return r.quiet(name, args...) == nil
}

func (r *Runner) quiet(name string, args ...string) error {
	if r.Host != nil {
		_, err := r.consultarHost(name, args)
		return err
	}
	cmd := r.command(nil, name, args...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	r.Log.RawWrite(fmt.Sprintf("$ %s\n%s", describe(name, args), buf.String()))
	return err
}

// Output executa uma consulta somente-leitura e devolve o stdout. Roda mesmo
// em DryRun.
func (r *Runner) Output(name string, args ...string) (string, error) {
	if r.Box != "" {
		name, args = r.comandoBox(nil, false, name, args...)
	}
	if r.Host != nil {
		out, err := r.consultarHost(name, args)
		return string(out), err
	}
	cmd := r.command(nil, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	r.Log.RawWrite(fmt.Sprintf("$ %s\n%s%s", describe(name, args), out, stderr.String()))
	if err != nil {
		return string(out), fmt.Errorf("%s: %w", describe(name, args), err)
	}
	return string(out), nil
}

// Shell executa um trecho de shell como root (bash -c).
func (r *Runner) Shell(script string) error {
	return r.Run("bash", "-c", script)
}

// userSession aponta o script para a sessão gráfica do usuário, se ela
// existir. O "su -" não traz XDG_RUNTIME_DIR nem o D-Bus da sessão, e sem
// eles o gsettings grava num backend em memória e descarta tudo sem erro.
const userSession = `if [ -z "${DBUS_SESSION_BUS_ADDRESS:-}" ] && [ -S "/run/user/$(id -u)/bus" ]; then
export XDG_RUNTIME_DIR="/run/user/$(id -u)"
export DBUS_SESSION_BUS_ADDRESS="unix:path=$XDG_RUNTIME_DIR/bus"
fi
`

// suArgs monta o "su" que roda script como o usuário alvo: login shell (com
// $HOME e PATH corretos), sempre no bash. Sem o -s, o su usaria o shell de
// login do usuário, que pode não ser compatível com sh (ex.: o fish, padrão
// do CachyOS), e os scripts dos módulos são escritos para o bash.
func (r *Runner) suArgs(script string) []string {
	return []string{"-s", "/bin/bash", "-", r.User, "-c", userSession + script}
}

// suScript é o suArgs de um script de módulo, que pode chamar exit: roda
// num subshell (veja emSubshell).
func (r *Runner) suScript(script string) []string {
	return r.suArgs(emSubshell(script))
}

// emSubshell roda o script num subshell. Num login shell, o builtin exit lê
// o ~/.bash_logout, e o padrão do Ubuntu e do Mint chama o clear_console,
// que falha sem terminal: com set -e, essa falha troca o "exit 0" do script
// por status 1. O exit de um subshell não lê o ~/.bash_logout, e o shell de
// fora termina sem exit, com o status do subshell.
func emSubshell(script string) string {
	return "(\n" + script + "\n)"
}

// AsUser executa um trecho de shell como o usuário alvo, em login shell (com
// $HOME e PATH corretos e, se houver, a sessão D-Bus dele).
func (r *Runner) AsUser(script string) error {
	if r.User == "" {
		return errors.New("usuário alvo não definido")
	}
	if r.Box != "" {
		desc := r.descBox("como " + r.User + ": " + strings.TrimSpace(describe("", []string{script})))
		return r.executar(nil, desc, "su", r.suArgs(r.scriptBox(script))...)
	}
	return r.Run("su", r.suScript(script)...)
}

// OutputAsUser executa uma consulta somente-leitura como o usuário alvo (com
// a sessão D-Bus dele) e devolve o stdout. Roda mesmo em DryRun.
func (r *Runner) OutputAsUser(script string) (string, error) {
	if r.User == "" {
		return "", errors.New("usuário alvo não definido")
	}
	if r.Box != "" {
		return r.NoHost().Output("su", r.suArgs(r.scriptBox(script))...)
	}
	return r.Output("su", r.suScript(script)...)
}

// Exists informa se um binário está no PATH.
func Exists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// ---- Arquivos ----

// WriteFile grava um arquivo do sistema como root, de forma atômica e com
// backup do conteúdo anterior (veja gravar).
func (r *Runner) WriteFile(path, content string, perm os.FileMode) error {
	if r.Box != "" {
		return r.escreverNaBox(path, content, perm)
	}
	if r.DryRun {
		r.Log.Infof("[dry-run] escrever %s (%d bytes)", path, len(content))
		r.registrarGravacao(path, content)
		return nil
	}
	return r.gravar(path, []byte(content), perm)
}

// Marca identifica esta execução (data e hora do início) no nome das pastas
// de backup.
var Marca = time.Now().Format("2006-01-02_150405")

// DirBackup é onde WriteFile guarda o conteúdo anterior dos arquivos do
// sistema que substitui, no mesmo caminho a partir da raiz (ex.:
// /var/backups/post-install/<Marca>/etc/apt/sources.list).
func (r *Runner) DirBackup() string {
	if r.Backup != "" {
		return r.Backup
	}
	return filepath.Join("/var/backups/post-install", Marca)
}

// gravar substitui path de forma atômica: grava um temporário na mesma
// pasta e o renomeia por cima, para uma queda de energia ou um disco cheio
// não deixarem o arquivo pela metade. Se o conteúdo muda, o anterior vai
// antes para DirBackup (só a primeira vez na execução, que é a do estado
// original). Um link é seguido (grava no alvo, mantendo o link), como no
// os.WriteFile; o dono de um arquivo existente é mantido.
func (r *Runner) gravar(path string, data []byte, perm os.FileMode) error {
	alvo := path
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if alvo, err = filepath.EvalSymlinks(path); err != nil {
			return err
		}
	}
	antigo, err := os.ReadFile(alvo)
	existe := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if existe && bytes.Equal(antigo, data) {
		return os.Chmod(alvo, perm)
	}
	var info os.FileInfo
	if existe {
		if info, err = os.Stat(alvo); err != nil {
			return err
		}
		if err := r.guardarBackup(alvo, antigo, info.Mode().Perm()); err != nil {
			return fmt.Errorf("backup de %s: %w", alvo, err)
		}
	}

	tmp, err := os.CreateTemp(filepath.Dir(alvo), "."+filepath.Base(alvo)+".post-install-*")
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		return err
	}
	if d, temDono := statDono(info); temDono {
		if err := tmp.Chown(d.uid, d.gid); err != nil {
			return err
		}
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), alvo); err != nil {
		return err
	}
	ok = true
	if d, err := os.Open(filepath.Dir(alvo)); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return nil
}

type dono struct{ uid, gid int }

func statDono(info os.FileInfo) (dono, bool) {
	if info == nil {
		return dono{}, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return dono{}, false
	}
	return dono{int(st.Uid), int(st.Gid)}, true
}

// guardarBackup grava o conteúdo anterior de path em DirBackup. Se já houver
// um backup dele nesta execução, mantém o primeiro.
func (r *Runner) guardarBackup(path string, conteudo []byte, perm os.FileMode) error {
	destino := filepath.Join(r.DirBackup(), path)
	if err := os.MkdirAll(filepath.Dir(destino), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, perm)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(conteudo); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	r.Log.Infof("Cópia do %s anterior em %s", path, destino)
	return nil
}

// Remove apaga um arquivo do sistema, guardando antes uma cópia em
// DirBackup. Não faz nada se ele não existir.
func (r *Runner) Remove(path string) error {
	if r.Box != "" {
		return r.Run("rm", "-f", path)
	}
	if r.DryRun {
		r.Log.Infof("[dry-run] rm -f %s", path)
		return nil
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode().IsRegular() {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := r.guardarBackup(path, data, info.Mode().Perm()); err != nil {
			return fmt.Errorf("backup de %s: %w", path, err)
		}
	}
	return os.Remove(path)
}

// maxCopia limita o que CopiarArquivo copia: nada legítimo (um pacote, uma
// imagem) chega perto, e um /dev/zero no lugar da origem não enche o disco.
const maxCopia = 4 << 30

// CopiarArquivo copia, como root, um arquivo que pode estar numa pasta do
// usuário (um pacote que ele compilou, um papel de parede) para um destino
// novo. Rodando como root, a origem é lida por um processo do usuário alvo
// (su ... cat): o root só grava o que o próprio usuário conseguiria ler, e
// trocar a origem, ou uma pasta do caminho, por um link para o /etc/shadow
// não o faz copiar o arquivo. Sem root, não há privilégio a mais e a origem
// é aberta direto, sem seguir links. Em qualquer caso, a origem precisa ser
// um arquivo comum. O destino é criado do zero (O_EXCL), sem seguir links.
func (r *Runner) CopiarArquivo(origem, destino string, perm os.FileMode) error {
	if r.Box != "" {
		return r.naoNaBox("CopiarArquivo", origem)
	}
	if r.DryRun {
		r.Log.Infof("[dry-run] copiar %s -> %s", origem, destino)
		return nil
	}
	in, esperar, err := r.abrirOrigem(origem)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, perm)
	if err != nil {
		in.Close()
		_ = esperar()
		return err
	}
	falhar := func(err error) error {
		out.Close()
		os.Remove(destino)
		in.Close() // o cat recebe SIGPIPE e termina
		_ = esperar()
		return err
	}
	n, err := io.CopyN(out, in, maxCopia+1)
	if err != nil && !errors.Is(err, io.EOF) {
		return falhar(err)
	}
	if n > maxCopia {
		return falhar(fmt.Errorf("%s passa de %d bytes", origem, int64(maxCopia)))
	}
	if err := esperar(); err != nil {
		return falhar(fmt.Errorf("lendo %s como %s: %w", origem, r.User, err))
	}
	if err := out.Close(); err != nil {
		os.Remove(destino)
		return err
	}
	return os.Chmod(destino, perm)
}

// abrirOrigem abre a origem de CopiarArquivo (veja lá) e devolve, além do
// leitor, a função que espera o processo do usuário e diz se a leitura deu
// certo.
func (r *Runner) abrirOrigem(origem string) (io.ReadCloser, func() error, error) {
	if os.Geteuid() != 0 {
		in, err := os.OpenFile(origem, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return nil, nil, fmt.Errorf("abrindo %s: %w", origem, err)
		}
		info, err := in.Stat()
		if err != nil {
			in.Close()
			return nil, nil, err
		}
		if !info.Mode().IsRegular() {
			in.Close()
			return nil, nil, fmt.Errorf("%s não é um arquivo comum", origem)
		}
		return in, func() error { return nil }, nil
	}
	if r.User == "" {
		return nil, nil, errors.New("usuário alvo não definido")
	}
	// O teste de arquivo comum e a leitura são do usuário: o máximo que ele
	// consegue trocando a origem no meio é a cópia de algo que ele já lê.
	q := "'" + strings.ReplaceAll(origem, "'", `'\''`) + "'"
	script := "[ -f " + q + " ] || { echo " + q + "' não é um arquivo comum' >&2; exit 1; }\nexec cat -- " + q
	cmd := r.command(nil, "su", r.suScript(script)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	esperar := func() error {
		if err := cmd.Wait(); err != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				return fmt.Errorf("%w: %s", err, msg)
			}
			return err
		}
		return nil
	}
	return out, esperar, nil
}

func (r *Runner) AppendFile(path, content string) error {
	if r.Box != "" {
		if r.DryRun {
			r.Log.Infof("[dry-run] %s", r.descBox(fmt.Sprintf("acrescentar a %s: %q", path, content)))
			return nil
		}
		return r.Run("sh", "-c", `printf '%s' "$1" >> "$2"`, "sh", content, path)
	}
	if r.DryRun {
		r.Log.Infof("[dry-run] acrescentar a %s: %q", path, content)
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return err
}

func (r *Runner) MkdirAll(path string, perm os.FileMode) error {
	if r.Box != "" {
		return r.Run("mkdir", "-p", "-m", fmt.Sprintf("%o", perm), path)
	}
	if r.DryRun {
		r.Log.Infof("[dry-run] mkdir -p %s", path)
		return nil
	}
	return os.MkdirAll(path, perm)
}

func (r *Runner) Chmod(path string, perm os.FileMode) error {
	if r.Box != "" {
		return r.Run("chmod", fmt.Sprintf("%o", perm), path)
	}
	if r.DryRun {
		return nil
	}
	return os.Chmod(path, perm)
}

// Symlink equivale a "ln -sf alvo link".
func (r *Runner) Symlink(target, link string) error {
	if r.Box != "" {
		return r.Run("ln", "-sfn", target, link)
	}
	if r.DryRun {
		r.Log.Infof("[dry-run] ln -sf %s %s", target, link)
		return nil
	}
	if err := os.Remove(link); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Symlink(target, link)
}

func (r *Runner) RemoveAll(path string) error {
	if r.Box != "" {
		return r.Run("rm", "-rf", path)
	}
	if r.DryRun {
		r.Log.Infof("[dry-run] rm -rf %s", path)
		return nil
	}
	return os.RemoveAll(path)
}

// ---- Rede ----

// SemDowngrade recusa redirecionamentos de https:// para http://, que
// tirariam a proteção do TLS no meio do caminho. Serve de CheckRedirect para
// todo cliente HTTP do programa.
func SemDowngrade(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("redirecionamentos demais")
	}
	if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("redirecionamento inseguro de %s para %s", via[0].URL, req.URL)
	}
	return nil
}

var (
	httpClient = &http.Client{Timeout: 10 * time.Minute, CheckRedirect: SemDowngrade}
	// getClient não tem timeout próprio: cada Get define o seu pelo contexto.
	getClient = &http.Client{CheckRedirect: SemDowngrade}
)

// maxGet limita o corpo lido por Get (APIs, listas, páginas HTML): nada
// legítimo aqui chega perto disso.
const maxGet = 32 << 20

// Get faz uma requisição GET somente-leitura com timeout e devolve o corpo.
// Falha em status HTTP de erro (equivale a "curl -f").
func (r *Runner) Get(url string, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(r.Ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "post-install")
	client := getClient
	if r.Host != nil {
		client = &http.Client{Transport: r.Host.Transport(), CheckRedirect: SemDowngrade}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("GET %s: HTTP %d", url, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxGet+1))
	if err == nil && len(body) > maxGet {
		return nil, fmt.Errorf("GET %s: resposta maior que %d MiB", url, maxGet>>20)
	}
	return body, err
}

// Download baixa uma URL para dest com algumas tentativas antes de desistir,
// para tolerar instabilidade de rede.
func (r *Runner) Download(url, dest string) error {
	if r.DryRun {
		r.Log.Infof("[dry-run] baixar %s -> %s", url, dest)
		return nil
	}
	const tentativas = 3
	var err error
	for i := 1; i <= tentativas; i++ {
		if err = r.downloadOnce(url, dest); err == nil {
			return nil
		}
		if r.Ctx.Err() != nil {
			return r.Ctx.Err()
		}
		r.Log.Warnf("Falha ao baixar %s (tentativa %d/%d): %v", url, i, tentativas, err)
		time.Sleep(time.Duration(i) * time.Second)
	}
	return fmt.Errorf("não foi possível baixar %s após %d tentativas: %w", url, tentativas, err)
}

func (r *Runner) downloadOnce(url, dest string) error {
	req, err := http.NewRequestWithContext(r.Ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "post-install")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		return err
	}
	r.Log.RawWrite(fmt.Sprintf("download %s -> %s\n", url, dest))
	return os.Rename(tmp, dest)
}

// DownloadVerified é Download conferindo o SHA-256 (hex) do arquivo baixado.
// Em DryRun só registra, como Download.
func (r *Runner) DownloadVerified(url, dest, sha string) error {
	if err := r.Download(url, dest); err != nil || r.DryRun {
		return err
	}
	if err := VerifySHA256(dest, sha); err != nil {
		os.Remove(dest)
		return err
	}
	return nil
}

// VerifySHA256 compara o SHA-256 de um arquivo com o esperado (hex).
func VerifySHA256(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return fmt.Errorf("SHA-256 de %s (%s) não confere com o esperado (%s)", filepath.Base(path), got, want)
	}
	return nil
}

// VerifyKey confere se todas as chaves primárias de um arquivo de chave
// OpenPGP (armored ou binário) estão entre os fingerprints esperados. O gpg
// roda com um --homedir temporário: como root numa instalação nova, o
// /root/.gnupg não existe. Em DryRun (o arquivo não foi baixado) não faz nada.
func (r *Runner) VerifyKey(path string, fingerprints ...string) error {
	if r.DryRun {
		return nil
	}
	// O arquivo foi baixado no host (Download sempre baixa no host), e o
	// gpg confere lá.
	r = r.NoHost()
	home, err := os.MkdirTemp(r.WorkDir, "gnupg-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	out, err := r.Output("gpg", "--homedir", home, "--batch", "--with-colons", "--show-keys", path)
	if err != nil {
		return err
	}
	primarias := primaryFingerprints(out)
	if len(primarias) == 0 {
		return fmt.Errorf("nenhuma chave encontrada em %s", filepath.Base(path))
	}
	for _, fp := range primarias {
		ok := false
		for _, want := range fingerprints {
			ok = ok || strings.EqualFold(fp, want)
		}
		if !ok {
			return fmt.Errorf("chave %s em %s não é nenhuma das esperadas (%s)", fp, filepath.Base(path), strings.Join(fingerprints, ", "))
		}
	}
	r.Log.Infof("Fingerprint da chave %s confere.", filepath.Base(path))
	return nil
}

// primaryFingerprints extrai, da saída "--with-colons" do gpg, o fingerprint
// de cada chave primária (o registro "fpr" logo após um "pub").
func primaryFingerprints(colons string) []string {
	var out []string
	aposPub := false
	for _, l := range strings.Split(colons, "\n") {
		campos := strings.Split(l, ":")
		switch campos[0] {
		case "pub":
			aposPub = true
		case "fpr":
			if aposPub && len(campos) > 9 {
				out = append(out, campos[9])
			}
			aposPub = false
		}
	}
	return out
}

// Temp devolve um caminho dentro do WorkDir. O nome pode vir de uma API (a
// tag ou o asset de uma release), então só o último componente conta: um
// "../x" não sai do WorkDir.
func (r *Runner) Temp(name string) string {
	base := filepath.Base(name)
	if base == "." || base == ".." || base == string(filepath.Separator) {
		base = "arquivo"
	}
	return filepath.Join(r.WorkDir, base)
}
