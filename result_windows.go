//go:build windows

package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/ipc/namedpipe"
)

// O processo elevado não tem como devolver texto para a janela além do código de saída, então
// o motivo de uma falha volta por um canal que a janela abre antes de pedir a permissão. Já
// foi um arquivo na pasta temporária, mas aí um administrador escrevia num caminho em que
// qualquer programa da pessoa podia pôr um atalho para outro lugar.
const resultPipePrefix = `\\.\pipe\DiscordGoLiveBypass-resultado-`

type elevatedResult struct {
	Path     string
	listener net.Listener
	messages chan string
}

type resultMessage struct {
	Error string `json:"error"`
}

func listenResult(userSID string) (*elevatedResult, error) {
	sid, err := windows.StringToSid(userSID)
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + sid.String() + ")")
	if err != nil {
		return nil, err
	}
	r := &elevatedResult{Path: resultPipePrefix + rand.Text(), messages: make(chan string, 1)}
	r.listener, err = (&namedpipe.ListenConfig{SecurityDescriptor: sd}).Listen(r.Path)
	if err != nil {
		return nil, err
	}
	go func() {
		conn, err := r.listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(10 * time.Second))
		var message resultMessage
		if readMessage(conn, &message) == nil {
			r.messages <- message.Error
		}
	}()
	return r, nil
}

// outcome junta o que o processo disse com o código de saída dele. Só vale depois de ele
// terminar.
func (r *elevatedResult) outcome(code uint32) error {
	select {
	case message := <-r.messages:
		if message != "" {
			return errors.New(message)
		}
	case <-time.After(2 * time.Second):
	}
	if code != 0 {
		return fmt.Errorf("a instalação terminou com o código %d", code)
	}
	return nil
}

func (r *elevatedResult) Close() { r.listener.Close() }

// reportResult é o lado elevado. Só escreve num canal deste programa, nunca num caminho
// qualquer que alguém tenha posto na linha de comando.
func reportResult(path string, err error) int {
	message := resultMessage{}
	if err != nil {
		message.Error = err.Error()
	}
	if strings.HasPrefix(path, resultPipePrefix) {
		if conn, dialErr := namedpipe.DialTimeout(path, 2*time.Second); dialErr == nil {
			conn.SetDeadline(time.Now().Add(5 * time.Second))
			writeMessage(conn, message)
			conn.Close()
		}
	}
	if err != nil {
		return 1
	}
	return 0
}
