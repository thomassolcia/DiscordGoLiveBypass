//go:build windows

package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	winopts "github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed all:frontend
var frontendFiles embed.FS

const (
	protonDownloads = "https://account.protonvpn.com/downloads"
	helpURL         = "https://github.com/thomassolcia/DiscordGoLiveBypass#faq"

	themeSystem = "sistema"
	themeLight  = "claro"
	themeDark   = "escuro"
)

// App é a ponte da página com o Go: cada método exportado vira uma função em
// window.go.main.App, e o que ele devolve chega à página como JSON.
type App struct {
	ctx  context.Context
	tray *tray

	mu       sync.Mutex
	last     AppState
	hidden   bool
	quitting bool
	stopping bool

	// Aberta pelo Iniciar do Windows, a janela nasce escondida, só com o ícone na bandeja.
	startHidden bool
	startTried  bool

	startupMu     sync.Mutex
	startupSynced bool

	// Login do Proton em andamento e o arquivo que ele gerou, ainda só na memória.
	proton        *protonClient
	protonServers []protonServer
	protonConf    string
	protonInfo    ConfInfo
}

type ConfInfo struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Server   string `json:"server"`
	Endpoint string `json:"endpoint"`
	Modified string `json:"modified"`
	Origin   string `json:"origin"`
	Error    string `json:"error,omitempty"`
}

type AppState struct {
	Version        string         `json:"version"`
	Installed      bool           `json:"installed"`
	ServiceRunning bool           `json:"service_running"`
	Status         *ServiceStatus `json:"status,omitempty"`
	NeedsUpdate    bool           `json:"needs_update"`
	DiscordOpen    []string       `json:"discord_open"`
	Discord        string         `json:"discord"`
	Error          string         `json:"error,omitempty"`
}

type ExitResult struct {
	Country string `json:"country"`
	Label   string `json:"label"`
	IP      string `json:"ip"`
	Ms      int64  `json:"ms"`
	Blocked bool   `json:"blocked"`
}

// Prefs são escolhas da pessoa, não do túnel: ficam na pasta dela e não no serviço.
type Prefs struct {
	Theme       string `json:"tema"`
	OpenDiscord bool   `json:"abrir_discord"`
	// O que o X faz: perguntar, ir para a bandeja ou desligar o túnel e fechar.
	CloseAction string `json:"ao_fechar"`
	// O aviso de que o programa abriu na bandeja com o Windows aparece uma vez só.
	TrayNoticeShown bool `json:"aviso_bandeja,omitempty"`
}

const (
	closeAsk  = "perguntar"
	closeTray = "bandeja"
	closeStop = "parar"
	closeNow  = "fechar"
)

func prefsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "DiscordGoLiveBypass", "janela.json")
}

func loadPrefs() Prefs {
	prefs := Prefs{Theme: themeSystem, OpenDiscord: true, CloseAction: closeAsk}
	if raw, err := os.ReadFile(prefsPath()); err == nil {
		json.Unmarshal(raw, &prefs)
	}
	switch prefs.Theme {
	case themeSystem, themeLight, themeDark:
	default:
		prefs.Theme = themeSystem
	}
	switch prefs.CloseAction {
	case closeAsk, closeTray, closeStop:
	default:
		prefs.CloseAction = closeAsk
	}
	return prefs
}

// changePrefs lê, muda e grava de uma vez. A página, o menu da bandeja e o início com o
// Windows mexem nas mesmas preferências, e gravar uma cópia lida antes desfaria a mudança de
// outro.
func changePrefs(change func(*Prefs)) (Prefs, error) {
	prefsMu.Lock()
	defer prefsMu.Unlock()
	prefs := loadPrefs()
	change(&prefs)
	err := savePrefs(prefs)
	return loadPrefs(), err
}

var prefsMu sync.Mutex

// adopt traz só o que a página deixa escolher. O resto é marca interna do programa.
func (p *Prefs) adopt(chosen Prefs) {
	p.Theme, p.OpenDiscord, p.CloseAction = chosen.Theme, chosen.OpenDiscord, chosen.CloseAction
}

func savePrefs(prefs Prefs) error {
	path := prefsPath()
	if path == "" {
		return errors.New("não achei a pasta de configurações do usuário")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, raw)
}

