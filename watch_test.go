package main

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fonteFalsa struct {
	passado []string
	linhas  []string
	fechada bool
	sumida  bool
	negada  bool
	exe     string
}

func (f *fonteFalsa) program() string { return f.exe }

// vigia monta um acompanhamento em que todo Discord está aberto, a menos que o teste diga.
func vigia(sources ...lineSource) *mediaWatch {
	w := newMediaWatch(sources)
	w.running = func(string) bool { return true }
	return w
}

func (f *fonteFalsa) poll(now time.Time, line func(string)) {
	for _, l := range f.linhas {
		line(l)
	}
	f.linhas = nil
}

func (f *fonteFalsa) close() { f.fechada = true }

func (f *fonteFalsa) past(now time.Time, line func(string)) {
	for _, l := range f.passado {
		line(l)
	}
}

func (f *fonteFalsa) readable() error {
	switch {
	case f.sumida:
		return os.ErrNotExist
	case f.negada:
		return os.ErrPermission
	}
	return nil
}

func avisou(w *mediaWatch) bool {
	select {
	case <-w.changed:
		return true
	default:
		return false
	}
}

func TestLineBufferJuntaPedacos(t *testing.T) {
	var b lineBuffer
	var linhas []string
	junta := func(l string) { linhas = append(linhas, l) }
	b.feed([]byte("um\r\ndo"), junta)
	b.feed([]byte("is\ntr"), junta)
	b.feed([]byte("es\n"), junta)
	if strings.Join(linhas, "|") != "um|dois|tres" {
		t.Errorf("linhas = %q", linhas)
	}

	b.feed([]byte(strings.Repeat("x", maxLogLine+1)), junta)
	if len(b.partial) != 0 {
		t.Errorf("guardou %d bytes de uma linha sem fim", len(b.partial))
	}
}

// Do log até as rotas, passando pelo aviso que acorda o motor.
func TestMediaWatchDoLogAteAsRotas(t *testing.T) {
	fonte := &fonteFalsa{linhas: []string{linhaVozConectando, linhaVozCriando, linhaVozConectado}}
	w := vigia(fonte)
	agora := time.Now()

	w.step(agora)
	if avisou(w) {
		t.Error("so a voz conectando avisou mudanca de rota")
	}

	fonte.linhas = []string{linhaInicio, linhaConectando}
	w.step(agora)
	if !avisou(w) {
		t.Fatal("o anuncio da transmissao nao avisou o motor")
	}
	rotas, abertas := w.state()
	if !covered(rotas, servidorStream) || covered(rotas, servidorVoz) || abertas != 0 {
		t.Errorf("esperando o socket: rotas = %v, abertas = %d", rotas, abertas)
	}

	fonte.linhas = []string{linhaCriando, linhaConectado}
	w.step(agora)
	rotas, abertas = w.state()
	if !avisou(w) || len(rotas) != 1 || rotas[0] != netip.MustParsePrefix("104.29.152.78/32") || abertas != 1 {
		t.Errorf("transmissao aberta: rotas = %v, abertas = %d", rotas, abertas)
	}

	fonte.linhas = []string{linhaFim}
	w.step(agora)
	if rotas, abertas = w.state(); !avisou(w) || len(rotas) != 0 || abertas != 0 {
		t.Errorf("depois do fim: rotas = %v, abertas = %d", rotas, abertas)
	}
}

func TestMediaWatchDesisteSozinho(t *testing.T) {
	fonte := &fonteFalsa{linhas: []string{linhaInicio}}
	w := vigia(fonte)
	agora := time.Now()
	w.step(agora)
	avisou(w)

	w.step(agora.Add(streamPendingTimeout + time.Second))
	if !avisou(w) {
		t.Fatal("o fim da espera nao avisou o motor")
	}
	if rotas, _ := w.state(); len(rotas) != 0 {
		t.Errorf("rotas = %v depois do prazo", rotas)
	}
}

func TestMediaWatchSemLogNaoSabeSeparar(t *testing.T) {
	if newMediaWatch(nil).available() {
		t.Error("sem log nenhum, available devia ser falso")
	}

	// Caminho na lista sem arquivo no disco é o mesmo que não ter log.
	fonte := &fonteFalsa{sumida: true}
	w := vigia(fonte)
	if w.available() {
		t.Error("com o log inexistente, available devia ser falso")
	}
	fonte.sumida = false
	if !w.available() {
		t.Error("com o log no disco, available devia ser verdadeiro")
	}
}

