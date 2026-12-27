//go:build windows

package main

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	// Discord fechado ou canal não instalado: o arquivo é procurado de novo com essa folga.
	logRetryInterval = 2 * time.Second
	// De quanto em quanto tempo confere se o Discord trocou o arquivo do lugar.
	logRotateCheck = 500 * time.Millisecond
)

// logTail acompanha um log que o Discord escreve e, perto de 10 MB, renomeia para
// renderer_js.old.log antes de começar outro. O arquivo é aberto com FILE_SHARE_DELETE:
// sem ele, o os.Open do Go impediria essa troca enquanto o serviço estivesse lendo.
type logTail struct {
	path       string
	file       *os.File
	id         fileIdentity
	lastOffset int64
	buf        lineBuffer
	chunk      []byte
	opened     bool
	denied     bool
	nextTry    time.Time
	nextCheck  time.Time
}

type fileIdentity struct {
	volume, high, low uint32
}

func (t *logTail) program() string { return channelOfLog(t.path).Binary }

func newLogTail(path string) *logTail {
	return &logTail{path: path, chunk: make([]byte, 32*1024)}
}

// openShared abre o arquivo mesmo quando a permissão é só da conta da pessoa. É como o Phoenix
// deixa a pasta de registros dele, sem nem o sistema na lista, e o serviço, que roda como
// sistema, não lia nada. O direito de backup existe para isso e só serve para ler.
func openShared(path string, access uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return windows.InvalidHandle, err
	}
	open := func(flags uint32) (windows.Handle, error) {
		return windows.CreateFile(name, access,
			windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
			nil, windows.OPEN_EXISTING, flags, 0)
	}
	handle, err := open(windows.FILE_ATTRIBUTE_NORMAL)
	if errors.Is(err, os.ErrPermission) && withBackupRight(func() {
		handle, err = open(windows.FILE_FLAG_BACKUP_SEMANTICS)
	}) != nil {
		return windows.InvalidHandle, windows.ERROR_ACCESS_DENIED
	}
	return handle, err
}

// withBackupRight liga o direito só na thread de fn e só enquanto ela roda, para o resto do
// serviço continuar respeitando as permissões. Quem não tem o direito continua sem ele.
func withBackupRight(fn func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.ImpersonateSelf(windows.SecurityImpersonation); err != nil {
		return err
	}
	defer windows.RevertToSelf()

	var token windows.Token
	if err := windows.OpenThreadToken(windows.CurrentThread(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, true, &token); err != nil {
		return err
	}
	defer token.Close()
	name, err := windows.UTF16PtrFromString("SeBackupPrivilege")
	if err != nil {
		return err
	}
	right := windows.Tokenprivileges{PrivilegeCount: 1}
	right.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED
	if err := windows.LookupPrivilegeValue(nil, name, &right.Privileges[0].Luid); err != nil {
		return err
	}
	if err := windows.AdjustTokenPrivileges(token, false, &right, 0, nil, nil); err != nil {
		return err
	}
	fn()
	return nil
}

func handleIdentity(handle windows.Handle) (fileIdentity, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return fileIdentity{}, err
	}
	return fileIdentity{info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow}, nil
}

// Sem pedir leitura, só os atributos: abrir assim não conta para o compartilhamento e não
// atrapalha o Discord de renomear o arquivo nesse instante.
func pathIdentity(path string) (fileIdentity, error) {
	handle, err := openShared(path, 0)
	if err != nil {
		return fileIdentity{}, err
	}
	defer windows.CloseHandle(handle)
	return handleIdentity(handle)
}