// O tema "sistema" segue a escolha do Windows para os aplicativos, a mesma que o
// Explorador usa.
func systemPrefersLight() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	value, _, err := key.GetIntegerValue("AppsUseLightTheme")
	return err == nil && value == 1
}

func resolvedTheme(theme string) string {
	if theme == themeSystem {
		if systemPrefersLight() {
			return themeLight
		}
		return themeDark
	}
	return theme
}

// Fundo da janela antes da página carregar. Com a cor errada, quem usa o tema claro veria
// um clarão escuro a cada abertura.
func backgroundFor(theme string) *options.RGBA {
	if resolvedTheme(theme) == themeLight {
		return &options.RGBA{R: 242, G: 243, B: 245, A: 255}
	}
	return &options.RGBA{R: 26, G: 27, B: 30, A: 255}
}

func (a *App) applyTheme(theme string) {
	switch theme {
	case themeLight:
		runtime.WindowSetLightTheme(a.ctx)
	case themeDark:
		runtime.WindowSetDarkTheme(a.ctx)
	default:
		runtime.WindowSetSystemDefaultTheme(a.ctx)
	}
	bg := backgroundFor(theme)
	runtime.WindowSetBackgroundColour(a.ctx, bg.R, bg.G, bg.B, bg.A)
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	runtime.OnFileDrop(ctx, func(x, y int, paths []string) {
		if len(paths) > 0 {
			runtime.EventsEmit(ctx, "arquivo-solto", a.LerArquivo(paths[0]))
		}
	})

	closeOtherVersions()
	tray, err := startTray("DiscordGoLiveBypass", a.MostrarJanela, a.trayMenu)
	if err != nil {
		log.Printf("sem ícone na bandeja, minimizar fica como no Windows: %v", err)
	} else {
		log.Printf("ícone na bandeja pronto")
	}
	a.tray = tray
	go a.watchMinimize()

	if a.startHidden {
		a.startedFromWindows()
	}
}

// Escondida só se der para ver o ícone. Sem bandeja, ou com o serviço removido por fora e a
// entrada do Iniciar sobrando, a janela aparece, para o programa nunca rodar sem ninguém ver.
func (a *App) startedFromWindows() {
	installed, _ := serviceInstalled()
	if !installed {
		userStartup.set(false, "")
	}
	if a.tray == nil || !installed {
		a.MostrarJanela()
		return
	}
	if loadPrefs().TrayNoticeShown {
		return
	}
	if a.tray.Balloon("O DiscordGoLiveBypass está na bandeja",
		"Ele abre com o Windows e mantém o túnel do Go Live ligado. Clique no ícone para ver o painel ou mudar isso nas configurações.") {
		changePrefs(func(p *Prefs) { p.TrayNoticeShown = true })
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.clearProton()
	a.tray.Close()
}

// Minimizar manda a janela para a bandeja. O Wails não avisa quando ela é minimizada, então
// a janela é conferida em intervalos curtos, o que custa quase nada.
func (a *App) watchMinimize() {
	if a.tray == nil {
		return
	}
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		a.mu.Lock()
		hidden := a.hidden
		a.mu.Unlock()
		if !hidden && runtime.WindowIsMinimised(a.ctx) {
			runtime.WindowHide(a.ctx)
			a.mu.Lock()
			a.hidden = true
			a.mu.Unlock()
		}
	}
}

func (a *App) MostrarJanela() {
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	a.mu.Lock()
	a.hidden = false
	a.mu.Unlock()
}

func (a *App) hideToTray() {
	runtime.WindowHide(a.ctx)
	a.mu.Lock()
	a.hidden = true
	a.mu.Unlock()
}

func (a *App) quit() {
	a.mu.Lock()
	a.quitting = true
	a.mu.Unlock()
	runtime.Quit(a.ctx)
}

func configured(state AppState) bool {
	return state.ServiceRunning && state.Status != nil && state.Status.HasConf
}