// Reiniciar o Discord pela janela encerra o processo, e o registro dele termina sem dizer que
// a transmissão acabou. O contador ficava em 1 e a rota sobrava até o túnel desligar.
func TestMediaWatchEsqueceODiscordFechado(t *testing.T) {
	ptb := &fonteFalsa{exe: "DiscordPTB.exe", linhas: []string{linhaVozConectando, linhaVozCriando, linhaInicio, linhaConectando, linhaCriando, linhaConectado}}
	outra := strings.NewReplacer(idStream, "42", "104.29.152.78", "104.29.152.99")
	canary := &fonteFalsa{exe: "DiscordCanary.exe", linhas: []string{outra.Replace(linhaConectando), outra.Replace(linhaCriando), outra.Replace(linhaConectado)}}
	w := vigia(ptb, canary)
	aberto := map[string]bool{"DiscordPTB.exe": true, "DiscordCanary.exe": true}
	w.running = func(program string) bool { return aberto[program] }
	agora := time.Now()

	w.step(agora)
	if _, abertas := w.state(); abertas != 2 {
		t.Fatalf("abertas = %d", abertas)
	}
	avisou(w)

	aberto["DiscordPTB.exe"] = false
	w.step(agora.Add(programCheckInterval))
	rotas, abertas := w.state()
	if !avisou(w) || abertas != 1 || covered(rotas, servidorStream) || !covered(rotas, netip.MustParseAddr("104.29.152.99")) {
		t.Errorf("com o PTB fechado: rotas = %v, abertas = %d", rotas, abertas)
	}
}

func TestChannelOfLog(t *testing.T) {
	for path, want := range map[string]string{
		`C:\Users\a\AppData\Roaming\discord\logs\renderer_js.log`:            "Discord.exe",
		`C:\Users\a\AppData\Roaming\discordptb\logs\renderer_js.log`:         "DiscordPTB.exe",
		`C:\Users\a\AppData\Local\DiscordCanary\phoenix\logs\libdiscord.log`: "DiscordCanary.exe",
		`C:\Users\a\AppData\Roaming\outro\logs\renderer_js.log`:              "",
	} {
		if got := channelOfLog(filepath.FromSlash(strings.ReplaceAll(path, `\`, "/"))).Binary; got != want {
			t.Errorf("%s: %q, queria %q", path, got, want)
		}
	}
}

// Quem passou para o Phoenix ainda tem o registro antigo no disco. Com o novo negado, o serviço
// ficava no modo transmissão lendo só o velho, e nenhuma transmissão entrava no túnel.
func TestRegistroNegadoNaoContaComoDisponivel(t *testing.T) {
	antigo, novo := &fonteFalsa{}, &fonteFalsa{negada: true}
	if vigia(antigo, novo).available() {
		t.Error("com um registro que não abre, o serviço achou que via as transmissões")
	}
	novo.negada = false
	if !vigia(antigo, novo, &fonteFalsa{sumida: true}).available() {
		t.Error("dois registros abrindo e um que não existe deviam bastar")
	}
}

// Túnel ligado no meio de uma chamada: a voz e a transmissão já abertas ficam onde estão, e só
// a próxima transmissão entra.
func TestLigarNoMeioDaChamada(t *testing.T) {
	jaAberta, nova := netip.MustParseAddr("104.29.152.78"), netip.MustParseAddr("104.29.152.99")
	noTunel := func(w *mediaWatch, addr netip.Addr) bool {
		routes, _ := w.state()
		for _, prefix := range routes {
			if prefix.Contains(addr) {
				return true
			}
		}
		return false
	}
	agora := time.Now()

	phoenix := &fonteFalsa{passado: []string{phxEntrando, phxIdentificando, phxPrimeiro, phxConectado, phxStreamConectando, phxStreamPrimeiro}}
	w := vigia(phoenix)
	w.catchUp(agora)
	if _, streams := w.state(); streams != 0 || noTunel(w, vozPhoenix) || noTunel(w, jaAberta) {
		t.Errorf("a voz ou a transmissão de antes foi parar no túnel (%d transmissões)", streams)
	}
	if !noTunel(w, nova) {
		t.Error("a próxima transmissão nasceria fora do túnel")
	}
	phoenix.linhas = []string{phxStreamFim, phxStreamConectando, strings.ReplaceAll(phxStreamPrimeiro, "104.29.152.78", "104.29.152.99")}
	w.step(agora)
	if _, streams := w.state(); streams != 1 || !noTunel(w, nova) || !noTunel(w, jaAberta) || noTunel(w, vozPhoenix) {
		t.Errorf("transmissão nova depois da antiga: %d transmissões", streams)
	}

	acabou := vigia(&fonteFalsa{passado: []string{phxEntrando, phxIdentificando, phxPrimeiro, phxConectado, phxFim}})
	acabou.catchUp(agora)
	if routes, _ := acabou.state(); len(routes) != 0 {
		t.Errorf("chamada que já tinha acabado deixou %v no túnel", routes)
	}

	antigo := vigia(&fonteFalsa{passado: []string{linhaConectando, linhaCriando, linhaConectado}})
	antigo.catchUp(agora)
	if routes, streams := antigo.state(); streams != 0 || len(routes) != 0 {
		t.Errorf("cliente antigo: %d transmissões, rotas %v", streams, routes)
	}
}
