//go:build windows

package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Só o sistema e os administradores, sem herdar nada da pasta de cima.
const adminOnlySDDL = "O:BAG:BAD:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"

// writeAtomic grava ao lado e troca de nome no fim, para uma queda de energia no meio deixar
// o arquivo antigo inteiro, e não um pela metade. O temporário é sempre criado do zero: um
// que já estivesse lá poderia ser um atalho para outro arquivo.
func writeAtomic(path string, raw []byte) error {
	tmp := path + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(raw)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

func trustedOwners() ([]*windows.SID, error) {
	var trusted []*windows.SID
	for _, kind := range []windows.WELL_KNOWN_SID_TYPE{windows.WinLocalSystemSid, windows.WinBuiltinAdministratorsSid} {
		sid, err := windows.CreateWellKnownSid(kind)
		if err != nil {
			return nil, err
		}
		trusted = append(trusted, sid)
	}
	return trusted, nil
}

// protectDataDir confere a pasta que guarda a chave da VPN cada vez que o serviço sobe.
func protectDataDir(dir string) error {
	trusted, err := trustedOwners()
	if err != nil {
		return err
	}
	return secureDir(dir, adminOnlySDDL, trusted)
}

// renewDataDir é a versão da instalação: a pasta em uso passa a ser uma recém-criada, com os
// arquivos que a antiga guardava.
func renewDataDir(dir string) error {
	trusted, err := trustedOwners()
	if err != nil {
		return err
	}
	return renewDir(dir, adminOnlySDDL, trusted, []string{serviceConfName, settingsName, "tunnel.log", "tunnel.log.1"})
}

// renewDir existe porque nem dono certo nem permissão certa bastam para uma pasta que já
// estava ali. Quem mexia nela antes pode ter deixado um acesso aberto, que continua valendo
// depois de as permissões mudarem, e mover para cá uma pasta que os administradores possuem mas
// que ele controla. Numa pasta que nasce agora não há acesso de ninguém para sobrar.
func renewDir(dir, sddl string, trusted []*windows.SID, keep []string) (err error) {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	fresh := dir + ".nova-" + rand.Text()
	if err := makeDirWith(fresh, sd); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(fresh)
		}
	}()

	aside := ""
	if _, statErr := os.Lstat(dir); statErr == nil {
		stamp := time.Now().Format("20060102-150405")
		if reason := untrustedDir(dir, trusted); reason != "" {
			aside = dir + ".suspeita-" + stamp
			log.Printf("a pasta %s %s, fica em %s e uma nova entra no lugar", dir, reason, aside)
			keep = nil
		} else {
			aside = dir + ".antiga-" + stamp
		}
		for _, name := range keep {
			raw, err := readLimited(filepath.Join(dir, name), 2*maxLogBytes)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err == nil {
				err = writeAtomic(filepath.Join(fresh, name), raw)
			}
			if err != nil {
				return err
			}
		}
		if err := os.Rename(dir, aside); err != nil {
			return err
		}
	}
	if err := os.Rename(fresh, dir); err != nil {
		if aside != "" {
			os.Rename(aside, dir)
		}
		return err
	}
	// Só pelos nomes conhecidos, e a pasta só se ficar vazia: apagar tudo o que houver dentro de
	// uma pasta que já foi de outra pessoa é o jeito de apagar o que não se queria.
	if aside != "" && keep != nil {
		for _, name := range keep {
			os.Remove(filepath.Join(aside, name))
		}
		os.Remove(aside)
	}
	return nil
}

func readLimited(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, limit))
}

// secureDir garante uma pasta de verdade, de um dono confiável e com as permissões de sddl.
//
// Qualquer usuário pode criar pastas no ProgramData. Se alguém criasse esta antes da
// instalação, continuaria dono dela, e o dono sempre pode mudar as permissões de volta: leria
// a chave da VPN e escolheria para onde o serviço, que roda como sistema, escreve. Acertar as
// permissões não basta nesse caso, então a pasta que não veio daqui é posta de lado, inteira,
// e uma nova nasce no lugar.
func secureDir(dir, sddl string, trusted []*windows.SID) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dir); err == nil {
		if reason := untrustedDir(dir, trusted); reason != "" {
			aside := fmt.Sprintf("%s.suspeita-%s", dir, time.Now().Format("20060102-150405"))
			if err := os.Rename(dir, aside); err != nil {
				return fmt.Errorf("a pasta %s %s e não consegui tirá-la do caminho: %v", dir, reason, err)
			}
			log.Printf("a pasta %s %s, ficou em %s e uma nova foi criada", dir, reason, aside)
		}
	}
	if err := makeDirWith(dir, sd); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return err
	}
	// Outra pessoa pode ter criado a pasta entre a conferência e a criação.
	if reason := untrustedDir(dir, trusted); reason != "" {
		return fmt.Errorf("a pasta %s %s", dir, reason)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

func makeDirWith(dir string, sd *windows.SECURITY_DESCRIPTOR) error {
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: sd}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	return windows.CreateDirectory(path, &attributes)
}

// untrustedDir devolve o motivo para não confiar na pasta, ou vazio.
func untrustedDir(dir string, trusted []*windows.SID) string {
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return "tem um nome inválido"
	}
	attributes, err := windows.GetFileAttributes(path)
	switch {
	case err != nil:
		return fmt.Sprintf("não pôde ser conferida (%v)", err)
	case attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0:
		return "é um atalho para outro lugar"
	case attributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0:
		return "não é uma pasta"
	}
	sd, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Sprintf("não deixou ler o dono (%v)", err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return "não tem dono"
	}
	for _, sid := range trusted {
		if owner.Equals(sid) {
			return ""
		}
	}
	return "foi criada por outra conta"
}

// newAdminOnlyDir cria uma pasta temporária em que só administrador mexe, com nome que não dá
// para adivinhar, para o que vai rodar elevado.
func newAdminOnlyDir(prefix string) (string, error) {
	sd, err := windows.SecurityDescriptorFromString(adminOnlySDDL)
	if err != nil {
		return "", err
	}
	root, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "Temp", prefix+rand.Text())
	return dir, makeDirWith(dir, sd)
}