// closeDecision diz o que o X faz. Sem túnel ligado não há o que perguntar nem o que
// desligar, e a janela só fecha. Com ele, vale o que a pessoa já escolheu de vez.
func closeDecision(state AppState, chosen string, hasTray bool) string {
	if !configured(state) {
		return closeNow
	}
	if chosen == closeTray && hasTray {
		return closeTray
	}
	if !state.Status.Enabled {
		return closeNow
	}
	if chosen == closeStop {
		return closeStop
	}
	return closeAsk
}

func (a *App) beforeClose(ctx context.Context) bool {
	return a.closeWith(ctx, loadPrefs().CloseAction)
}

// exitAction é a escolha do X valendo para o Sair da bandeja. Quem clica em Sair não quer ir
// para a bandeja, de onde acabou de clicar: com essa escolha guardada, a janela aparecia e
// sumia de novo, e o programa nunca fechava.
func exitAction(chosen string) string {
	if chosen == closeTray {
		return closeAsk
	}
	return chosen
}

// closeWith devolve true quando a janela continua aberta.
func (a *App) closeWith(ctx context.Context, chosen string) bool {
	a.mu.Lock()
	quitting, state, tray := a.quitting, a.last, a.tray
	a.mu.Unlock()
	if quitting {
		return false
	}

	switch closeDecision(state, chosen, tray != nil) {
	case closeNow:
		return false
	case closeTray:
		a.hideToTray()
		return true
	case closeStop:
		// A janela fecha quando o túnel terminar de desligar. Esperar aqui a deixaria travada,
		// e fechar sem esperar esconderia uma falha: o túnel continuaria ligado sem ninguém ver.
		go a.stopThenQuit(ctx)
		return true
	}
	runtime.EventsEmit(ctx, "pedido-fechar", tray != nil)
	return true
}

func (a *App) stopThenQuit(ctx context.Context) {
	a.mu.Lock()
	busy := a.stopping
	a.stopping = true
	a.mu.Unlock()
	if busy {
		return
	}
	runtime.EventsEmit(ctx, "desligando")
	err := a.PararEFechar(false)
	a.mu.Lock()
	a.stopping = false
	a.mu.Unlock()
	if err != nil {
		a.MostrarJanela()
		runtime.EventsEmit(ctx, "falha-ao-desligar", err.Error())
	}
}

// stopTunnel desliga o túnel. Sem serviço no ar não há túnel para desligar.
func stopTunnel(call func(ipcRequest, time.Duration) (ipcResponse, error)) error {
	_, err := call(ipcRequest{Cmd: cmdDisable}, 30*time.Second)
	if errors.Is(err, errServiceAbsent) {
		return nil
	}
	return err
}

// Respostas da pergunta do X. Com "lembrar", a escolha vira o padrão e a pergunta some;
// ela pode ser trocada de novo nas preferências.
func (a *App) FecharParaBandeja(lembrar bool) {
	if lembrar {
		changePrefs(func(p *Prefs) { p.CloseAction = closeTray })
	}
	a.hideToTray()
}

func (a *App) PararEFechar(lembrar bool) error {
	if lembrar {
		changePrefs(func(p *Prefs) { p.CloseAction = closeStop })
	}
	if err := stopTunnel(callService); err != nil {
		return err
	}
	a.quit()
	return nil
}

// Sair, no menu da bandeja, faz a mesma pergunta que o X, com a janela à mostra.
func (a *App) Sair() {
	a.MostrarJanela()
	if !a.closeWith(a.ctx, exitAction(loadPrefs().CloseAction)) {
		a.quit()
	}
}

func stateLabel(state AppState) string {
	if state.Status == nil || !state.Status.HasConf {
		return "não configurado"
	}
	switch state.Status.State {
	case stateOn:
		if len(state.Status.Outside) > 0 {
			return "reinicie o " + state.Status.Outside[0]
		}
		return "Go Live liberado"
	case stateConnecting:
		return "conectando"
	case stateNoServer:
		return "servidor sem resposta"
	case stateOff:
		return "túnel desligado"
	}
	return "erro no túnel"
}

