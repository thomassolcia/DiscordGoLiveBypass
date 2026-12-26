package main

import (
	"net/netip"
	"testing"
	"time"
)

// Linhas de verdade do libdiscord.log do Phoenix no Canary, de dezembro de 2026, na ordem em
// que saíram em três chamadas. Os ids foram trocados. As de contexto "stream" seguem o texto
// que existe no executável, mas nenhuma transmissão tinha sido registrada quando isto foi
// escrito: por isso o splitter não depende delas.
const (
	phxEntrando      = `{"v":1,"timestamp":"2026-12-25T23:56:14.452Z","level":"INFO","target":"voice_session::call_timeline","message":"call_timeline","fields":{"phase":"join","call_id":1,"channel_id":"100000000000000001","private":false},"feature":"voice","thread":"libdiscord"}`
	phxIdentificando = `{"v":1,"timestamp":"2026-12-25T23:56:14.917Z","level":"INFO","target":"libdiscord::ops::voice","message":"voice: call state","fields":{"context":"default","state":"identifying"},"spans":[{"name":"client","fields":{"account":1}}],"account":1,"feature":"voice","thread":"libdiscord"}`
	phxPrimeiro      = `{"v":1,"timestamp":"2026-12-25T23:56:15.094Z","level":"INFO","target":"media_engine::transport::lifecycle","message":"media transport: first packet from the server","fields":{"connection":1,"ssrc":352212269,"remote":"104.29.140.88:19299","elapsed_ms":18}}`
	phxConectado     = `{"v":1,"timestamp":"2026-12-25T23:56:15.255Z","level":"INFO","target":"libdiscord::ops::voice","message":"voice: call state","fields":{"context":"default","state":"connected"},"spans":[{"name":"client","fields":{"account":1}}],"account":1,"feature":"voice","thread":"libdiscord"}`
	phxFim           = `{"v":1,"timestamp":"2026-12-26T01:39:38.268Z","level":"INFO","target":"libdiscord::ops::voice","message":"voice: call ended","fields":{"context":"default"},"feature":"voice","thread":"libdiscord"}`
	phxAbriu         = `{"v":1,"timestamp":"2026-12-26T01:40:17.065Z","level":"INFO","target":"discord_desktop::logging","message":"session start","fields":{"pid":56664,"version":"0.1.0"}}`

	phxStreamConectando = `{"v":1,"timestamp":"2026-12-26T00:10:00.000Z","level":"INFO","target":"libdiscord::ops::voice","message":"voice: call state","fields":{"context":"stream","state":"identifying"},"thread":"libdiscord"}`
	phxStreamPrimeiro   = `{"v":1,"timestamp":"2026-12-26T00:10:00.200Z","level":"INFO","target":"media_engine::transport::lifecycle","message":"media transport: first packet from the server","fields":{"connection":2,"ssrc":9001,"remote":"104.29.152.78:19309","elapsed_ms":130}}`
	phxStreamFim        = `{"v":1,"timestamp":"2026-12-26T00:20:00.000Z","level":"INFO","target":"libdiscord::ops::voice","message":"voice: call ended","fields":{"context":"stream"},"thread":"libdiscord"}`
)

var vozPhoenix = netip.MustParseAddr("104.29.140.88")

func alimentarPhoenix(t *testing.T, s *splitter, agora time.Time, linhas ...string) {
	t.Helper()
	for _, linha := range linhas {
		ev, ok := parseLogLine(linha)
		if !ok {
			t.Fatalf("linha nao reconhecida: %s", linha)
		}
		s.handle(ev, agora)
	}
}

func TestParsePhoenixLine(t *testing.T) {
	for name, caso := range map[string]struct {
		linha string
		quer  rtcEvent
	}{
		"entrando na chamada": {phxEntrando, rtcEvent{Kind: phxVoiceStart}},
		"voz conectando":      {phxIdentificando, rtcEvent{Kind: phxVoiceStart}},
		"servidor de mídia":   {phxPrimeiro, rtcEvent{Kind: phxMedia, Addr: vozPhoenix}},
		"voz de pé":           {phxConectado, rtcEvent{Kind: phxVoiceConnected}},
		"fim da chamada":      {phxFim, rtcEvent{Kind: phxCallEnd}},
		"discord reaberto":    {phxAbriu, rtcEvent{Kind: phxCallEnd}},
		"stream conectando":   {phxStreamConectando, rtcEvent{Kind: phxStreamStart, Stream: true}},
		"fim da stream":       {phxStreamFim, rtcEvent{Kind: phxStreamEnd, Stream: true}},
	} {
		if ev, ok := parseLogLine(caso.linha); !ok || ev != caso.quer {
			t.Errorf("%s: %+v, %v; queria %+v", name, ev, ok, caso.quer)
		}
	}

	for _, linha := range []string{
		// Repetição do diagnóstico de bordo, com o texto original no meio de outro.
		`{"v":1,"level":"INFO","target":"media_engine::transport::lifecycle","message":"[flight#1] media transport: first packet from the server connection=1 remote=104.29.140.88:19299","fields":{"flight":1}}`,
		// Traz a porta externa da pessoa e não diz nada além do que a do primeiro pacote já disse.
		`{"v":1,"level":"INFO","target":"media_engine::transport::lifecycle","message":"media transport: IP discovery done","fields":{"connection":1,"family":"v4","external_port":1,"server":"104.29.140.88:19299"}}`,
		`{"v":1,"message":"voice: call state","fields":{"context":"default","state":"selecting_protocol"}}`,
		`{"v":1,"message":"media transport: first packet from the server","fields":{"remote":"lixo"}}`,
		`{"v":1,"message":"voice: call state"`,
		`{}`,
	} {
		if ev, ok := parseLogLine(linha); ok {
			t.Errorf("parseLogLine(%s) = %+v, queria nada", linha, ev)
		}
	}
}

