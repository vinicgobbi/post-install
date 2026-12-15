// Comando assinar: assina o pacote de uma release para a atualização
// automática conferir (veja internal/update/assinatura.go). Não vai no
// pacote da release; roda no workflow de release e, uma vez, para gerar a
// chave:
//
//	go run ./cmd/assinar -gerar /caminho/da/chave
//	    grava a chave privada (0600) e mostra a pública, que vai em
//	    chavePublica (internal/update/assinatura.go)
//	POST_INSTALL_CHAVE_ASSINATURA=... go run ./cmd/assinar -tag vX.Y.Z pacote.tar.gz
//	    grava pacote.tar.gz.sig
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/vinicgobbi/post-install/internal/update"
)

const varChave = "POST_INSTALL_CHAVE_ASSINATURA"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "assinar:", err)
		os.Exit(1)
	}
}

func run() error {
	gerar := flag.String("gerar", "", "gera um par de chaves e grava a privada neste arquivo")
	tag := flag.String("tag", "", "tag da release (vX.Y.Z)")
	flag.Parse()

	if *gerar != "" {
		privada, publica, err := update.GerarChave()
		if err != nil {
			return err
		}
		f, err := os.OpenFile(*gerar, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(f, privada); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		fmt.Printf("Chave privada gravada em %s (guarde-a no secret %s e apague o arquivo).\n", *gerar, varChave)
		fmt.Printf("Chave pública, para chavePublica em internal/update/assinatura.go:\n%s\n", publica)
		return nil
	}

	if *tag == "" || flag.NArg() != 1 {
		return errors.New("uso: assinar -tag vX.Y.Z pacote.tar.gz (ou -gerar arquivo)")
	}
	privada := os.Getenv(varChave)
	if privada == "" {
		return fmt.Errorf("%s não definida: a release não pode sair sem assinatura", varChave)
	}
	pacote := flag.Arg(0)
	sha, err := update.Sha256Arquivo(pacote)
	if err != nil {
		return err
	}
	sig, err := update.Assinar(privada, *tag, sha)
	if err != nil {
		return err
	}
	return os.WriteFile(pacote+".sig", []byte(sig+"\n"), 0o644)
}
