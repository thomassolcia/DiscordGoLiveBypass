package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/ProtonMail/go-srp"
)

// O módulo dos testes do próprio go-srp, assinado pelo Proton.
const moduloSRP = `-----BEGIN PGP SIGNED MESSAGE-----
Hash: SHA256

W2z5HBi8RvsfYzZTS7qBaUxxPhsfHJFZpu3Kd6s1JafNrCCH9rfvPLrfuqocxWPgWDH2R8neK7PkNvjxto9TStuY5z7jAzWRvFWN9cQhAKkdWgy0JY6ywVn22+HFpF4cYesHrqFIKUPDMSSIlWjBVmEJZ/MusD44ZT29xcPrOqeZvwtCffKtGAIjLYPZIEbZKnDM1Dm3q2K/xS5h+xdhjnndhsrkwm9U9oyA2wxzSXFL+pdfj2fOdRwuR5nW0J2NFrq3kJjkRmpO/Genq1UW+TEknIWAb6VzJJJA244K/H8cnSx2+nSNZO3bbo6Ys228ruV9A8m6DhxmS+bihN3ttQ==
-----BEGIN PGP SIGNATURE-----
Version: ProtonMail
Comment: https://protonmail.com

wl4EARYIABAFAlwB1j0JEDUFhcTpUY8mAAD8CgEAnsFnF4cF0uSHKkXa1GIa
GO86yMV4zDZEZcDSJo0fgr8A/AlupGN9EdHlsrZLmTA1vhIx+rOgxdEff28N
kvNM7qIK
=q6vu
-----END PGP SIGNATURE-----`

const senhaDeTeste = "senha de teste"

// contaFalsa é o lado do Proton no login: confere a prova da senha de verdade, com a mesma
// biblioteca. duasEtapas diz onde a conta pede o código: "auth", junto da senha, ou "depois",
// quando só o escopo da sessão conta.
func contaFalsa(t *testing.T, duasEtapas, codigoCerto string) *protonFalso {
	t.Helper()
	sal := []byte("dezbytes12")
	auth, err := srp.NewAuthForVerifier([]byte(senhaDeTeste), moduloSRP, sal)
	if err != nil {
		t.Fatal(err)
	}
	verificador, err := auth.GenerateVerifier(2048)
	if err != nil {
		t.Fatal(err)
	}
	var servidor *srp.Server
	codigoErrado := map[string]any{"Code": protonCodeWrongPass, "Error": "Incorrect login credentials"}
	return novoProtonFalso(t, func(r *http.Request, _ string) any {
		var pedido map[string]string
		json.NewDecoder(r.Body).Decode(&pedido)
		switch r.Method + " " + r.URL.Path {
		case "POST /auth/info":
			if servidor, err = srp.NewServerFromSigned(moduloSRP, verificador, 2048); err != nil {
				t.Error(err)
			}
			desafio, err := servidor.GenerateChallenge()
			if err != nil {
				t.Error(err)
			}
			ligado := 0
			if duasEtapas == "auth" {
				ligado = 1
			}
			return map[string]any{"Code": protonCodeOK, "Version": 4, "Modulus": moduloSRP, "SRPSession": "s",
				"ServerEphemeral": base64.StdEncoding.EncodeToString(desafio), "Salt": base64.StdEncoding.EncodeToString(sal),
				"2FA": map[string]int{"Enabled": ligado, "TOTP": ligado}}
		case "POST /auth":
			efemero, _ := base64.StdEncoding.DecodeString(pedido["ClientEphemeral"])
			prova, _ := base64.StdEncoding.DecodeString(pedido["ClientProof"])
			resposta, err := servidor.VerifyProofs(efemero, prova)
			if err != nil || duasEtapas == "auth" && pedido["TwoFactorCode"] != codigoCerto {
				return codigoErrado
			}
			escopos := []string{"vpn"}
			if duasEtapas == "depois" {
				escopos = []string{"twofactor"}
			}
			return map[string]any{"Code": protonCodeOK, "UID": "uid", "AccessToken": "token", "Scopes": escopos,
				"ServerProof": base64.StdEncoding.EncodeToString(resposta)}
		case "POST /auth/2fa":
			if pedido["TwoFactorCode"] != codigoCerto {
				return codigoErrado
			}
			return map[string]any{"Code": protonCodeOK, "Scopes": []string{"vpn"}}
		}
		return map[string]any{"Code": protonCodeOK}
	})
}

func TestLoginCompleto(t *testing.T) {
	for name, c := range map[string]struct {
		duasEtapas, senha, codigo string
		want                      error
		encerra                   bool
	}{
		"conta simples":             {"", senhaDeTeste, "", nil, false},
		"senha errada":              {"", "outra", "", errProtonWrongPass, false},
		"falta o código":            {"auth", senhaDeTeste, "", errProtonTwoFactor, false},
		"código certo":              {"auth", senhaDeTeste, "123 456", nil, false},
		"código errado":             {"auth", senhaDeTeste, "999999", errProtonWrongCode, false},
		"código só depois, e falta": {"depois", senhaDeTeste, "", errProtonTwoFactor, true},
		"código só depois, certo":   {"depois", senhaDeTeste, "123456", nil, false},
		"código só depois, errado":  {"depois", senhaDeTeste, "999999", errProtonWrongCode, true},
	} {
		t.Run(name, func(t *testing.T) {
			proton := contaFalsa(t, c.duasEtapas, "123456")
			client := &protonClient{http: proton.Client(), base: proton.URL}
			err := client.login(context.Background(), "pessoa@exemplo.com", c.senha, c.codigo, nil)
			if !errors.Is(err, c.want) {
				t.Errorf("err = %v, queria %v", err, c.want)
			}
			// Sessão que não vai ser usada não pode continuar válida na conta.
			if encerrou := slices.Contains(proton.pedidos, "DELETE /auth"); encerrou != c.encerra || encerrou == (client.access != "") && c.encerra {
				t.Errorf("sessão encerrada = %v, pedidos = %v", encerrou, proton.pedidos)
			}
		})
	}
}