func (a *App) trayMenu() []trayItem {
	a.mu.Lock()
	state := a.last
	a.mu.Unlock()

	items := []trayItem{{Label: "Abrir o painel", Action: a.MostrarJanela, Default: true}}
	if state.Discord != "" {
		items = append(items, trayItem{Label: "Abrir o " + state.Discord, Action: func() { a.AbrirDiscord() }})
	}
	if state.Status != nil && state.Status.HasConf {
		items = append(items, trayItem{})
		if state.Status.Enabled {
			items = append(items, trayItem{Label: "Desligar o túnel", Action: func() { a.Desligar(); a.notifyPage() }})
		} else {
			items = append(items, trayItem{Label: "Ligar o túnel", Action: func() { a.Ligar(); a.notifyPage() }})
		}
	}
	return append(items, trayItem{}, trayItem{Label: "Sair", Action: a.Sair})
}

func (a *App) notifyPage() { runtime.EventsEmit(a.ctx, "atualizar") }

// Consulta com o mínimo de permissão: qualquer usuário pode perguntar se o serviço existe
// e se está rodando, sem administrador.
func serviceInstalled() (installed, running bool) {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false, false
	}
	defer windows.CloseServiceHandle(manager)

	name, _ := windows.UTF16PtrFromString(serviceName)
	service, err := windows.OpenService(manager, name, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false, false
	}
	defer windows.CloseServiceHandle(service)

	var status windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(service, &status); err != nil {
		return true, false
	}
	return true, status.CurrentState == windows.SERVICE_RUNNING
}

// Sem iniciar com o Windows, o serviço fica parado até a pessoa abrir o programa. A
// instalação deu ao dono o direito de iniciá-lo, então a janela faz isso sem administrador.
func startInstalledService() error {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(manager)

	name, _ := windows.UTF16PtrFromString(serviceName)
	service, err := windows.OpenService(manager, name, windows.SERVICE_START|windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(service)
	if err := windows.StartService(service, 0, nil); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return err
	}
	return waitService(15 * time.Second)
}

// Só na primeira consulta da janela: depois disso, um serviço parado é coisa de uma
// atualização em andamento ou de alguém que o parou de propósito, e o aviso da página cuida.
func (a *App) firstStart() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	tried := a.startTried
	a.startTried = true
	return !tried
}

// syncStartup acerta, uma vez por abertura, o tipo de início do serviço com a entrada do
// Iniciar do Windows. Devolve true quando mudou o serviço e o status precisa ser lido de novo.
func (a *App) syncStartup(serviceAutomatic bool) bool {
	a.startupMu.Lock()
	defer a.startupMu.Unlock()
	if a.startupSynced {
		return false
	}
	a.startupSynced = true

	exists, approved := userStartup.state()
	want := wantStartup(serviceAutomatic, exists, approved)
	changed := false
	if want != serviceAutomatic {
		if _, err := callService(ipcRequest{Cmd: cmdSetAutostart, Autostart: want}, 10*time.Second); err != nil {
			log.Printf("acertando o início com o Windows: %v", err)
			return false
		}
		log.Printf("a entrada do Iniciar foi desligada por fora, o serviço deixa de iniciar com o Windows")
		changed = true
	}
	if err := userStartup.set(want, installedExe()); err != nil {
		log.Printf("entrada do Iniciar do Windows: %v", err)
	}
	return changed
}

func (a *App) applyStartup(on bool) error {
	a.startupMu.Lock()
	defer a.startupMu.Unlock()
	a.startupSynced = true
	if _, err := callService(ipcRequest{Cmd: cmdSetAutostart, Autostart: on}, 10*time.Second); err != nil {
		return err
	}
	if err := userStartup.set(on, installedExe()); err != nil {
		return fmt.Errorf("o serviço mudou, mas não consegui mexer no Iniciar do Windows: %v", err)
	}
	return nil
}

