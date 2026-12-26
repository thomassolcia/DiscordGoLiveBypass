//go:build windows

package main

import (
	"context"
	"errors"
	"testing"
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