// A voz nasce e continua fora do túnel, e o resto dos servidores de mídia entra assim que o
// dela é conhecido, antes de qualquer transmissão existir.
func TestPhoenixChamadaPreparaOTunelParaATransmissao(t *testing.T) {
	s := newSplitter()
	agora := time.Now()
	alimentarPhoenix(t, s, agora, phxEntrando, phxIdentificando)
	if rotas := s.routes(); len(rotas) != 0 {
		t.Fatalf("com a voz conectando, rotas = %v, queria nenhuma", rotas)
	}

	alimentarPhoenix(t, s, agora, phxPrimeiro, phxConectado)
	rotas := s.routes()
	if covered(rotas, vozPhoenix) {
		t.Error("a voz entrou no tunel")
	}
	if !covered(rotas, servidorStream) || !covered(rotas, netip.MustParseAddr("66.22.200.10")) {
		t.Errorf("rotas = %v, queria os outros servidores de midia no tunel", rotas)
	}
	if n := len(s.streamAddrs()); n != 0 {
		t.Errorf("%d transmissoes contadas sem nenhuma aberta", n)
	}

	alimentarPhoenix(t, s, agora, phxFim)
	if rotas := s.routes(); len(rotas) != 0 {
		t.Errorf("depois da chamada, rotas = %v, queria nenhuma", rotas)
	}
}

// Com ou sem a linha de estado da transmissão, o endereço dela já estava no túnel e passa a
// aparecer na contagem.
func TestPhoenixTransmissaoContada(t *testing.T) {
	for name, linhas := range map[string][]string{
		"anunciada":  {phxStreamConectando, phxStreamPrimeiro},
		"sem aviso":  {phxStreamPrimeiro},
		"voz também": {phxStreamConectando, phxConectado, phxStreamPrimeiro},
	} {
		s := newSplitter()
		agora := time.Now()
		alimentarPhoenix(t, s, agora, phxEntrando, phxIdentificando, phxPrimeiro, phxConectado)
		alimentarPhoenix(t, s, agora, linhas...)
		if abertas := s.streamAddrs(); len(abertas) != 1 || abertas[0] != servidorStream {
			t.Errorf("%s: transmissoes = %v", name, abertas)
		}
		if covered(s.routes(), vozPhoenix) || !covered(s.routes(), servidorStream) {
			t.Errorf("%s: rotas = %v", name, s.routes())
		}
		alimentarPhoenix(t, s, agora, phxStreamFim)
		if n := len(s.streamAddrs()); n != 0 {
			t.Errorf("%s: %d transmissoes depois do fim", name, n)
		}
	}
}

// Trocar de canal: as faixas saem antes de a voz nova conectar, senão ela nasceria pela VPN.
func TestPhoenixTrocaDeCanalTiraAsFaixasAntesDaVoz(t *testing.T) {
	s := newSplitter()
	agora := time.Now()
	alimentarPhoenix(t, s, agora, phxEntrando, phxIdentificando, phxPrimeiro, phxConectado, phxEntrando)
	if rotas := s.routes(); len(rotas) != 0 {
		t.Fatalf("rotas = %v com a voz trocando de canal", rotas)
	}
	outro := `{"message":"media transport: first packet from the server","fields":{"connection":1,"remote":"104.29.154.154:19310"}}`
	alimentarPhoenix(t, s, agora, phxIdentificando, outro, phxConectado)
	if covered(s.routes(), netip.MustParseAddr("104.29.154.154")) || !covered(s.routes(), vozPhoenix) {
		t.Errorf("rotas = %v, queria so o servidor novo da voz de fora", s.routes())
	}
}

// Voz que caiu e voltou no mesmo servidor não repete a linha do endereço.
func TestPhoenixReconexaoNoMesmoServidor(t *testing.T) {
	s := newSplitter()
	agora := time.Now()
	alimentarPhoenix(t, s, agora, phxEntrando, phxPrimeiro, phxConectado, phxIdentificando, phxConectado)
	if covered(s.routes(), vozPhoenix) || !covered(s.routes(), servidorStream) {
		t.Errorf("rotas = %v depois de a voz reconectar", s.routes())
	}
}

// O serviço que começa a ler no meio da chamada não sabe qual é o servidor da voz, e sem
// saber não pode pôr as faixas no túnel por conta própria.
func TestPhoenixServicoQueChegouNoMeioDaChamada(t *testing.T) {
	s := newSplitter()
	agora := time.Now()
	alimentarPhoenix(t, s, agora, phxConectado)
	if rotas := s.routes(); len(rotas) != 0 {
		t.Fatalf("rotas = %v sem conhecer o servidor da voz", rotas)
	}

	// A transmissão anunciada ainda entra, pelo mesmo prazo do cliente antigo.
	alimentarPhoenix(t, s, agora, phxStreamConectando)
	if !covered(s.routes(), servidorStream) {
		t.Error("transmissao anunciada ficou fora do tunel")
	}
	if !s.expire(agora.Add(streamPendingTimeout)) || len(s.routes()) != 0 {
		t.Errorf("rotas = %v depois do prazo", s.routes())
	}
}