func (a *App) Estado() AppState {
	state := AppState{Version: version, DiscordOpen: []string{}}
	state.Installed, state.ServiceRunning = serviceInstalled()
	if state.Installed && !state.ServiceRunning && a.firstStart() {
		if err := startInstalledService(); err != nil {
			log.Printf("não consegui iniciar o serviço: %v", err)
		}
		state.Installed, state.ServiceRunning = serviceInstalled()
	}
	if state.ServiceRunning {
		resp, err := callService(ipcRequest{Cmd: cmdStatus}, 5*time.Second)
		if err == nil && !newerThan(parseVersion(version), parseVersion(resp.Status.Version)) &&
			resp.Status.Autostart != nil && a.syncStartup(*resp.Status.Autostart) {
			resp, err = callService(ipcRequest{Cmd: cmdStatus}, 5*time.Second)
		}
		if err != nil {
			state.Error = err.Error()
		} else {
			status := resp.Status
			state.Status = &status
			state.NeedsUpdate = newerThan(parseVersion(version), parseVersion(status.Version))
		}
	}
	for _, channel := range RunningChannels() {
		state.DiscordOpen = append(state.DiscordOpen, channel.Friendly)
	}
	if channel, err := discordToOpen(); err == nil {
		state.Discord = channel.Friendly
	}

	a.mu.Lock()
	a.last = state
	a.mu.Unlock()
	if a.tray != nil {
		a.tray.SetTip("DiscordGoLiveBypass: " + stateLabel(state))
	}
	return state
}

func (a *App) Preferencias() Prefs { return loadPrefs() }

func (a *App) SalvarPreferencias(novas Prefs) (Prefs, error) {
	prefs, err := changePrefs(func(p *Prefs) { p.adopt(novas) })
	if err == nil {
		a.applyTheme(prefs.Theme)
	}
	return prefs, err
}

func (a *App) LerArquivo(path string) ConfInfo {
	info := ConfInfo{Path: path, Name: filepath.Base(path), Origin: "escolhido"}
	if stat, err := os.Stat(path); err == nil {
		info.Modified = stat.ModTime().Format("02/01 15:04")
	}
	summary, err := ValidateConf(path)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	info.Server, info.Endpoint = summary.Server, summary.Endpoint
	return info
}

// Candidatos são os arquivos que a pessoa provavelmente quer: o que a 2.0 guardou e os
// .conf de WireGuard recém-baixados. Só entram os que passam na validação.
func (a *App) Candidatos() []ConfInfo {
	list := []ConfInfo{}
	if info, ok := a.pendingProton(); ok {
		list = append(list, info)
	}
	seen := map[string]bool{}
	add := func(path, origin string) {
		key := strings.ToLower(path)
		if seen[key] {
			return
		}
		seen[key] = true
		if info := a.LerArquivo(path); info.Error == "" {
			info.Origin = origin
			list = append(list, info)
		}
	}

	if old, err := storedConfPath(); err == nil {
		if _, err := os.Stat(old); err == nil {
			add(old, "2.0")
		}
	}
	for _, candidate := range findConfCandidates([]string{downloadsDir(), exeDir()}) {
		add(candidate.Path, "downloads")
	}
	return list
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}

func (a *App) EscolherArquivo() ConfInfo {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Escolha o arquivo da VPN",
		DefaultDirectory: downloadsDir(),
		Filters:          []runtime.FileFilter{{DisplayName: "Configuração WireGuard (*.conf)", Pattern: "*.conf"}},
	})
	if err != nil || path == "" {
		return ConfInfo{}
	}
	return a.LerArquivo(path)
}

// O serviço acabou de subir e o canal dele leva um instante para aparecer.
func waitService(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		_, err := callService(ipcRequest{Cmd: cmdStatus}, 5*time.Second)
		if err == nil || !errors.Is(err, errServiceAbsent) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func (a *App) install() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	owner := currentUserSID()
	result, err := listenResult(owner)
	if err != nil {
		return fmt.Errorf("não consegui preparar a instalação: %v", err)
	}
	defer result.Close()

	code, err := runElevated(exe, []string{"-install", "-owner", owner, "-result", result.Path})
	if errors.Is(err, errElevationDenied) {
		return errors.New("sem a permissão de administrador o Windows não deixa instalar o serviço do túnel. Clique de novo e responda Sim no aviso")
	}
	if err != nil {
		return fmt.Errorf("não consegui pedir a permissão de administrador: %v", err)
	}
	if err := result.outcome(code); err != nil {
		return err
	}
	return waitService(15 * time.Second)
}

