package main

import (
	"testing"
	"time"
)

// Se a interface sai com a execução em andamento, encerrar cancela e só
// volta quando ela termina: o programa não sai deixando comandos órfãos.
func TestGuardaEsperaExecucao(t *testing.T) {
	var g guarda
	comecou, cancelado, terminou := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go g.rodar(func() {
		close(comecou)
		<-cancelado
		time.Sleep(20 * time.Millisecond)
		close(terminou)
	})
	<-comecou
	if !g.encerrar(func() { close(cancelado) }) {
		t.Error("encerrar não informou que esperou a execução")
	}
	select {
	case <-terminou:
	default:
		t.Fatal("encerrar voltou antes de a execução terminar")
	}
}

// Depois de encerrar, uma execução que ainda não tinha começado não começa.
func TestGuardaFechada(t *testing.T) {
	var g guarda
	if g.encerrar(func() { t.Error("cancelou sem execução em andamento") }) {
		t.Error("encerrar disse que esperou sem execução")
	}
	g.rodar(func() { t.Error("rodou depois de encerrar") })
}

// Com a execução já terminada, encerrar não cancela nada.
func TestGuardaTerminada(t *testing.T) {
	var g guarda
	g.rodar(func() {})
	if g.encerrar(func() { t.Error("cancelou uma execução já terminada") }) {
		t.Error("encerrar disse que esperou uma execução já terminada")
	}
}
