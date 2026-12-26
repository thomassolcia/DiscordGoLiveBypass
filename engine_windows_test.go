//go:build windows

package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestWorkingMode(t *testing.T) {
	for _, c := range []struct {
		pedido string
		log    bool
		quer   string
	}{
		{modeStream, true, modeStream},
		{modeStream, false, modeFull},
		{modeFull, true, modeFull},
		{modeFull, false, modeFull},
	} {
		if got := workingMode(c.pedido, c.log); got != c.quer {
			t.Errorf("workingMode(%s, %v) = %s, queria %s", c.pedido, c.log, got, c.quer)
		}
	}
}

func TestNoServerMessageDizQuandoVenceu(t *testing.T) {
	agora := time.Date(2027, 12, 28, 10, 0, 0, 0, time.Local)
	if msg := noServerMessage("# Valido ate 26/12/2027\n", agora); !strings.Contains(msg, "venceu em 26/12/2027") {
		t.Errorf("arquivo vencido: %s", msg)
	}
	for _, conf := range []string{"# Valido ate 28/12/2027\n", sampleConf} {
		if msg := noServerMessage(conf, agora); !strings.Contains(msg, "não está respondendo") {
			t.Errorf("arquivo em dia: %s", msg)
		}
	}
}

func TestUnlessCancelled(t *testing.T) {
	falhou := errors.New("DNS fora do ar")
	if err := unlessCancelled(context.Background(), func() error { return falhou }); !errors.Is(err, falhou) {
		t.Errorf("erro de fn = %v", err)
	}
	if err := unlessCancelled(context.Background(), func() error { return nil }); err != nil {
		t.Errorf("sem erro = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	solta := make(chan struct{})
	defer close(solta)
	if err := unlessCancelled(ctx, func() error { <-solta; return nil }); !errors.Is(err, context.Canceled) {
		t.Errorf("com o túnel desligado = %v", err)
	}
}

// Os registros do Discord são arquivos da pessoa, e outro programa pode segurar uma leitura
// deles. O serviço ficava sem conseguir desligar o túnel, e a remoção dizia que tinha dado certo.
func TestDesligarNaoEsperaORegistro(t *testing.T) {
	for _, noPassado := range []bool{true, false} {
		preso := &fontePresa{noPassado: noPassado, entrou: make(chan struct{}), solta: make(chan struct{})}
		defer close(preso.solta)
		w := vigia(preso)
		e := NewEngine()
		e.start("isto não é um arquivo da VPN", modeStream, w)
		select {
		case <-preso.entrou:
		case <-time.After(3 * time.Second):
			t.Fatalf("o registro nem começou a ser lido (no que já estava escrito: %v)", noPassado)
		}

		parou := make(chan struct{})
		go func() { w.state(); e.Stop(); close(parou) }()
		select {
		case <-parou:
		case <-time.After(3 * time.Second):
			t.Fatalf("desligar ficou esperando a leitura do registro (no que já estava escrito: %v)", noPassado)
		}
	}
}

type fontePresa struct {
	fonteFalsa
	noPassado     bool
	entrou, solta chan struct{}
}

func (f *fontePresa) past(time.Time, func(string)) {
	if f.noPassado {
		close(f.entrou)
		<-f.solta
	}
}

func (f *fontePresa) poll(time.Time, func(string)) {
	if !f.noPassado {
		close(f.entrou)
		<-f.solta
	}
}
