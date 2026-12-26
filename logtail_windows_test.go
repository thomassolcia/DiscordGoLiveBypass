//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func escrever(t *testing.T, path, texto string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(texto); err != nil {
		t.Fatal(err)
	}
}

func lerLinhas(tail *logTail, agora time.Time) []string {
	var linhas []string
	tail.poll(agora, func(linha string) { linhas = append(linhas, linha) })
	return linhas
}

// O Discord renomeia o renderer_js.log para renderer_js.old.log perto dos 10 MB. Com o
// serviço lendo, essa troca precisa continuar funcionando, e o arquivo novo precisa ser
// lido do começo.
func TestLogTailAcompanhaATrocaDeArquivo(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "renderer_js.log")
	escrever(t, path, "antes do servico\n")

	tail := newLogTail(path)
	defer tail.close()
	agora := time.Now()
	if linhas := lerLinhas(tail, agora); len(linhas) != 0 {
		t.Fatalf("leu o que ja estava no arquivo: %q", linhas)
	}

	escrever(t, path, "primeira\nsegu")
	agora = agora.Add(logPollInterval)
	if linhas := lerLinhas(tail, agora); strings.Join(linhas, "|") != "primeira" {
		t.Fatalf("linhas = %q, queria so a primeira inteira", linhas)
	}
	escrever(t, path, "nda\nultima do antigo\n")

	if err := os.Rename(path, filepath.Join(dir, "renderer_js.old.log")); err != nil {
		t.Fatalf("o Discord nao conseguiria trocar o arquivo com o servico lendo: %v", err)
	}
	escrever(t, path, "do novo\n")

	agora = agora.Add(logRotateCheck)
	if linhas := lerLinhas(tail, agora); strings.Join(linhas, "|") != "segunda|ultima do antigo|do novo" {
		t.Fatalf("linhas = %q, queria o resto do antigo e o comeco do novo", linhas)
	}
	escrever(t, path, "depois\n")
	if linhas := lerLinhas(tail, agora.Add(logPollInterval)); strings.Join(linhas, "|") != "depois" {
		t.Errorf("linhas = %q, queria a linha nova do arquivo novo", linhas)
	}
}

func TestLogTailEsperaOArquivoAparecer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "renderer_js.log")
	tail := newLogTail(path)
	defer tail.close()

	agora := time.Now()
	if linhas := lerLinhas(tail, agora); len(linhas) != 0 {
		t.Fatalf("linhas = %q sem arquivo", linhas)
	}
	escrever(t, path, "velha\n")
	agora = agora.Add(logRetryInterval)
	lerLinhas(tail, agora)
	escrever(t, path, "nova\n")
	if linhas := lerLinhas(tail, agora.Add(logPollInterval)); strings.Join(linhas, "|") != "nova" {
		t.Errorf("linhas = %q, queria so a escrita depois de abrir", linhas)
	}
}

func TestLogTailVoltaAoComecoDoArquivoZerado(t *testing.T) {
	path := filepath.Join(t.TempDir(), "renderer_js.log")
	escrever(t, path, "bem comprida para o arquivo encolher depois\n")
	tail := newLogTail(path)
	defer tail.close()
	agora := time.Now()
	lerLinhas(tail, agora)

	if err := os.Truncate(path, 0); err != nil {
		t.Fatal(err)
	}
	escrever(t, path, "zerado\n")
	agora = agora.Add(logRotateCheck)
	lerLinhas(tail, agora)
	if linhas := lerLinhas(tail, agora.Add(logPollInterval)); strings.Join(linhas, "|") != "zerado" {
		t.Errorf("linhas = %q, queria a linha escrita depois de zerar", linhas)
	}
}

func TestDiscordLogPathsNaPastaDoUsuario(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("sem pasta do usuario neste ambiente")
	}
	paths := discordLogPaths(currentUserSID())
	if len(paths) != 2*len(channelOrder) {
		t.Fatalf("discordLogPaths = %q, queria o do cliente antigo e o do Phoenix de cada canal", paths)
	}
	quer := filepath.Join(home, "AppData", "Roaming", "discord", "logs", "renderer_js.log")
	if !strings.EqualFold(paths[0], quer) {
		t.Errorf("caminho do Discord = %s, queria %s", paths[0], quer)
	}
	if quer := filepath.Join(home, "AppData", "Local", "Discord", "phoenix", "logs", "libdiscord.log"); !strings.EqualFold(paths[1], quer) {
		t.Errorf("caminho do Phoenix = %s, queria %s", paths[1], quer)
	}
	if !strings.HasSuffix(paths[4], filepath.Join("discordcanary", "logs", "renderer_js.log")) {
		t.Errorf("caminho do Canary = %s", paths[4])
	}
	if !strings.HasSuffix(paths[5], filepath.Join("DiscordCanary", "phoenix", "logs", "libdiscord.log")) {
		t.Errorf("caminho do Phoenix do Canary = %s", paths[5])
	}
	if discordLogPaths("") != nil {
		t.Error("servico sem dono devolveu caminhos")
	}
}

func TestLogTailLeOQueJaEstavaEscrito(t *testing.T) {
	path := filepath.Join(t.TempDir(), "libdiscord.log")
	escrever(t, path, "primeira\nsegunda\nterc")
	tail := newLogTail(path)
	defer tail.close()

	var antes []string
	tail.past(time.Now(), func(linha string) { antes = append(antes, linha) })
	escrever(t, path, "eira\nquarta\n")
	depois := lerLinhas(tail, time.Now())
	if got := strings.Join(antes, ",") + "|" + strings.Join(depois, ","); got != "primeira,segunda|terceira,quarta" {
		t.Errorf("leu %q", got)
	}
}

// O Phoenix tira até o sistema da permissão da pasta de registros. Sem o direito de backup, que
// é o caso de quem roda este teste sem ser administrador, o arquivo tem de contar como negado e
// não como lido; com ele, que é o caso do serviço e da CI, tem de abrir.
func TestLogTailComPermissaoSoDaPessoa(t *testing.T) {
	path := filepath.Join(t.TempDir(), "libdiscord.log")
	escrever(t, path, "antes\n")
	sd, err := windows.SecurityDescriptorFromString("D:P")
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		t.Fatal(err)
	}

	tail := newLogTail(path)
	defer tail.close()
	var linhas []string
	tail.past(time.Now(), func(linha string) { linhas = append(linhas, linha) })
	if !isElevated() {
		if err := tail.readable(); !errors.Is(err, os.ErrPermission) || len(linhas) != 0 || !tail.denied {
			t.Errorf("sem administrador: %v, leu %v", err, linhas)
		}
		return
	}
	if err := tail.readable(); err != nil || strings.Join(linhas, ",") != "antes" {
		t.Errorf("como administrador: %v, leu %v", err, linhas)
	}
	// O direito não pode sobrar para o resto do programa.
	if _, err := os.ReadFile(path); !errors.Is(err, os.ErrPermission) {
		t.Errorf("fora da leitura do registro o arquivo também abriu: %v", err)
	}
}
