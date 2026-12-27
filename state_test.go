package main

import (
	"testing"
	"time"
)

func TestRouteDecision(t *testing.T) {
	cases := []struct {
		name   string
		routed bool
		age    time.Duration
		want   routeAction
	}{
		{"primeiro handshake chegou", false, 2 * time.Second, addRoutes},
		{"ainda sem handshake", false, -1, keepRoutes},
		{"rodando normal", true, 90 * time.Second, keepRoutes},
		{"rekey atrasado mas dentro do prazo", true, handshakeStale - time.Second, keepRoutes},
		{"servidor caiu", true, handshakeStale, dropRoutes},
		{"servidor voltou", false, 5 * time.Second, addRoutes},
		{"continua fora", false, 10 * time.Minute, keepRoutes},
	}
	for _, c := range cases {
		if got := routeDecision(c.routed, c.age); got != c.want {
			t.Errorf("%s: routeDecision(%v, %v) = %v, queria %v", c.name, c.routed, c.age, got, c.want)
		}
	}
}

func TestSessionState(t *testing.T) {
	cases := []struct {
		name       string
		routed     bool
		age, since time.Duration
		want       string
	}{
		{"recem ligado", false, -1, 5 * time.Second, stateConnecting},
		{"nenhum handshake depois do prazo", false, -1, firstHandshakeWait, stateNoServer},
		{"com rotas", true, 30 * time.Second, 10 * time.Minute, stateOn},
		{"rotas tiradas por servidor fora", false, 5 * time.Minute, 20 * time.Minute, stateNoServer},
	}
	for _, c := range cases {
		if got := sessionState(c.routed, c.age, c.since); got != c.want {
			t.Errorf("%s: sessionState = %q, queria %q", c.name, got, c.want)
		}
	}
}

func TestHandshakeClock(t *testing.T) {
	agora := time.Now()
	var relogio handshakeClock
	passa := func(handshake uint64, quanto time.Duration) time.Duration {
		agora = agora.Add(quanto)
		return relogio.observe(handshake, agora)
	}

	if age := passa(0, 0); age >= 0 {
		t.Errorf("sem handshake: %v", age)
	}
	if age := passa(100, monitorInterval); age != 0 {
		t.Errorf("primeiro handshake: %v", age)
	}
	for range 45 {
		passa(100, monitorInterval)
	}
	// Uma noite suspenso, com o handshake de antes de dormir ainda no driver.
	if age := passa(100, 8*time.Hour); routeDecision(true, age) != keepRoutes {
		t.Errorf("voltando da suspensão, as rotas sairiam: %v", age)
	}
	// O relógio do Windows acertado para trás.
	if age := passa(100, -time.Hour); routeDecision(true, age) != keepRoutes {
		t.Errorf("com o relógio atrasado, as rotas sairiam: %v", age)
	}
	if age := passa(200, monitorInterval); age != 0 {
		t.Errorf("handshake novo: %v", age)
	}
	// Servidor fora do ar de verdade continua tirando as rotas no prazo.
	var age time.Duration
	for elapsed := time.Duration(0); elapsed < handshakeStale; elapsed += monitorInterval {
		age = passa(200, monitorInterval)
	}
	if routeDecision(true, age) != dropRoutes {
		t.Errorf("servidor mudo por %v e as rotas ficaram", age)
	}
}

// Na volta de uma suspensão de verdade, o driver passou uns segundos sem handshake nenhum para
// contar, e isso era lido como servidor que nunca respondeu: as rotas saíam na hora, e o
// Discord podia reconectar por fora antes de elas voltarem.
func TestHandshakeZeradoNaVolta(t *testing.T) {
	agora := time.Now()
	var relogio handshakeClock
	passa := func(handshake uint64, quanto time.Duration) time.Duration {
		agora = agora.Add(quanto)
		return relogio.observe(handshake, agora)
	}

	passa(0, 0)
	if passa(100, monitorInterval); relogio.back {
		t.Error("o primeiro handshake não é uma volta")
	}
	for _, quanto := range []time.Duration{5 * time.Minute, monitorInterval, monitorInterval} {
		if age := passa(0, quanto); routeDecision(true, age) != keepRoutes {
			t.Fatalf("as rotas sairiam na volta: %v", age)
		}
	}
	if age := passa(200, monitorInterval); age != 0 || !relogio.back {
		t.Errorf("handshake novo depois da volta: %v, rotas conferidas: %v", age, relogio.back)
	}
	if passa(200, monitorInterval); relogio.back {
		t.Error("as rotas seriam conferidas de novo a cada leitura")
	}

	// Se o servidor não responde mais depois da volta, o prazo de sempre continua valendo.
	var age time.Duration
	for elapsed := time.Duration(0); elapsed < handshakeStale; elapsed += monitorInterval {
		age = passa(0, monitorInterval)
	}
	if routeDecision(true, age) != dropRoutes {
		t.Errorf("servidor mudo por %v desde a volta e as rotas ficaram", age)
	}
}
