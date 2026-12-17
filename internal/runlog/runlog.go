// Package runlog grava o log de cada execução e repassa as mensagens para a
// interface (TUI ou modo texto).
//
// Cada execução gera dois arquivos no diretório de logs:
//
//	<prefixo>_<timestamp>.log      só as mensagens info/aviso/erro/sucesso/passo,
//	                               com hora e nível, sem código de cor.
//	<prefixo>_<timestamp>.raw.log  transcrição bruta e completa, incluindo a
//	                               saída crua de apt/curl/flatpak etc.
package runlog

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Level int

const (
	Info Level = iota
	Success
	Warn
	Error
	Step
	// Output é uma linha de saída crua de um comando externo.
	Output
)

func (l Level) String() string {
	switch l {
	case Info:
		return "INFO"
	case Success:
		return "OK"
	case Warn:
		return "AVISO"
	case Error:
		return "ERRO"
	case Step:
		return "PASSO"
	default:
		return "SAIDA"
	}
}

type Entry struct {
	Level Level
	Text  string
	Time  time.Time
}

type Logger struct {
	mu       sync.Mutex
	clean    *os.File
	raw      *os.File
	sink     func(Entry)
	warnings atomic.Int64

	CleanPath string
	RawPath   string
	// dir é o diretório de logs quando foi criado por New (só então Chown
	// muda o dono dele também).
	dir string
}

// agora é o relógio usado no nome dos arquivos (os testes o fixam).
var agora = time.Now

// New cria os arquivos de log em dir. Com dir vazio, nada é gravado em disco
// (as mensagens só vão para o sink).
//
// O programa roda como root e dir costuma ser de um usuário (ao lado do
// binário, ou logs/ passado para o usuário alvo por Chown): os arquivos são
// sempre criados do zero (O_EXCL) e sem seguir links (O_NOFOLLOW), para um
// link plantado no nome previsível não fazer o root truncar e passar para o
// usuário um arquivo do sistema (ex.: o /etc/shadow).
func New(dir, prefixo string) (*Logger, error) {
	l := &Logger{}
	if dir == "" {
		return l, nil
	}
	if err := conferirDiretorio(dir); err != nil {
		return nil, err
	}
	// Os logs trazem a saída completa dos comandos: só o dono lê.
	if _, err := os.Lstat(dir); os.IsNotExist(err) {
		l.dir = dir
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("criando diretório de logs: %w", err)
	}
	ts := agora().Format("2006-01-02_150405")
	var err error
	for n := 1; n <= 20; n++ {
		nome := fmt.Sprintf("%s_%s", prefixo, ts)
		if n > 1 {
			nome = fmt.Sprintf("%s-%d", nome, n)
		}
		l.CleanPath = filepath.Join(dir, nome+".log")
		l.RawPath = filepath.Join(dir, nome+".raw.log")
		if l.clean, err = criar(l.CleanPath); err != nil {
			if os.IsExist(err) {
				continue
			}
			return nil, err
		}
		if l.raw, err = criar(l.RawPath); err != nil {
			l.clean.Close()
			os.Remove(l.CleanPath)
			if os.IsExist(err) {
				continue
			}
			return nil, err
		}
		return l, nil
	}
	return nil, fmt.Errorf("não foi possível criar um arquivo de log novo em %s: %w", dir, err)
}

// criar abre um arquivo que ainda não existe, sem seguir links.
func criar(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY|syscall.O_NOFOLLOW, 0o600)
}

// conferirDiretorio recusa um diretório de logs que seja link de outro
// usuário que não o root (um link do root, ex.: /var/log/x -> /srv/x, vale).
func conferirDiretorio(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil
	}
	if info.Mode()&fs.ModeSymlink == 0 {
		if !info.IsDir() {
			return fmt.Errorf("%s existe e não é um diretório", dir)
		}
		return nil
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Uid == 0 {
		return nil
	}
	return fmt.Errorf("o diretório de logs %s é um link simbólico de outro usuário: aponte --log-dir para o diretório de verdade", dir)
}

