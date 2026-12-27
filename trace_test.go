package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

// listenerLento segura a primeira leitura de cada conexão, como um servidor longe em que só
// abrir a conexão segura já leva várias idas e voltas.
type listenerLento struct {
	net.Listener
	espera time.Duration
}

type conexaoLenta struct {
	net.Conn
	espera   time.Duration
	primeira sync.Once
}

func (l listenerLento) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &conexaoLenta{Conn: conn, espera: l.espera}, nil
}

func (c *conexaoLenta) Read(b []byte) (int, error) {
	c.primeira.Do(func() { time.Sleep(c.espera) })
	return c.Conn.Read(b)
}

// A janela mostrava 529 ms ao lado de um servidor que respondia em 134: a conta incluía abrir a
// conexão, que o Discord faz uma vez só e não a cada mensagem.
func TestDemoraNaoContaAbrirAConexao(t *testing.T) {
	const abrir, responder, corpo = 600 * time.Millisecond, 60 * time.Millisecond, 300 * time.Millisecond
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(responder)
		w.(http.Flusher).Flush()
		time.Sleep(corpo)
		w.Write([]byte("loc=US\n"))
	}))
	srv.Listener = listenerLento{srv.Listener, abrir}
	srv.StartTLS()
	defer srv.Close()

	started := time.Now()
	client := newExitClient(5 * time.Second)
	client.Transport.(*http.Transport).TLSClientConfig = srv.Client().Transport.(*http.Transport).TLSClientConfig
	defer client.CloseIdleConnections()
	body, latency, err := fetchTimed(client, srv.URL, srv.URL)
	if err != nil || body != "loc=US\n" {
		t.Fatalf("fetch = %q, %v", body, err)
	}
	if total := time.Since(started); total < abrir {
		t.Fatalf("o servidor de teste devia demorar para abrir, levou %v", total)
	}
	if latency < responder || latency >= corpo {
		t.Errorf("demora = %v, queria só até a resposta começar, perto de %v", latency, responder)
	}

	// Sem a segunda resposta ainda dá para dizer o país.
	if body, _, err := fetchTimed(client, srv.URL, "https://127.0.0.1:1/"); err != nil || body != "loc=US\n" {
		t.Errorf("sem a segunda resposta: %q, %v", body, err)
	}
}

// Resposta real do location-metadata em outubro de 2026.
func TestParseLocation(t *testing.T) {
	body := `{"consent_required":false,"country_code":"us","promotional_email_opt_in":{"required":true,"pre_checked":true}}`
	if got := parseLocation(body); got != "US" {
		t.Errorf("parseLocation = %q, queria US", got)
	}
	for _, broken := range []string{"", "<html>403</html>", `{"message":"404: Not Found","code":0}`} {
		if got := parseLocation(broken); got != "" {
			t.Errorf("parseLocation(%q) = %q, queria vazio", broken, got)
		}
	}
}

// Resposta real do gateway.discord.gg/cdn-cgi/trace, com o IP trocado por um de documentação.
func TestParseTrace(t *testing.T) {
	body := "fl=123f45\nh=gateway.discord.gg\nip=203.0.113.7\nts=1760400000.123\nvisit_scheme=https\n" +
		"uag=Go-http-client/1.1\ncolo=EWR\nsliver=none\nhttp=http/1.1\nloc=us\ntls=TLSv1.3\nsni=plaintext\nwarp=off\n"

	ip, country := parseTrace(body)
	if ip != "203.0.113.7" || country != "US" {
		t.Errorf("parseTrace = %q, %q, queria 203.0.113.7, US", ip, country)
	}

	if ip, country := parseTrace("<html>bloqueado</html>"); ip != "" || country != "" {
		t.Errorf("parseTrace(html) = %q, %q, queria vazio", ip, country)
	}
}

// Fala com o Discord de verdade, então só roda quando pedido: DGLB_REDE=1 go test -run AoVivo.
// Sem o túnel ligado, o país esperado é o da sua conexão normal.
func TestCheckExitAoVivo(t *testing.T) {
	if os.Getenv("DGLB_REDE") == "" {
		t.Skip("defina DGLB_REDE=1 para consultar o Discord")
	}
	exit, err := CheckExit(10 * time.Second)
	if err != nil {
		t.Fatalf("CheckExit: %v", err)
	}
	t.Logf("o Discord ve %s, ip %s, %d ms", exit.Country, exit.IP, exit.Latency.Milliseconds())
}
