//go:build windows

package main

import (
	"bytes"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestReadVerificationMessage(t *testing.T) {
	for raw, want := range map[string]int{
		`{"type":"HUMAN_VERIFICATION_SUCCESS","payload":{"token":"t","type":"captcha"}}`: verificationDone,
		`{"type":"CLOSE"}`:                           verificationCancelled,
		`{"type":"RESIZE","payload":{"height":400}}`: verificationPending,
		`{"type":"LOADED"}`:                          verificationPending,
		`lixo`:                                       verificationPending,
		``:                                           verificationPending,
	} {
		if got := readVerificationMessage(raw); got != want {
			t.Errorf("readVerificationMessage(%q) = %d, queria %d", raw, got, want)
		}
	}
}

func TestVerificationExit(t *testing.T) {
	var out bytes.Buffer
	if code := verificationExit(&out, nil); code != 0 || out.Len() != 0 {
		t.Errorf("sem erro: codigo %d, saida %q", code, out.String())
	}
	if code := verificationExit(&out, errVerificationClosed); code != 1 || strings.TrimSpace(out.String()) != errVerificationClosed.Error() {
		t.Errorf("com erro: codigo %d, saida %q", code, out.String())
	}
}

// Abre a janela de verdade com uma página que imita a do Proton: ela manda objetos, igual à
// real. Confere a ponte que transforma o objeto em texto e o fechamento sozinho.
// DGLB_JANELA=1 go test -run JanelaVerificacao.
func TestJanelaVerificacaoAoVivo(t *testing.T) {
	if os.Getenv("DGLB_JANELA") == "" {
		t.Skip("defina DGLB_JANELA=1 para abrir a janela de verificação de teste")
	}
	page := func(kind string) string {
		return "data:text/html;charset=utf-8," + url.PathEscape(`<!doctype html><title>teste</title><p>verificando</p>
<script>
setTimeout(() => chrome.webview.postMessage({type: 'RESIZE', payload: {height: 400}}), 200);
setTimeout(() => chrome.webview.postMessage({type: '`+kind+`'}), 500);
</script>`)
	}
	if err := runVerificationWindow(page("HUMAN_VERIFICATION_SUCCESS")); err != nil {
		t.Errorf("verificação concluída voltou com erro: %v", err)
	}
	if err := runVerificationWindow(page("CLOSE")); !errors.Is(err, errVerificationClosed) {
		t.Errorf("verificação fechada = %v", err)
	}
}
