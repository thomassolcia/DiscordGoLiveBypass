package main

import "time"

// Estados do túnel, os mesmos textos que a janela recebe do serviço.
const (
	stateOff        = "desligado"
	stateConnecting = "conectando"
	stateOn         = "ligado"
	stateNoServer   = "sem_resposta"
	stateFailed     = "erro"
)

const (
	// Com keepalive de 25 s, o WireGuard refaz o handshake a cada dois minutos enquanto o
	// servidor responde. Três minutos sem handshake novo é servidor fora do ar, não atraso.
	handshakeStale = 3 * time.Minute
	// Quanto o túnel espera o primeiro handshake antes de dizer que o servidor não respondeu.
	firstHandshakeWait = 30 * time.Second
	monitorInterval    = 2 * time.Second
)

type routeAction int

const (
	keepRoutes routeAction = iota
	addRoutes
	dropRoutes
)

// handshakeClock mede há quanto tempo o servidor não renova o handshake, contando só o tempo
// com o computador acordado. Pela hora do último handshake, voltar de uma suspensão de mais de
// três minutos parecia servidor fora do ar: as rotas saíam, o Discord reconectava direto e
// ficava fora do túnel mesmo depois de elas voltarem. Acertar o relógio tinha o mesmo efeito.
type handshakeClock struct {
	last uint64
	seen time.Time
	age  time.Duration
}

// observe recebe o carimbo do último handshake, zero enquanto não houve nenhum.
func (c *handshakeClock) observe(handshake uint64, now time.Time) time.Duration {
	switch {
	case handshake == 0:
		c.age = -1
	case handshake != c.last:
		c.age = 0
	default:
		c.age += min(max(now.Sub(c.seen), 0), 2*monitorInterval)
	}
	c.last, c.seen = handshake, now
	return c.age
}

// handshakeAge negativo quer dizer que nunca houve handshake.
func healthy(handshakeAge time.Duration) bool {
	return handshakeAge >= 0 && handshakeAge < handshakeStale
}

func routeDecision(routed bool, handshakeAge time.Duration) routeAction {
	switch ok := healthy(handshakeAge); {
	case ok && !routed:
		return addRoutes
	case !ok && routed:
		return dropRoutes
	}
	return keepRoutes
}

func sessionState(routed bool, handshakeAge, sinceStart time.Duration) string {
	switch {
	case routed:
		return stateOn
	case handshakeAge < 0 && sinceStart < firstHandshakeWait:
		return stateConnecting
	}
	return stateNoServer
}
