package runner

import (
	"context"
	"fmt"
	"time"
)

// Travas reconhece quando um comando precisa de uma trava (lock) que outro
// programa segura agora: o gerenciador de pacotes, ocupado pela atualização
// automática, pela loja de aplicativos ou por outro terminal. Quem implementa
// é o pacote pacotes, que conhece as travas de cada gerenciador.
type Travas interface {
	// Ocupada diz se o comando name precisa de uma trava ocupada e quem a
	// segura (ex.: "unattended-upgr (PID 1234)"). Um erro quer dizer que
	// esperar não adianta (ex.: uma trava que sobrou de um programa que já
	// terminou) e falha o comando com ele.
	Ocupada(name string, args []string) (dono string, ocupada bool, err error)
}

// Quanto tempo, no máximo, um comando espera pela trava, de quanto em quanto
// tempo ela é conferida e de quanto em quanto tempo o aviso é repetido.
// Variáveis para os testes.
var (
	limiteTrava    = 30 * time.Minute
	intervaloTrava = 5 * time.Second
	lembreteTrava  = time.Minute
)

// esperaTrava acompanha a espera de um comando pela trava, entre as
// conferências antes de rodar e depois de uma falha.
type esperaTrava struct {
	inicio   time.Time
	lembrete time.Time
	avisado  bool
}

// esperarTrava espera enquanto o comando precisar de uma trava ocupada,
// avisando no terminal, e devolve se precisou esperar. Falha depois de
// limiteTrava, com o cancelamento ou quando esperar não adianta.
func (r *Runner) esperarTrava(e *esperaTrava, name string, args []string) (bool, error) {
	if r.Travas == nil || r.DryRun || r.Box != "" {
		return false, nil
	}
	esperou := false
	for {
		dono, ocupada, err := r.Travas.Ocupada(name, args)
		if err != nil {
			return esperou, err
		}
		if !ocupada {
			if esperou {
				r.Log.Infof("O gerenciador de pacotes foi liberado; continuando.")
			}
			return esperou, nil
		}
		agora := time.Now()
		if e.inicio.IsZero() {
			e.inicio = agora
		}
		if agora.Sub(e.inicio) >= limiteTrava {
			return esperou, fmt.Errorf("o gerenciador de pacotes continua ocupado por %s depois de %d minutos", dono, int(limiteTrava.Minutes()))
		}
		switch {
		case !e.avisado:
			r.Log.Warnf("O gerenciador de pacotes está ocupado por %s; aguardando a liberação para continuar (até %d minutos, Ctrl+C cancela)...", dono, int(limiteTrava.Minutes()))
			e.avisado, e.lembrete = true, agora
		case agora.Sub(e.lembrete) >= lembreteTrava:
			r.Log.Infof("Ainda aguardando o gerenciador de pacotes, ocupado por %s (%d min)...", dono, int(agora.Sub(e.inicio).Minutes()))
			e.lembrete = agora
		}
		esperou = true
		if err := dormir(r.Ctx, intervaloTrava); err != nil {
			return esperou, err
		}
	}
}

// dormir espera d, ou até o cancelamento.
func dormir(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
