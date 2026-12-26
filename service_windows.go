//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.zx2c4.com/wireguard/windows/driver"
)

const (
	serviceName        = "DiscordGoLiveBypass"
	serviceDisplayName = "DiscordGoLiveBypass"
	serviceDescription = "Mantém o túnel WireGuard que leva só o tráfego do Discord para fora do Brasil."

	serviceConfName = "wireguard.conf"
	settingsName    = "settings.json"
	maxLogBytes     = 1024 * 1024
)

func knownFolder(id *windows.KNOWNFOLDERID, fallbackEnv string) string {
	if path, err := windows.KnownFolderPath(id, 0); err == nil && path != "" {
		return path
	}
	return os.Getenv(fallbackEnv)
}

// O serviço roda como sistema, então o executável dele mora onde só administrador escreve.
// Rodar direto da pasta Downloads deixaria qualquer programa do usuário trocar o arquivo e
// ganhar o sistema inteiro na próxima vez que o serviço subisse.
func programDir() string {
	return filepath.Join(knownFolder(windows.FOLDERID_ProgramFiles, "ProgramFiles"), "DiscordGoLiveBypass")
}

func installedExe() string { return filepath.Join(programDir(), "DiscordGoLiveBypass.exe") }

func serviceDataDir() string {
	return filepath.Join(knownFolder(windows.FOLDERID_ProgramData, "ProgramData"), "DiscordGoLiveBypass")
}

func startMenuShortcut() string {
	return filepath.Join(knownFolder(windows.FOLDERID_CommonPrograms, "ProgramData"), "DiscordGoLiveBypass.lnk")
}

type serviceSettings struct {
	Enabled  bool   `json:"enabled"`
	OwnerSID string `json:"owner_sid,omitempty"`
	Mode     string `json:"mode,omitempty"`
}

func loadSettings(dir string) serviceSettings {
	var settings serviceSettings
	if raw, err := os.ReadFile(filepath.Join(dir, settingsName)); err == nil {
		json.Unmarshal(raw, &settings)
	}
	return settings
}

func saveSettings(dir string, settings serviceSettings) error {
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, settingsName), raw)
}

type tunnelService struct {
	mu       sync.Mutex
	dir      string
	engine   *Engine
	settings serviceSettings
	startup  startControl
}

// Iniciar com o Windows é o tipo de início do próprio serviço. Desligado, ele fica parado
// até a janela abrir e pô-lo de pé, e nada do programa roda sem a pessoa ver.
type startControl interface {
	automatic() (bool, error)
	setAutomatic(on bool) error
}

type scmStart struct{}

func (scmStart) open() (*mgr.Mgr, *mgr.Service, error) {
	manager, err := mgr.Connect()
	if err != nil {
		return nil, nil, err
	}
	service, err := manager.OpenService(serviceName)
	if err != nil {
		manager.Disconnect()
		return nil, nil, err
	}
	return manager, service, nil
}

func (c scmStart) automatic() (bool, error) {
	manager, service, err := c.open()
	if err != nil {
		return false, err
	}
	defer manager.Disconnect()
	defer service.Close()
	config, err := service.Config()
	if err != nil {
		return false, err
	}
	return config.StartType == mgr.StartAutomatic, nil
}

// Só o tipo de início muda. O UpdateConfig do mgr regravaria o caminho do executável a
// partir do que ele mesmo leu, e é melhor não mexer no que está certo.
func (c scmStart) setAutomatic(on bool) error {
	manager, service, err := c.open()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	defer service.Close()
	startType := uint32(mgr.StartManual)
	if on {
		startType = mgr.StartAutomatic
	}
	return windows.ChangeServiceConfig(service.Handle, windows.SERVICE_NO_CHANGE, startType, windows.SERVICE_NO_CHANGE,
		nil, nil, nil, nil, nil, nil, nil)
}

func (s *tunnelService) readConf() (string, bool) {
	raw, err := os.ReadFile(filepath.Join(s.dir, serviceConfName))
	if err != nil || len(raw) == 0 {
		return "", false
	}
	return string(raw), true
}

// O dono é quem instalou, e é no AppData dele que o Discord escreve o log.
func (s *tunnelService) start(text string) {
	s.engine.Start(text, effectiveMode(s.settings.Mode), discordLogPaths(s.settings.OwnerSID))
}

