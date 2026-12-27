//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func meuSID(t *testing.T) *windows.SID {
	t.Helper()
	sid, err := windows.StringToSid(currentUserSID())
	if err != nil {
		t.Fatal(err)
	}
	return sid
}

// Os testes não rodam como o sistema, então aqui o dono confiável é quem está rodando. Os
// administradores entram porque são eles os donos do que uma sessão elevada cria, e a CI é
// uma. No programa são só o sistema e os administradores.
func donosDoTeste(t *testing.T) []*windows.SID {
	t.Helper()
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		t.Fatal(err)
	}
	return []*windows.SID{meuSID(t), admins}
}

func TestSecureDirCriaEProtege(t *testing.T) {
	eu := meuSID(t)
	sddl := "D:PAI(A;OICI;FA;;;" + eu.String() + ")"
	dir := filepath.Join(t.TempDir(), "dados")

	for _, vez := range []string{"criando", "já existente"} {
		if err := secureDir(dir, sddl, donosDoTeste(t)); err != nil {
			t.Fatalf("%s: %v", vez, err)
		}
		sd, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
		if err != nil {
			t.Fatal(err)
		}
		if texto := sd.String(); !strings.HasPrefix(texto, "D:P") || strings.Count(texto, "(A;") != 1 {
			t.Errorf("%s: permissões %s, queria só a minha e sem herança", vez, texto)
		}
		os.WriteFile(filepath.Join(dir, "wireguard.conf"), []byte("chave"), 0o600)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "wireguard.conf")); err != nil || string(raw) != "chave" {
		t.Errorf("a pasta confiável perdeu o que guardava: %q, %v", raw, err)
	}
}

// Pasta criada por outra conta antes da instalação: quem a criou continuaria dono dela e leria
// a chave da VPN depois.
func TestSecureDirPoeDeLadoAPastaDeOutroDono(t *testing.T) {
	sistema, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	dir := filepath.Join(base, "dados")
	os.Mkdir(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte("plantado"), 0o644)

	// A nova também nasce minha, porque o teste não é o sistema, e por isso é recusada: o que
	// importa é nunca aceitar a que já estava lá.
	err = secureDir(dir, "D:PAI(A;OICI;FA;;;WD)", []*windows.SID{sistema})
	if err == nil || !strings.Contains(err.Error(), "outra conta") {
		t.Errorf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "settings.json")); err == nil {
		t.Error("o arquivo plantado continuou na pasta em uso")
	}
	if postas, _ := filepath.Glob(filepath.Join(base, "dados.suspeita-*", "settings.json")); len(postas) != 1 {
		t.Errorf("pasta suspeita não foi guardada: %v", postas)
	}
}

func TestSecureDirNaoSegueAtalho(t *testing.T) {
	eu := meuSID(t)
	base := t.TempDir()
	alvo, dir := filepath.Join(base, "alvo"), filepath.Join(base, "dados")
	os.Mkdir(alvo, 0o755)
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", dir, alvo).CombinedOutput(); err != nil {
		t.Skipf("sem junção: %v %s", err, out)
	}
	antes, _ := windows.GetNamedSecurityInfo(alvo, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)

	if err := secureDir(dir, "D:PAI(A;OICI;FA;;;"+eu.String()+")", donosDoTeste(t)); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "wireguard.conf"), []byte("chave"), 0o600)
	if _, err := os.Stat(filepath.Join(alvo, "wireguard.conf")); err == nil {
		t.Error("a chave foi parar no alvo do atalho")
	}
	depois, _ := windows.GetNamedSecurityInfo(alvo, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if antes.String() != depois.String() {
		t.Error("as permissões do alvo mudaram")
	}
}

func TestWriteAtomicNaoEscrevePeloTemporarioPlantado(t *testing.T) {
	dir := t.TempDir()
	path, outro := filepath.Join(dir, "settings.json"), filepath.Join(dir, "outro.txt")
	os.WriteFile(outro, []byte("intacto"), 0o600)
	// Link físico não precisa de permissão especial, e escrever no .tmp existente escreveria
	// no outro arquivo.
	if err := os.Link(outro, path+".tmp"); err != nil {
		t.Fatal(err)
	}
	for _, texto := range []string{"um", "dois"} {
		if err := writeAtomic(path, []byte(texto)); err != nil {
			t.Fatal(err)
		}
		if raw, _ := os.ReadFile(path); string(raw) != texto {
			t.Errorf("gravou %q, queria %q", raw, texto)
		}
	}
	if raw, _ := os.ReadFile(outro); string(raw) != "intacto" {
		t.Errorf("o outro arquivo virou %q", raw)
	}
	if _, err := os.Stat(path + ".tmp"); err == nil {
		t.Error("sobrou o temporário")
	}
}

// Dono certo não basta: a pasta podia ter sido posta ali por outro programa, que ficou com um
// acesso aberto para depois. A que guarda a chave tem de ser outra, e não a mesma acertada.
func TestRenewDirNaoReaproveitaAPasta(t *testing.T) {
	eu := meuSID(t)
	sddl := "D:PAI(A;OICI;FA;;;" + eu.String() + ")"
	keep := []string{serviceConfName, settingsName}
	base := t.TempDir()
	t.Chdir(base)
	dir := filepath.Join(base, "dados")

	// Sem pasta nenhuma ainda, e com um arquivo de mesmo nome por perto, que não é dela.
	os.WriteFile(filepath.Join(base, serviceConfName), []byte("de outro programa"), 0o600)
	if err := renewDir(dir, sddl, donosDoTeste(t), keep); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, serviceConfName)); err != nil {
		t.Error("apagou um arquivo de fora da pasta")
	}

	os.WriteFile(filepath.Join(dir, serviceConfName), []byte("chave"), 0o600)
	antes, err := dirIdentity(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := renewDir(dir, sddl, donosDoTeste(t), keep); err != nil {
		t.Fatal(err)
	}
	depois, err := dirIdentity(dir)
	if err != nil || antes == depois {
		t.Errorf("é a mesma pasta de antes (%v)", err)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, serviceConfName)); err != nil || string(raw) != "chave" {
		t.Errorf("o arquivo da VPN se perdeu: %q, %v", raw, err)
	}
	if sobras, _ := filepath.Glob(dir + ".*"); len(sobras) != 0 {
		t.Errorf("sobrou %v", sobras)
	}
}

func TestRenewDirNaoCopiaDePastaSuspeita(t *testing.T) {
	sistema, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "dados")
	os.Mkdir(dir, 0o755)
	os.WriteFile(filepath.Join(dir, settingsName), []byte("plantado"), 0o644)
	if err := renewDir(dir, "D:PAI(A;OICI;FA;;;WD)", []*windows.SID{sistema}, []string{settingsName}); err != nil {
		t.Fatal(err)
	}
	if itens, _ := os.ReadDir(dir); len(itens) != 0 {
		t.Errorf("a pasta nova nasceu com %v", itens)
	}
	if postas, _ := filepath.Glob(filepath.Join(dir+".suspeita-*", settingsName)); len(postas) != 1 {
		t.Errorf("a suspeita não foi guardada: %v", postas)
	}
}

func dirIdentity(dir string) (fileIdentity, error) {
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return fileIdentity{}, err
	}
	handle, err := windows.CreateFile(path, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return fileIdentity{}, err
	}
	defer windows.CloseHandle(handle)
	return handleIdentity(handle)
}
