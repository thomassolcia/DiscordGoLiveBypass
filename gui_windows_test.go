//go:build windows

package main

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// A página guarda uma cópia das preferências e grava a cópia inteira de volta. O aviso da
// bandeja, marcado por outro caminho nesse meio-tempo, voltava a aparecer.
func TestSalvarPreferenciasNaoApagaOAvisoDaBandeja(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	if _, err := changePrefs(func(p *Prefs) { p.TrayNoticeShown = true }); err != nil {
		t.Fatal(err)
	}
	daPagina := Prefs{Theme: themeLight, OpenDiscord: true, CloseAction: closeAsk}
	prefs, err := changePrefs(func(p *Prefs) { p.adopt(daPagina) })
	if err != nil || !prefs.TrayNoticeShown || prefs.Theme != themeLight {
		t.Errorf("prefs = %+v, %v", prefs, err)
	}

	// Valor que não existe volta ao padrão, e não fica guardado para sempre.
	prefs, _ = changePrefs(func(p *Prefs) { p.CloseAction = "explodir" })
	if prefs.CloseAction != closeAsk {
		t.Errorf("ao_fechar = %q", prefs.CloseAction)
	}
}

func TestPreferenciasMudadasAoMesmoTempo(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	var wg sync.WaitGroup
	for _, change := range []func(*Prefs){
		func(p *Prefs) { p.Theme = themeDark },
		func(p *Prefs) { p.OpenDiscord = false },
		func(p *Prefs) { p.CloseAction = closeTray },
		func(p *Prefs) { p.TrayNoticeShown = true },
	} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := changePrefs(change); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got, want := loadPrefs(), (Prefs{Theme: themeDark, CloseAction: closeTray, TrayNoticeShown: true}); got != want {
		t.Errorf("prefs = %+v, queria %+v", got, want)
	}
}

// Fechar desligando o túnel: sem serviço não há o que desligar, e qualquer outra falha
// precisa segurar a janela aberta.
func TestStopTunnel(t *testing.T) {
	recusou := errors.New("acesso negado")
	for name, c := range map[string]struct{ veio, quer error }{
		"desligou":      {nil, nil},
		"sem serviço":   {errServiceAbsent, nil},
		"não conseguiu": {recusou, recusou},
	} {
		err := stopTunnel(func(req ipcRequest, _ time.Duration) (ipcResponse, error) {
			if req.Cmd != cmdDisable {
				t.Errorf("mandou %q", req.Cmd)
			}
			return ipcResponse{}, c.veio
		})
		if !errors.Is(err, c.quer) {
			t.Errorf("%s: %v, queria %v", name, err, c.quer)
		}
	}
}

// Com o túnel desligado, o X perguntava se era para desligar o túnel.
func TestCloseDecision(t *testing.T) {
	estado := func(temConf, ligado bool) AppState {
		return AppState{ServiceRunning: true, Status: &ServiceStatus{HasConf: temConf, Enabled: ligado}}
	}
	for name, c := range map[string]struct {
		state  AppState
		chosen string
		tray   bool
		espera string
	}{
		"nada instalado":                    {AppState{}, closeTray, true, closeNow},
		"sem arquivo":                       {estado(false, false), closeAsk, true, closeNow},
		"ligado, sem escolha":               {estado(true, true), closeAsk, true, closeAsk},
		"ligado, desligar sempre":           {estado(true, true), closeStop, true, closeStop},
		"ligado, bandeja sempre":            {estado(true, true), closeTray, true, closeTray},
		"bandeja sempre, mas sem bandeja":   {estado(true, true), closeTray, false, closeAsk},
		"desligado, sem escolha":            {estado(true, false), closeAsk, true, closeNow},
		"desligado, desligar sempre":        {estado(true, false), closeStop, true, closeNow},
		"desligado, bandeja sempre":         {estado(true, false), closeTray, true, closeTray},
		"desligado, bandeja que não existe": {estado(true, false), closeTray, false, closeNow},
	} {
		if got := closeDecision(c.state, c.chosen, c.tray); got != c.espera {
			t.Errorf("%s: %s, queria %s", name, got, c.espera)
		}
	}
}