func (s *tunnelService) status() ServiceStatus {
	engine := s.engine.Status()
	status := ServiceStatus{
		Version:   version,
		Enabled:   s.settings.Enabled,
		State:     engine.State,
		Error:     engine.Error,
		Endpoint:  engine.Endpoint,
		Mode:      effectiveMode(s.settings.Mode),
		Routes:    engine.Routes,
		Streams:   engine.Streams,
		Handshake: -1,
		Rx:        engine.Rx,
		Tx:        engine.Tx,
	}
	if engine.Mode != status.Mode {
		status.EffectiveMode = engine.Mode
	}
	if engine.State == stateOn {
		status.Outside = engine.Outside
	}
	if engine.Handshake >= 0 {
		status.Handshake = int64(engine.Handshake.Seconds())
	}
	if s.startup != nil {
		if on, err := s.startup.automatic(); err == nil {
			status.Autostart = &on
		}
	}
	if text, ok := s.readConf(); ok {
		status.HasConf = true
		if cfg, err := parseConf(text, "guardado"); err == nil {
			summary := summarize(cfg, text)
			if day, ok := confExpiry(text); ok {
				status.Expires = day.Format("2006-01-02")
			}
			status.Server = summary.Server
			if status.Endpoint == "" {
				status.Endpoint = summary.Endpoint
			}
		}
	}
	return status
}

func (s *tunnelService) handle(req ipcRequest) ipcResponse {
	s.mu.Lock()
	defer s.mu.Unlock()

	fail := func(err error) ipcResponse {
		return ipcResponse{Error: err.Error(), Status: s.status()}
	}

	switch req.Cmd {
	case cmdStatus:
	case cmdSetConf:
		if _, err := parseConf(req.Conf, "enviado"); err != nil {
			return fail(err)
		}
		if err := writeAtomic(filepath.Join(s.dir, serviceConfName), []byte(req.Conf)); err != nil {
			return fail(fmt.Errorf("não consegui guardar o arquivo da VPN: %v", err))
		}
		log.Printf("arquivo da VPN trocado")
		if s.settings.Enabled {
			s.start(req.Conf)
		}
	case cmdEnable:
		text, ok := s.readConf()
		if !ok {
			return fail(errors.New("falta o arquivo da VPN"))
		}
		s.settings.Enabled = true
		if err := saveSettings(s.dir, s.settings); err != nil {
			log.Printf("guardando a preferência: %v", err)
		}
		s.start(text)
	case cmdSetMode:
		if !validMode(req.Mode) {
			return fail(fmt.Errorf("modo desconhecido: %q", req.Mode))
		}
		s.settings.Mode = req.Mode
		if err := saveSettings(s.dir, s.settings); err != nil {
			return fail(fmt.Errorf("não consegui guardar o modo: %v", err))
		}
		log.Printf("modo trocado para %s", req.Mode)
		s.engine.SetMode(req.Mode)
	case cmdSetAutostart:
		if s.startup == nil {
			return fail(errors.New("este serviço não sabe mudar o início com o Windows"))
		}
		if err := s.startup.setAutomatic(req.Autostart); err != nil {
			return fail(fmt.Errorf("não consegui mudar o início com o Windows: %v", err))
		}
		log.Printf("iniciar com o Windows: %v", req.Autostart)
	case cmdDisable:
		s.settings.Enabled = false
		if err := saveSettings(s.dir, s.settings); err != nil {
			log.Printf("guardando a preferência: %v", err)
		}
		s.engine.Stop()
	default:
		return fail(fmt.Errorf("pedido desconhecido: %q", req.Cmd))
	}
	return ipcResponse{OK: true, Status: s.status()}
}

func (s *tunnelService) Execute(args []string, requests <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}

	listener, err := listenIPC(s.settings.OwnerSID)
	if err != nil {
		log.Printf("não consegui abrir o canal da janela: %v", err)
		return true, 1
	}
	go serveIPC(listener, s.handle)

	if s.settings.Enabled {
		if text, ok := s.readConf(); ok {
			s.start(text)
		}
	}
	changes <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for req := range requests {
		switch req.Cmd {
		case svc.Interrogate:
			changes <- req.CurrentStatus
		case svc.Stop, svc.Shutdown:
			changes <- svc.Status{State: svc.StopPending}
			listener.Close()
			s.engine.Stop()
			log.Printf("serviço parado")
			return false, 0
		}
	}
	return false, 0
}