// Chown passa os arquivos de log (e o diretório, se foi criado por New) para
// o usuário alvo: o programa roda como root, e sem isso o usuário não
// conseguiria nem ler nem apagar os logs da pasta dele. Os arquivos mudam de
// dono pelo descritor já aberto, e o diretório sem seguir link: trocar o
// caminho por um link no meio do caminho não muda o dono de outra coisa.
func (l *Logger) Chown(uid, gid int) error {
	for _, f := range []*os.File{l.clean, l.raw} {
		if f == nil {
			continue
		}
		if err := f.Chown(uid, gid); err != nil {
			return err
		}
	}
	if l.dir != "" {
		return os.Lchown(l.dir, uid, gid)
	}
	return nil
}

// SetSink define quem recebe cada mensagem (a TUI ou o modo texto).
func (l *Logger) SetSink(fn func(Entry)) {
	l.mu.Lock()
	l.sink = fn
	l.mu.Unlock()
}

func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.clean != nil {
		l.clean.Close()
	}
	if l.raw != nil {
		l.raw.Close()
	}
}

// Warnings devolve quantos avisos foram emitidos até agora (o engine usa a
// diferença antes/depois de cada módulo para marcar "concluído com avisos").
func (l *Logger) Warnings() int64 { return l.warnings.Load() }

func (l *Logger) Infof(format string, a ...any)    { l.emit(Info, fmt.Sprintf(format, a...)) }
func (l *Logger) Successf(format string, a ...any) { l.emit(Success, fmt.Sprintf(format, a...)) }
func (l *Logger) Warnf(format string, a ...any)    { l.emit(Warn, fmt.Sprintf(format, a...)) }
func (l *Logger) Errorf(format string, a ...any)   { l.emit(Error, fmt.Sprintf(format, a...)) }
func (l *Logger) Stepf(format string, a ...any)    { l.emit(Step, fmt.Sprintf(format, a...)) }

func (l *Logger) emit(level Level, text string) {
	if level == Warn {
		l.warnings.Add(1)
	}
	now := time.Now()
	l.mu.Lock()
	if l.clean != nil {
		fmt.Fprintf(l.clean, "%s [%s] %s\n", now.Format("2006-01-02 15:04:05"), level, text)
	}
	if l.raw != nil {
		fmt.Fprintf(l.raw, "[%s] %s\n", level, text)
	}
	sink := l.sink
	l.mu.Unlock()
	if sink != nil {
		sink(Entry{Level: level, Text: text, Time: now})
	}
}

// RawWrite grava texto só no .raw.log (saída de consultas silenciosas).
func (l *Logger) RawWrite(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.raw != nil {
		l.raw.WriteString(s)
	}
}

// OutputWriter devolve um io.Writer para a saída de um comando externo: os
// bytes vão crus para o .raw.log e cada linha (quebrada em \n ou \r, para
// barras de progresso) é repassada ao sink como Output.
func (l *Logger) OutputWriter() io.WriteCloser {
	return &lineWriter{l: l}
}

type lineWriter struct {
	l   *Logger
	buf []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.l.mu.Lock()
	if w.l.raw != nil {
		w.l.raw.Write(p)
	}
	w.l.mu.Unlock()

	w.buf = append(w.buf, p...)
	for {
		i := strings.IndexAny(string(w.buf), "\r\n")
		if i < 0 {
			break
		}
		w.flushLine(string(w.buf[:i]))
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

func (w *lineWriter) Close() error {
	if len(w.buf) > 0 {
		w.flushLine(string(w.buf))
		w.buf = nil
	}
	return nil
}

func (w *lineWriter) flushLine(line string) {
	line = strings.TrimRight(line, " \t")
	if line == "" {
		return
	}
	w.l.mu.Lock()
	sink := w.l.sink
	w.l.mu.Unlock()
	if sink != nil {
		sink(Entry{Level: Output, Text: line, Time: time.Now()})
	}
}
