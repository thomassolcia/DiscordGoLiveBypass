package main

import (
	"encoding/json"
	"net/netip"
	"strings"
	"time"
)

// O Discord Phoenix é o cliente novo, escrito do zero, que substitui o antigo dentro da
// mesma pasta e com o mesmo nome de executável. Ele não escreve o renderer_js.log: o
// registro dele é um JSON por linha, em %LOCALAPPDATA%\<canal>\phoenix\logs\libdiscord.log.
//
// Ali a linha com o endereço do servidor de mídia só sai depois do primeiro pacote, tarde
// demais para pôr uma transmissão no túnel, porque o Discord decide o bloqueio na hora em que
// a conexão nasce. Então a ordem se inverte: descoberto o servidor da voz, as faixas de mídia
// inteiras vão para o túnel, menos ele, e ficam lá até a chamada acabar. Qualquer transmissão
// aberta nesse meio-tempo já nasce pelo IP de fora, sem depender do relógio. Quando a voz vai
// conectar de novo, as faixas saem antes, para ela continuar na conexão normal.
const (
	// {"message":"call_timeline","fields":{"phase":"join",...}}
	// {"message":"voice: call state","fields":{"context":"default","state":"identifying"}}
	phxVoiceStart rtcKind = iota + 100
	// {"message":"media transport: first packet from the server","fields":{"remote":"104.29.140.88:19299",...}}
	phxMedia
	// {"message":"voice: call state","fields":{"context":"default","state":"connected"}}
	phxVoiceConnected
	// {"message":"voice: call ended","fields":{"context":"default"}}
	phxCallEnd
	// As mesmas linhas de estado, com o contexto "stream".
	phxStreamStart
	phxStreamEnd
)

type phoenixLine struct {
	Message string `json:"message"`
	Fields  struct {
		Phase   string `json:"phase"`
		Context string `json:"context"`
		State   string `json:"state"`
		Remote  string `json:"remote"`
	} `json:"fields"`
}

// Os trechos que separam as linhas que interessam das milhares que não, antes de gastar um
// json.Unmarshal com cada uma.
var phoenixMarks = []string{`"voice: call `, `"call_timeline"`, `"media transport: first packet`, `"session start"`}

func parsePhoenixLine(line string) (rtcEvent, bool) {
	interesting := false
	for _, mark := range phoenixMarks {
		if strings.Contains(line, mark) {
			interesting = true
			break
		}
	}
	if !interesting {
		return rtcEvent{}, false
	}
	var l phoenixLine
	if json.Unmarshal([]byte(line), &l) != nil {
		return rtcEvent{}, false
	}

	stream := strings.HasPrefix(l.Fields.Context, "stream")
	switch l.Message {
	case "call_timeline":
		if l.Fields.Phase == "join" {
			return rtcEvent{Kind: phxVoiceStart}, true
		}
	case "session start":
		// O Discord abriu de novo: o que estava aberto antes acabou junto com ele.
		return rtcEvent{Kind: phxCallEnd}, true
	case "media transport: first packet from the server":
		if addr, ok := parseMediaAddr(l.Fields.Remote); ok {
			return rtcEvent{Kind: phxMedia, Addr: addr}, true
		}
	case "voice: call ended":
		if stream {
			return rtcEvent{Kind: phxStreamEnd, Stream: true}, true
		}
		return rtcEvent{Kind: phxCallEnd}, true
	case "voice: call state":
		switch l.Fields.State {
		case "awaiting_endpoint", "connecting", "identifying":
			if stream {
				return rtcEvent{Kind: phxStreamStart, Stream: true}, true
			}
			return rtcEvent{Kind: phxVoiceStart}, true
		case "connected":
			if !stream {
				return rtcEvent{Kind: phxVoiceConnected}, true
			}
		}
	}
	return rtcEvent{}, false
}

// Nomes das conexões do Phoenix nos mapas do splitter. O registro dele não dá um id que
// sirva para casar a linha de estado com a do endereço.
const (
	phoenixVoice  = "phoenix"
	phoenixStream = "phoenix-stream-"
)

type phoenixCall struct {
	source        string
	voicePending  bool
	streamPending time.Time
	inCall        bool
}

func (s *splitter) handlePhoenix(ev rtcEvent, now time.Time) {
	p := &s.phoenix
	if ev.Kind >= phxVoiceStart {
		p.source = ev.Source
	}
	switch ev.Kind {
	case phxVoiceStart:
		p.voicePending = true
	case phxVoiceConnected:
		// Voz que reconectou no mesmo servidor não repete o endereço.
		p.voicePending, p.inCall = false, true
	case phxMedia:
		if !routable(ev.Addr) {
			return
		}
		// Com a voz já de pé, conexão nova é transmissão, tenha sido anunciada ou não.
		if !p.voicePending && (p.inCall || !p.streamPending.IsZero()) {
			s.streams[phoenixStream+ev.Addr.String()] = ev.Addr
			p.streamPending = time.Time{}
			return
		}
		s.voice[phoenixVoice] = ev.Addr
		p.voicePending, p.inCall = false, true
	case phxStreamStart:
		p.streamPending = now
	case phxStreamEnd:
		s.dropPhoenixStreams()
	case phxCallEnd:
		s.endPhoenixCall()
	}
}

func (s *splitter) endPhoenixCall() {
	s.dropPhoenixStreams()
	delete(s.voice, phoenixVoice)
	s.phoenix = phoenixCall{}
}

func (s *splitter) dropPhoenixStreams() {
	s.phoenix.streamPending = time.Time{}
	for _, conns := range []map[string]netip.Addr{s.streams, s.voice} {
		for id := range conns {
			if strings.HasPrefix(id, phoenixStream) {
				delete(conns, id)
			}
		}
	}
}

// phoenixMedia diz se as faixas de mídia ficam no túnel por causa de uma chamada no Phoenix.
// Sem saber qual é o servidor da voz não dá: ela iria junto.
func (s *splitter) phoenixMedia() bool {
	_, known := s.voice[phoenixVoice]
	return s.phoenix.inCall && !s.phoenix.voicePending && known
}

func (s *splitter) voiceAddrs() []netip.Addr {
	var voice []netip.Addr
	for _, addr := range s.voice {
		voice = append(voice, addr)
	}
	return voice
}