func runService() error {
	dir := serviceDataDir()
	if err := protectDataDir(dir); err != nil {
		return err
	}

	logPath := filepath.Join(dir, "tunnel.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() > maxLogBytes {
		os.Rename(logPath, logPath+".1")
	}
	if file, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		defer file.Close()
		log.SetOutput(file)
	}
	log.SetFlags(log.Ldate | log.Ltime)
	log.Printf("serviço iniciando, versão %s", version)

	s := &tunnelService{dir: dir, engine: NewEngine(), settings: loadSettings(dir), startup: scmStart{}}
	return svc.Run(serviceName, s)
}

func waitServiceState(service *mgr.Service, want svc.State, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		status, err := service.Query()
		if err != nil {
			return err
		}
		if status.State == want {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("o serviço não chegou ao estado esperado a tempo")
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// stopService diz se o serviço estava rodando. Seguir em frente sem ele ter parado trocaria o
// executável de um serviço ainda no ar, ou diria que removeu um túnel que continua ligado.
func stopService(service *mgr.Service) (wasRunning bool, err error) {
	status, err := service.Query()
	if err != nil {
		return false, err
	}
	if status.State == svc.Stopped {
		return false, nil
	}
	service.Control(svc.Stop)
	if err := waitServiceState(service, svc.Stopped, 30*time.Second); err != nil {
		return true, errors.New("o serviço do túnel não parou a tempo. Reinicie o computador e tente de novo")
	}
	return true, nil
}

func startExisting(manager *mgr.Mgr) {
	if service, err := manager.OpenService(serviceName); err == nil {
		defer service.Close()
		service.Start()
	}
}

// Um executável em uso não pode ser sobrescrito, mas pode ser renomeado. A janela antiga
// pode estar aberta a partir da pasta instalada justamente durante uma atualização.
func replaceFile(src, dest string) error {
	if same, _ := sameFile(src, dest); same {
		return nil
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	old := freeOldPath(dest)
	if _, err := os.Stat(dest); err == nil {
		if err := os.Rename(dest, old); err != nil {
			return err
		}
	}
	if err := os.WriteFile(dest, raw, 0o755); err != nil {
		os.Rename(old, dest)
		return err
	}
	if err := os.Remove(old); err != nil {
		deleteOnReboot(old)
	}
	return nil
}

// freeOldPath apaga os executáveis de atualizações passadas e devolve um nome livre para o de
// agora. A janela pode estar na bandeja desde a atualização anterior, rodando do arquivo que já
// tinha sido renomeado, e esse o Windows não deixa apagar nem substituir.
func freeOldPath(dest string) string {
	first := dest + ".antigo"
	leftovers, _ := filepath.Glob(first + "*")
	for _, path := range leftovers {
		os.Remove(path)
	}
	free := first
	for i := 2; i < 100; i++ {
		if _, err := os.Lstat(free); errors.Is(err, os.ErrNotExist) {
			break
		}
		free = first + strconv.Itoa(i)
	}
	return free
}

func deleteOnReboot(path string) {
	if p, err := windows.UTF16PtrFromString(path); err == nil {
		windows.MoveFileEx(p, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
	}
}

// O WScript.Shell pelo identificador da classe, e não pelo nome: o nome também é procurado no
// registro do usuário, e a instalação roda como administrador.
var wshShellClass = ole.NewGUID("{72C24DD5-D70A-438B-8A42-98424B88AFB8}")

func createShortcut(link, target string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// O Wails já liga o COM na thread principal, que é onde a instalação roda, e ligar de novo
	// devolve um aviso que a biblioteca trata como erro. Sem separar os dois, o atalho nunca
	// seria criado.
	const alreadyOn, otherModel = 1, 0x80010106
	var status *ole.OleError
	err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	switch {
	case err == nil, errors.As(err, &status) && status.Code() == alreadyOn:
		defer ole.CoUninitialize()
	case errors.As(err, &status) && status.Code() == otherModel:
	default:
		return err
	}

	unknown, err := ole.CreateInstance(wshShellClass, ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer unknown.Release()
	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer shell.Release()

	created, err := oleutil.CallMethod(shell, "CreateShortcut", link)
	if err != nil {
		return err
	}
	shortcut := created.ToIDispatch()
	defer shortcut.Release()
	for _, property := range [][2]string{
		{"TargetPath", target},
		{"WorkingDirectory", filepath.Dir(target)},
		{"Description", "Go Live de volta no Discord"},
	} {
		if _, err := oleutil.PutProperty(shortcut, property[0], property[1]); err != nil {
			return fmt.Errorf("%s: %w", property[0], err)
		}
	}
	_, err = oleutil.CallMethod(shortcut, "Save")
	return err
}

// Atualizar não pode desfazer a escolha de não iniciar com o Windows. Instalação nova, ou
// um serviço desativado por fora, volta ao padrão, que é iniciar.
func installStartType(existing bool, current uint32) uint32 {
	if existing && current == mgr.StartManual {
		return mgr.StartManual
	}
	return mgr.StartAutomatic
}

// O padrão do Windows só deixa administrador iniciar um serviço. Sem iniciar com o Windows,
// é a janela, rodando como a pessoa, que põe o túnel de pé quando ela abre o programa, então
// o dono ganha os direitos de consultar e de iniciar, e mais nada: parar e reconfigurar
// continuam só com o sistema e os administradores.
func serviceSDDL(ownerSID string) string {
	sddl := "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)"
	if sid, err := windows.StringToSid(ownerSID); err == nil && sid.IsValid() {
		sddl += "(A;;CCLCSWRPLOCRRC;;;" + sid.String() + ")"
	}
	return sddl
}

func setServiceSecurity(service *mgr.Service, ownerSID string) error {
	sd, err := windows.SecurityDescriptorFromString(serviceSDDL(ownerSID))
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(service.Handle, windows.SE_SERVICE, windows.DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

// installService copia o executável para Arquivos de Programas, registra o serviço e o
// atalho no menu Iniciar. Serve também de atualização: rodado por uma versão mais nova,
// troca o executável e reinicia o serviço com a configuração que já estava guardada.
func installService(ownerSID string) (failure error) {
	if !isElevated() {
		return errors.New("a instalação precisa de permissão de administrador")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	manager, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("não consegui falar com o gerenciador de serviços: %v", err)
	}
	defer manager.Disconnect()

	existing, err := manager.OpenService(serviceName)
	if err == nil {
		wasRunning, err := stopService(existing)
		if err != nil {
			existing.Close()
			return err
		}
		// Uma atualização que não deu certo não pode deixar a pessoa sem o túnel que ela tinha.
		defer func() {
			if failure != nil && wasRunning {
				startExisting(manager)
			}
		}()
	}

	if err := os.MkdirAll(programDir(), 0o755); err != nil {
		return fmt.Errorf("não consegui criar %s: %v", programDir(), err)
	}
	if err := replaceFile(exe, installedExe()); err != nil {
		return fmt.Errorf("não consegui copiar o programa para %s: %v", programDir(), err)
	}

	dir := serviceDataDir()
	if err := renewDataDir(dir); err != nil {
		return fmt.Errorf("não consegui preparar %s: %v", dir, err)
	}
	settings := loadSettings(dir)
	if ownerSID != "" {
		settings.OwnerSID = ownerSID
	}
	if err := saveSettings(dir, settings); err != nil {
		return err
	}

	config := mgr.Config{
		ServiceType:  windows.SERVICE_WIN32_OWN_PROCESS,
		StartType:    mgr.StartAutomatic,
		ErrorControl: mgr.ErrorNormal,
		DisplayName:  serviceDisplayName,
		Description:  serviceDescription,
	}
	service := existing
	if service == nil {
		service, err = manager.CreateService(serviceName, installedExe(), config, "-service")
		if err != nil {
			return fmt.Errorf("não consegui registrar o serviço: %v", err)
		}
	} else {
		current, err := service.Config()
		if err != nil {
			return err
		}
		current.BinaryPathName = fmt.Sprintf("%q -service", installedExe())
		current.StartType = installStartType(true, current.StartType)
		current.DisplayName = config.DisplayName
		current.Description = config.Description
		if err := service.UpdateConfig(current); err != nil {
			return fmt.Errorf("não consegui atualizar o serviço: %v", err)
		}
	}
	defer service.Close()

	if err := setServiceSecurity(service, settings.OwnerSID); err != nil {
		return fmt.Errorf("não consegui liberar o serviço para a sua conta: %v", err)
	}

	// Se o serviço cair, o Windows sobe de novo: sem ele o Discord perde o túnel até a
	// próxima vez que a pessoa abrir a janela.
	service.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 5 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 15 * time.Second},
		{Type: mgr.ServiceRestart, Delay: time.Minute},
	}, uint32((24 * time.Hour).Seconds()))

	if err := service.Start(); err != nil {
		return fmt.Errorf("o serviço foi instalado mas não iniciou: %v", err)
	}
	if err := waitServiceState(service, svc.Running, 20*time.Second); err != nil {
		return fmt.Errorf("o serviço foi instalado mas não ficou de pé: %v", err)
	}

	if err := createShortcut(startMenuShortcut(), installedExe()); err != nil {
		log.Printf("atalho do menu Iniciar: %v", err)
	}
	return nil
}

const removerPrefix = "DiscordGoLiveBypass-remover-"

// needsRemoverCopy diz se a remoção precisa sair do executável em uso: o instalado não pode
// apagar a si mesmo.
func needsRemoverCopy(self, programs string) bool {
	return strings.EqualFold(filepath.Dir(self), filepath.Clean(programs))
}

// continueFromCopy leva a remoção para uma cópia numa pasta em que só administrador escreve.
// Quem copia é o processo já elevado. Copiar antes, na pasta temporária da pessoa, deixaria
// outro programa trocar o arquivo entre a cópia e o "Sim" do Windows.
func continueFromCopy(self string) error {
	dir, err := newAdminOnlyDir(removerPrefix)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	remover := filepath.Join(dir, filepath.Base(self))
	if err := os.WriteFile(remover, raw, 0o700); err != nil {
		return err
	}
	cmd := exec.Command(remover, "-uninstall", "-wait-pid", fmt.Sprint(os.Getpid()))
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// uninstallService desfaz tudo o que a instalação fez, depois de a janela fechar. Devolve
// true quando passou o trabalho para a cópia, que é quem avisa a pessoa no fim.
func uninstallService(waitPID int) (handedOver bool, err error) {
	if !isElevated() {
		return false, errors.New("a desinstalação precisa de permissão de administrador")
	}
	if waitPID > 0 {
		waitProcessExit(waitPID, 30*time.Second)
	}
	self, err := os.Executable()
	if err != nil {
		return false, err
	}
	if needsRemoverCopy(self, programDir()) {
		if err := continueFromCopy(self); err != nil {
			return false, fmt.Errorf("não consegui preparar a remoção: %v", err)
		}
		return true, nil
	}
	return false, removeEverything(self)
}

func removeEverything(self string) error {
	manager, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("não consegui falar com o gerenciador de serviços: %v", err)
	}
	defer manager.Disconnect()

	if service, err := manager.OpenService(serviceName); err == nil {
		defer service.Close()
		if _, err := stopService(service); err != nil {
			return err
		}
		if err := service.Delete(); err != nil {
			return fmt.Errorf("não consegui remover o serviço: %v", err)
		}
	}

	// O serviço já fechou o adaptador. Sem nenhum outro em uso, o driver sai junto.
	func() {
		defer func() { recover() }()
		driver.Uninstall()
	}()

	os.Remove(startMenuShortcut())
	keyLeft := os.RemoveAll(serviceDataDir())
	// O que ainda estiver em uso sai na próxima reinicialização. O Windows só apaga uma
	// pasta vazia, então os arquivos vão para a fila antes dela.
	if err := os.RemoveAll(programDir()); err != nil {
		var leftovers []string
		filepath.Walk(programDir(), func(path string, info os.FileInfo, err error) error {
			if err == nil {
				leftovers = append(leftovers, path)
			}
			return nil
		})
		for i := len(leftovers) - 1; i >= 0; i-- {
			deleteOnReboot(leftovers[i])
		}
	}

	// A cópia sai na próxima reinicialização. O executável que a pessoa baixou, não: quando a
	// remoção parte dele, ele é arquivo dela.
	if dir := filepath.Dir(self); strings.HasPrefix(filepath.Base(dir), removerPrefix) {
		deleteOnReboot(self)
		deleteOnReboot(dir)
	}
	if keyLeft != nil {
		return fmt.Errorf("o serviço e o programa saíram, mas a pasta %s, que guarda a chave da VPN, ficou (%v). Apague essa pasta como administrador", serviceDataDir(), keyLeft)
	}
	return nil
}

func waitProcessExit(pid int, timeout time.Duration) {
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(handle)
	windows.WaitForSingleObject(handle, uint32(timeout.Milliseconds()))
}
