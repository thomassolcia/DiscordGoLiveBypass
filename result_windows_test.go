//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResultadoDaInstalacaoChegaPelaJanela(t *testing.T) {
	for name, c := range map[string]struct {
		err  error
		quer string
	}{
		"deu certo": {nil, ""},
		"falhou":    {errors.New("não consegui registrar o serviço: acesso negado"), "acesso negado"},
	} {
		r, err := listenResult(currentUserSID())
		if err != nil {
			t.Fatal(err)
		}
		code := reportResult(r.Path, c.err)
		got := r.outcome(uint32(code))
		if c.quer == "" && (got != nil || code != 0) {
			t.Errorf("%s: %v, código %d", name, got, code)
		}
		if c.quer != "" && (got == nil || !strings.Contains(got.Error(), c.quer) || code != 1) {
			t.Errorf("%s: %v, código %d", name, got, code)
		}
		r.Close()
	}
}

// Processo que morre sem dizer nada ainda conta pelo código de saída.
func TestResultadoSemMensagemUsaOCodigo(t *testing.T) {
	r, err := listenResult(currentUserSID())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.outcome(7); err == nil || !strings.Contains(err.Error(), "código 7") {
		t.Errorf("outcome(7) = %v", err)
	}
}

// O lado elevado recebe o caminho pela linha de comando e não pode virar um jeito de escrever
// num arquivo qualquer como administrador.
func TestReportResultNaoEscreveEmArquivo(t *testing.T) {
	alvo := filepath.Join(t.TempDir(), "alvo.json")
	for _, path := range []string{alvo, `\\.\pipe\outro-programa`, ""} {
		if code := reportResult(path, errors.New("x")); code != 1 {
			t.Errorf("código %d para %q", code, path)
		}
	}
	if _, err := os.Stat(alvo); err == nil {
		t.Error("escreveu no arquivo")
	}
}