func (a *App) sendConf(path string) error {
	if path == "" {
		return nil
	}
	if path == protonConfPath {
		text, ok := a.protonConfText()
		if !ok {
			return errors.New("o arquivo gerado pelo Proton não está mais na memória, gere de novo")
		}
		if _, err := callService(ipcRequest{Cmd: cmdSetConf, Conf: text}, 30*time.Second); err != nil {
			return err
		}
		a.forgetProtonConf()
		return nil
	}
	text, err := readConfFile(path)
	if err != nil {
		return err
	}
	_, err = callService(ipcRequest{Cmd: cmdSetConf, Conf: text}, 30*time.Second)
	return err
}

// Ativar instala o serviço na primeira vez, ou quando esta janela é de uma versão mais nova
// que a instalada, entrega o arquivo da VPN, liga o túnel e grava a escolha de iniciar com o
// Windows, que a pessoa viu marcada ao lado do botão.
func (a *App) Ativar(path string, iniciar bool) (AppState, error) {
	state := a.Estado()
	if !state.ServiceRunning || state.NeedsUpdate {
		if err := a.install(); err != nil {
			return a.Estado(), err
		}
	}
	if err := a.sendConf(path); err != nil {
		return a.Estado(), err
	}
	if _, err := callService(ipcRequest{Cmd: cmdEnable}, 30*time.Second); err != nil {
		return a.Estado(), err
	}
	if err := a.applyStartup(iniciar); err != nil {
		return a.Estado(), err
	}
	return a.Estado(), nil
}

func (a *App) IniciarComWindows(ligar bool) (AppState, error) {
	err := a.applyStartup(ligar)
	return a.Estado(), err
}

func (a *App) Ligar() (AppState, error) {
	_, err := callService(ipcRequest{Cmd: cmdEnable}, 30*time.Second)
	return a.Estado(), err
}

func (a *App) Desligar() (AppState, error) {
	_, err := callService(ipcRequest{Cmd: cmdDisable}, 30*time.Second)
	return a.Estado(), err
}

func (a *App) TrocarModo(modo string) (AppState, error) {
	_, err := callService(ipcRequest{Cmd: cmdSetMode, Mode: modo}, 10*time.Second)
	return a.Estado(), err
}

func (a *App) TrocarArquivo(path string) (AppState, error) {
	err := a.sendConf(path)
	return a.Estado(), err
}

func (a *App) Atualizar() (AppState, error) {
	err := a.install()
	return a.Estado(), err
}

func (a *App) ConferirSaida() (ExitResult, error) {
	exit, err := CheckExit(10 * time.Second)
	if err != nil {
		return ExitResult{}, errors.New(DescribeNetwork(err))
	}
	return exitResult(exit), nil
}

// exitResult deixa de fora o IP de quem ainda aparece no Brasil: é o da própria pessoa, e a
// janela costuma ir em print para uma issue pública.
func exitResult(exit exitInfo) ExitResult {
	result := ExitResult{
		Country: exit.Country,
		Label:   CountryLabel(exit.Country),
		Ms:      exit.Latency.Milliseconds(),
		Blocked: exit.Country == "BR",
	}
	if !result.Blocked {
		result.IP = exit.IP
	}
	return result
}

// Com o túnel sempre ligado, abrir o Discord é só abrir: ele já nasce passando pelo túnel.
// Se ele já estiver aberto, abrir de novo traz a janela dele para a frente.
func (a *App) AbrirDiscord() (string, error) {
	channel, err := discordToOpen()
	if err != nil {
		return "", err
	}
	return channel.Friendly, Launch(channel)
}

// O Discord que ficou fora do túnel mantém as conexões que já tinha pela rota antiga até
// reconectar sozinho. Reiniciar faz tudo passar pelo túnel na hora. Outro Discord aberto, que
// já está dentro, continua como está.
func (a *App) ReiniciarDiscord() ([]string, error) {
	var restarted []string
	resp, err := callService(ipcRequest{Cmd: cmdStatus}, 5*time.Second)
	if err != nil {
		return nil, err
	}
	for _, channel := range RunningChannels() {
		if !contains(resp.Status.Outside, channel.Friendly) {
			continue
		}
		// Antes de fechar, a certeza de que dá para abrir de novo.
		if _, _, err := launchTarget(channel); err != nil {
			return restarted, err
		}
		if err := Terminate(channel); err != nil {
			return restarted, fmt.Errorf("não consegui fechar o %s: %v", channel.Friendly, err)
		}
		for i := 0; i < 25 && IsRunning(channel); i++ {
			time.Sleep(200 * time.Millisecond)
		}
		// O Windows demora um pouco para soltar a trava de instância única. Abrir em cima
		// disso faz o processo novo se achar duplicado e sair sozinho.
		time.Sleep(2 * time.Second)
		if err := Launch(channel); err != nil {
			return restarted, err
		}
		restarted = append(restarted, channel.Friendly)
	}
	return restarted, nil
}

