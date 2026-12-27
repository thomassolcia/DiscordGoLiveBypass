//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

// A página de verificação do Proton foi feita para rodar também dentro de um WebView2:
// quando a pessoa termina o CAPTCHA, ou digita o código que recebeu, ela mesma avisa o
// Proton e conta para o programa com chrome.webview.postMessage. Ela abre numa janela
// própria, com um WebView2 só dela, num processo separado: a biblioteca do WebView2 encerra
// o processo inteiro em qualquer erro, e assim só a janelinha cai, nunca a principal.

const (
	wmSize             = 0x0005
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	smCxScreen         = 0
	smCyScreen         = 1
)

var procGetDpiForSystem = user32.NewProc("GetDpiForSystem")

// A página manda objetos, e a biblioteca só aceita texto: um objeto derrubaria o
// processo. Antes de qualquer script da página, o envio passa a converter tudo em JSON.
const verificationBridge = `(() => {
  const w = window.chrome && window.chrome.webview;
  if (!w) return;
  const post = w.postMessage.bind(w);
  w.postMessage = (m) => post(typeof m === 'string' ? m : JSON.stringify(m));
})();`

type verificationWindow struct {
	wnd      uintptr
	chromium *edge.Chromium
	done     bool
}

var errVerificationClosed = errors.New("a verificação foi fechada antes de terminar")

var activeVerification *verificationWindow

var verificationWndProc = windows.NewCallback(func(wnd, message, wParam, lParam uintptr) uintptr {
	c := activeVerification
	switch {
	case c == nil:
	case message == wmSize && c.chromium != nil:
		c.chromium.Resize()
		return 0
	case message == wmClose:
		procDestroyWindow.Call(wnd)
		return 0
	case message == wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	result, _, _ := procDefWindowProcW.Call(wnd, message, wParam, lParam)
	return result
})

// O que a página conta enquanto roda. Tamanho e carregamento não interessam aqui.
const (
	verificationPending = iota
	verificationDone
	verificationCancelled
)

func readVerificationMessage(raw string) int {
	var message struct {
		Type string `json:"type"`
	}
	if json.Unmarshal([]byte(raw), &message) != nil {
		return verificationPending
	}
	switch message.Type {
	case "HUMAN_VERIFICATION_SUCCESS":
		return verificationDone
	case "CLOSE":
		return verificationCancelled
	}
	return verificationPending
}

// runVerificationWindow é o modo -verificacao: mostra a página e volta sem erro quando ela
// diz que a pessoa terminou.
func runVerificationWindow(pageURL string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	c := &verificationWindow{}
	activeVerification = c

	var module windows.Handle
	windows.GetModuleHandleEx(0, nil, &module)
	className, _ := windows.UTF16PtrFromString("DiscordGoLiveBypassVerificacao")
	title, _ := windows.UTF16PtrFromString("Verificação do Proton")
	class := wndClassEx{WndProc: verificationWndProc, Instance: uintptr(module), ClassName: className, Icon: loadAppIcon(), IconSm: loadAppIcon()}
	class.Size = uint32(unsafe.Sizeof(class))
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&class))); atom == 0 && !errors.Is(err, windows.ERROR_CLASS_ALREADY_EXISTS) {
		return err
	}

	dpi, _, _ := procGetDpiForSystem.Call()
	if dpi == 0 {
		dpi = 96
	}
	width, height := 460*dpi/96, 640*dpi/96
	screenW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	screenH, _, _ := procGetSystemMetrics.Call(smCyScreen)
	x, y := (screenW-width)/2, (screenH-height)/2

	wnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)),
		wsOverlappedWindow|wsVisible, x, y, width, height, 0, 0, uintptr(module), 0)
	if wnd == 0 {
		return err
	}
	c.wnd = wnd
	procSetForegroundWindow.Call(wnd)

	chromium := edge.NewChromium()
	if dir, err := dataDir(); err == nil {
		chromium.DataPath = filepath.Join(dir, "verificacao")
	}
	chromium.MessageCallback = func(message string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		switch readVerificationMessage(message) {
		case verificationDone:
			c.done = true
		case verificationCancelled:
		default:
			return
		}
		procPostMessageW.Call(c.wnd, wmClose, 0, 0)
	}
	if !chromium.Embed(wnd) {
		return errors.New("o navegador embutido do Windows não abriu")
	}
	c.chromium = chromium
	chromium.Init(verificationBridge)
	chromium.Resize()
	chromium.Navigate(pageURL)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	if !c.done {
		return errVerificationClosed
	}
	return nil
}

// solveVerification abre a janelinha num processo separado e espera a pessoa terminar. O
// motivo de uma falha volta pela saída do processo, sem passar por arquivo nenhum.
func solveVerification(ctx context.Context, pending *ProtonVerification) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, exe, "-verificacao", pending.URL).Output()
	switch {
	case ctx.Err() != nil:
		return errors.New("a verificação do Proton demorou demais")
	case err == nil:
		return nil
	case len(out) > 0:
		return errors.New(strings.TrimSpace(string(out)))
	}
	return errors.New("a janela da verificação fechou sem resposta")
}

func verificationExit(out io.Writer, err error) int {
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	return 0
}
