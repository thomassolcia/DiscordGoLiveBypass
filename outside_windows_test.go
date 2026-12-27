//go:build windows

package main

import (
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
)

func TestDiscordOutside(t *testing.T) {
	ip := netip.MustParseAddr
	gateway, api, cdn := ip("162.159.136.234"), ip("162.159.128.233"), ip("162.159.129.233")
	casa, tunel := ip("192.168.0.10"), ip("10.2.0.2")
	control := []netip.Prefix{hostRoute(gateway), hostRoute(api)}
	owners := map[uint32]string{1: "Discord", 2: "Discord Canary"}

	for name, c := range map[string]struct {
		conns []tcpConn
		want  string
	}{
		"tudo pelo túnel":                    {[]tcpConn{{1, tunel, gateway}, {1, tunel, api}}, ""},
		"gateway de antes do túnel":          {[]tcpConn{{1, casa, gateway}, {1, tunel, api}}, "Discord"},
		"só um dos dois abertos":             {[]tcpConn{{1, tunel, gateway}, {2, casa, gateway}}, "Discord Canary"},
		"os dois, cada um uma vez":           {[]tcpConn{{2, casa, gateway}, {1, casa, gateway}, {1, casa, api}}, "Discord,Discord Canary"},
		"imagens saem direto mesmo":          {[]tcpConn{{1, tunel, gateway}, {1, casa, cdn}}, ""},
		"navegador aberto no site":           {[]tcpConn{{99, casa, gateway}}, ""},
		"Discord aberto e ainda sem conexão": {nil, ""},
	} {
		if got := strings.Join(discordOutside(c.conns, owners, control, []netip.Addr{tunel}), ","); got != c.want {
			t.Errorf("%s: %q, queria %q", name, got, c.want)
		}
	}
}

// A tabela do Windows, com uma conexão que este teste abriu.
func TestTCPConnections(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conn, err := net.Dial("tcp4", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	casa := netip.MustParseAddr("127.0.0.1")
	for _, c := range tcpConnections() {
		if c == (tcpConn{uint32(os.Getpid()), casa, casa}) {
			return
		}
	}
	t.Error("a conexão aberta pelo teste não apareceu na tabela")
}

func TestParseTCPTableCortada(t *testing.T) {
	for _, table := range [][]byte{nil, {9}, {9, 0, 0, 0}, append([]byte{9, 0, 0, 0}, make([]byte, 30)...)} {
		if conns := parseTCPTable(table, 5); len(conns) != 0 {
			t.Errorf("%d bytes: %v", len(table), conns)
		}
	}
}