func (a *App) VersaoNova() string { return NewerRelease() }

func (a *App) AbrirProton()  { runtime.BrowserOpenURL(a.ctx, protonDownloads) }
func (a *App) AbrirAjuda()   { runtime.BrowserOpenURL(a.ctx, helpURL) }
func (a *App) AbrirRelease() { runtime.BrowserOpenURL(a.ctx, releasesPage) }

// A remoção roda elevada e espera esta janela fechar antes de começar.
func (a *App) Desinstalar() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	err = startElevated(exe, []string{"-uninstall", "-wait-pid", fmt.Sprint(os.Getpid())})
	if errors.Is(err, errElevationDenied) {
		return errors.New("sem a permissão de administrador o Windows não deixa remover o serviço")
	}
	if err != nil {
		return err
	}
	// A remoção roda como administrador, que pode ser outra conta: a entrada do Iniciar,
	// que fica no registro desta pessoa, sai daqui mesmo.
	if err := userStartup.set(false, ""); err != nil {
		log.Printf("entrada do Iniciar do Windows: %v", err)
	}
	removeUserFiles()
	a.quit()
	return nil
}

// removeUserFiles apaga o que é desta pessoa: as escolhas da janela, o registro dela, a página
// de verificação do Proton e o arquivo da VPN que a 2.0 guardava, com a chave. A remoção
// elevada não mexe aqui, porque pode estar rodando em outra conta.
func removeUserFiles() {
	log.SetOutput(io.Discard)
	if guiLog != nil {
		guiLog.Close()
	}
	if path := prefsPath(); path != "" {
		os.RemoveAll(filepath.Dir(path))
	}
	if dir, err := dataDir(); err == nil {
		os.RemoveAll(dir)
	}
}

var guiLog *os.File

// O registro da janela fica na pasta do usuário, ao lado das preferências: é o que dá para
// pedir num relato quando algo da janela falha, já que ela não tem console.
func openGUILog() {
	path := prefsPath()
	if path == "" {
		return
	}
	logPath := filepath.Join(filepath.Dir(path), "janela.log")
	os.MkdirAll(filepath.Dir(logPath), 0o700)
	if info, err := os.Stat(logPath); err == nil && info.Size() > maxLogBytes {
		os.Rename(logPath, logPath+".1")
	}
	if file, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		guiLog = file
		log.SetOutput(file)
		log.SetFlags(log.Ldate | log.Ltime)
	}
}

func runGUI(startHidden bool) error {
	openGUILog()
	log.Printf("janela iniciando, versão %s", version)
	app := &App{startHidden: startHidden, hidden: startHidden}
	assets, err := fs.Sub(frontendFiles, "frontend")
	if err != nil {
		return err
	}

	prefs := loadPrefs()
	theme := winopts.SystemDefault
	switch prefs.Theme {
	case themeLight:
		theme = winopts.Light
	case themeDark:
		theme = winopts.Dark
	}

	return wails.Run(&options.App{
		Title:            "DiscordGoLiveBypass",
		Width:            940,
		Height:           720,
		MinWidth:         800,
		MinHeight:        600,
		StartHidden:      startHidden,
		BackgroundColour: backgroundFor(prefs.Theme),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			// Com a versão no nome, abrir a mais nova não cai na janela da antiga, que ficava na
			// bandeja e escondia o botão de atualizar.
			UniqueId:               "c6b0c3d6-0f63-4d64-9d1c-discordgolivebypass-" + version,
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { app.MostrarJanela() },
		},
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		Windows:     &winopts.Options{Theme: theme},
	})
}

func messageBox(title, text string, icon uint32) {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	windows.MessageBox(0, m, t, windows.MB_OK|icon)
}
