//go:build windows

package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func writeConf(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "wg.conf")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestValidateConfArquivoDoProton(t *testing.T) {
	summary, err := ValidateConf(writeConf(t, sampleConf))
	if err != nil {
		t.Fatalf("ValidateConf: %v", err)
	}
	if summary.Endpoint != "203.0.113.10:51820" || summary.Address != "10.2.0.2/32" {
		t.Errorf("ValidateConf = %+v", summary)
	}
}

func TestValidateConfRecusa(t *testing.T) {
	cases := map[string]struct {
		text string
		want string
	}{
		"sem peer": {
			strings.Split(sampleConf, "[Peer]")[0],
			"[Peer]",
		},
		"sem endpoint": {
			strings.Replace(sampleConf, "Endpoint = 203.0.113.10:51820\n", "", 1),
			"Endpoint",
		},
		"so ipv6": {
			strings.Replace(sampleConf, "Address = 10.2.0.2/32", "Address = fd00::2/128", 1),
			"IPv4",
		},
		"servidor dentro do discord": {
			strings.Replace(sampleConf, "203.0.113.10", "66.22.200.10", 1),
			"dentro da rede do Discord",
		},
		// Chave com um caractere a menos: o parser oficial repete o valor recusado no erro.
		"chave truncada": {
			strings.Replace(sampleConf, "BwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwc=", "BwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBw=", 1),
			"não é uma configuração WireGuard válida",
		},
		"preshared truncada": {
			strings.Replace(sampleConf, "[Peer]\n", "[Peer]\nPresharedKey = BwcHBwcHBwcHBwcHBwcHBwcHBwc=\n", 1),
			"<chave omitida>",
		},
	}

	for name, c := range cases {
		_, err := ValidateConf(writeConf(t, c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: ValidateConf = %v, queria erro falando de %q", name, err, c.want)
		}
		if err != nil && strings.Contains(err.Error(), "BwcHBwcH") {
			t.Errorf("%s: a mensagem de erro vazou a chave privada: %v", name, err)
		}
	}
}

func TestMTUPadraoPassaEmConexaoPPPoE(t *testing.T) {
	cfg, err := parseConf(sampleConf, "teste")
	if err != nil {
		t.Fatal(err)
	}
	applyDefaults(cfg)
	if cfg.Interface.MTU != 1280 || cfg.Peers[0].PersistentKeepalive != defaultKeepalive {
		t.Errorf("mtu %d, keepalive %d", cfg.Interface.MTU, cfg.Peers[0].PersistentKeepalive)
	}

	// Quem escreveu os valores no arquivo sabe o que quer.
	texto := strings.Replace(sampleConf, "[Peer]\n", "MTU = 1412\n\n[Peer]\nPersistentKeepalive = 15\n", 1)
	if cfg, err = parseConf(texto, "teste"); err != nil {
		t.Fatal(err)
	}
	applyDefaults(cfg)
	if cfg.Interface.MTU != 1412 || cfg.Peers[0].PersistentKeepalive != 15 {
		t.Errorf("valores do arquivo trocados: mtu %d, keepalive %d", cfg.Interface.MTU, cfg.Peers[0].PersistentKeepalive)
	}
}

// O arquivo montado a partir da conta do Proton precisa passar na mesma validação que o
// serviço aplica a qualquer .conf, senão o login daria certo e o Ativar falharia.
func TestArquivoDoProtonPassaNaValidacao(t *testing.T) {
	server := protonServer{Name: "US-FREE#57", EntryIP: "203.0.113.57", PublicKey: "CAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAg="}
	text := buildProtonConf(server, x25519FromEd25519(ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, 32))), time.Now().AddDate(1, 0, 0))

	cfg, err := parseConf(text, "gerado")
	if err != nil {
		t.Fatalf("parseConf recusou o arquivo gerado: %v", err)
	}
	if summary := summarize(cfg, text); summary.Server != "US-FREE#57" || summary.Endpoint != "203.0.113.57:51820" {
		t.Errorf("summarize = %+v", summary)
	}
}

func TestReadConfFileAceitaUTF16(t *testing.T) {
	little, big := []byte{0xff, 0xfe}, []byte{0xfe, 0xff}
	for _, unit := range utf16.Encode([]rune(sampleConf)) {
		little = binary.LittleEndian.AppendUint16(little, unit)
		big = binary.BigEndian.AppendUint16(big, unit)
	}
	for name, raw := range map[string][]byte{
		"UTF-8": []byte(sampleConf), "UTF-8 com marca": []byte("\ufeff" + sampleConf), "UTF-16": little, "UTF-16 invertido": big,
	} {
		path := filepath.Join(t.TempDir(), "vpn.conf")
		os.WriteFile(path, raw, 0o600)
		if text, err := readConfFile(path); err != nil || text != sampleConf {
			t.Errorf("%s: %q, %v", name, text, err)
		}
	}
	// Arquivo cortado no meio de um caractere não derruba nada.
	decodeText([]byte{0xff, 0xfe, 0x41})
}