func (t *logTail) open(now time.Time) bool {
	if now.Before(t.nextTry) {
		return false
	}
	t.nextTry = now.Add(logRetryInterval)
	handle, err := openShared(t.path, windows.GENERIC_READ)
	if err != nil {
		if errors.Is(err, os.ErrPermission) && !t.denied {
			t.denied = true
			log.Printf("sem permissão para ler o registro do Discord em %s", filepath.Base(filepath.Dir(filepath.Dir(t.path))))
		}
		return false
	}
	id, err := handleIdentity(handle)
	if err != nil {
		windows.CloseHandle(handle)
		return false
	}
	file := os.NewFile(uintptr(handle), t.path)
	// O que já estava no arquivo quando o serviço subiu é de antes: começa do fim. Um
	// arquivo novo, depois da troca, é lido desde o começo. E o mesmo arquivo de antes,
	// que só sumiu por um instante, continua de onde parou, sem repetir transmissões velhas.
	var seekErr error
	switch {
	case !t.opened:
		_, seekErr = file.Seek(0, io.SeekEnd)
	case id == t.id:
		_, seekErr = file.Seek(t.lastOffset, io.SeekStart)
	}
	if seekErr != nil {
		file.Close()
		return false
	}
	t.file, t.id, t.opened = file, id, true
	t.buf.reset()
	t.nextCheck = now.Add(logRotateCheck)
	return true
}

// past lê do começo e para no fim, de onde o poll continua.
func (t *logTail) past(now time.Time, line func(string)) {
	if !t.open(now) {
		return
	}
	if _, err := t.file.Seek(0, io.SeekStart); err == nil {
		t.drain(line)
	}
}

func (t *logTail) drain(line func(string)) {
	for {
		n, err := t.file.Read(t.chunk)
		if n > 0 {
			t.buf.feed(t.chunk[:n], line)
		}
		if err != nil || n == 0 {
			return
		}
	}
}

func (t *logTail) poll(now time.Time, line func(string)) {
	if t.file == nil && !t.open(now) {
		return
	}
	t.drain(line)
	if now.Before(t.nextCheck) {
		return
	}
	t.nextCheck = now.Add(logRotateCheck)

	// Arquivo que encolheu foi zerado por quem escreve: volta para o começo.
	if info, err := t.file.Stat(); err == nil {
		if pos, err := t.file.Seek(0, io.SeekCurrent); err == nil && info.Size() < pos {
			t.file.Seek(0, io.SeekStart)
			t.buf.reset()
		}
	}
	id, err := pathIdentity(t.path)
	if err == nil && id == t.id {
		return
	}
	// Outro arquivo no lugar, ou nenhum ainda: o resto do antigo já foi lido acima.
	t.lastOffset, _ = t.file.Seek(0, io.SeekCurrent)
	t.file.Close()
	t.file = nil
	t.nextTry = time.Time{}
	if err == nil && t.open(now) {
		t.drain(line)
	}
}

// readable é chamado pelo motor, em outra goroutine, e por isso só olha o caminho, que não muda.
func (t *logTail) readable() error {
	handle, err := openShared(t.path, windows.GENERIC_READ)
	if err != nil {
		return err
	}
	return windows.CloseHandle(handle)
}

func (t *logTail) close() {
	if t.file != nil {
		t.file.Close()
		t.file = nil
	}
}

// profileDir acha a pasta do usuário dono do serviço. O serviço roda como sistema, e o
// %APPDATA% dele não é o da pessoa que usa o Discord.
func profileDir(sid string) (string, error) {
	if sid == "" {
		return "", errors.New("serviço sem dono registrado")
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\`+sid, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer key.Close()
	path, _, err := key.GetStringValue("ProfileImagePath")
	if err != nil {
		return "", err
	}
	return registry.ExpandString(path)
}

// discordLogPaths são os registros de cada canal do Discord do dono do serviço, o do cliente
// antigo e o do Phoenix. Os que não existem ficam na lista mesmo: o Discord pode ser instalado
// ou trocar de cliente depois.
func discordLogPaths(sid string) []string {
	profile, err := profileDir(sid)
	if err != nil {
		return nil
	}
	var paths []string
	for _, key := range channelOrder {
		folder := channels[key].Folder
		paths = append(paths,
			filepath.Join(profile, "AppData", "Roaming", strings.ToLower(folder), "logs", "renderer_js.log"),
			filepath.Join(profile, "AppData", "Local", folder, "phoenix", "logs", "libdiscord.log"))
	}
	return paths
}

func discordLogSources(paths []string) []lineSource {
	var sources []lineSource
	for _, path := range paths {
		sources = append(sources, newLogTail(path))
	}
	return sources
}
