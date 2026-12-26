//go:build windows

package main

import (
	"errors"
	"flag"
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// onlySystemDLLs vale para os modos com administrador. O executável costuma estar em Downloads,
// e uma DLL deixada ali por outro programa, com o nome de uma do Windows, seria carregada com
// os mesmos direitos.
func onlySystemDLLs() {
	windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
}

// Um executável só, com vários papéis: a janela, que é o padrão, e os modos internos que
// ela chama, o serviço, a instalação, a remoção e a verificação do Proton. Opções
// desconhecidas, como o -force de um atalho da 2.0, não impedem nada: a janela abre do
// mesmo jeito.
func main() {
	flags := flag.NewFlagSet("DiscordGoLiveBypass", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	service := flags.Bool("service", false, "")
	install := flags.Bool("install", false, "")
	uninstall := flags.Bool("uninstall", false, "")
	owner := flags.String("owner", "", "")
	result := flags.String("result", "", "")
	waitPID := flags.Int("wait-pid", 0, "")
	verification := flags.String("verificacao", "", "")
	tray := flags.Bool("bandeja", false, "")
	if err := flags.Parse(os.Args[1:]); err != nil {
		*service, *install, *uninstall, *verification = false, false, false, ""
	}

	switch {
	case *verification != "":
		// Só abre a página de verificação do próprio Proton, nunca um endereço qualquer.
		if !validVerificationURL(*verification) {
			os.Exit(verificationExit(os.Stdout, errors.New("endereço de verificação inesperado")))
		}
		os.Exit(verificationExit(os.Stdout, runVerificationWindow(*verification)))
	case *service:
		if err := runService(); err != nil {
			os.Exit(1)
		}
	case *install:
		onlySystemDLLs()
		os.Exit(reportResult(*result, installService(*owner)))
	case *uninstall:
		onlySystemDLLs()
		handedOver, err := uninstallService(*waitPID)
		switch {
		case err != nil:
			messageBox("DiscordGoLiveBypass", "Não consegui remover tudo: "+err.Error(), windows.MB_ICONERROR)
			os.Exit(1)
		case !handedOver:
			messageBox("DiscordGoLiveBypass", "O DiscordGoLiveBypass foi removido. O Discord volta a sair pela sua conexão normal.", windows.MB_ICONINFORMATION)
		}
	default:
		if err := runGUI(*tray); err != nil {
			messageBox("DiscordGoLiveBypass", "A janela não abriu: "+err.Error(), windows.MB_ICONERROR)
			os.Exit(1)
		}
	}
}
