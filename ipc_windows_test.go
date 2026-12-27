//go:build windows

package main

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/ipc/namedpipe"
)

// A pessoa conversa com o serviço, mas um programa rodando como ela não pode abrir outra ponta
// do canal e receber a chave da VPN no lugar dele.
//
// O teste cria a ponta do servidor à mão, uma só. A biblioteca abre outra a cada conexão, o que
// o sistema pode fazer e quem roda o teste, com a permissão da pessoa, não.
func TestCanalNaoAceitaOutroServidor(t *testing.T) {
	sd, err := windows.SecurityDescriptorFromString("D:P" + clientACE(currentUserSID()))
	if err != nil {
		t.Fatal(err)
	}
	path := `\\.\pipe\DGLB-teste-` + rand.Text()
	name, _ := windows.UTF16PtrFromString(path)
	open := func(flags uint32, sa *windows.SecurityAttributes) (windows.Handle, error) {
		return windows.CreateNamedPipe(name, windows.PIPE_ACCESS_DUPLEX|flags, windows.PIPE_TYPE_BYTE, windows.PIPE_UNLIMITED_INSTANCES, 4096, 4096, 0, sa)
	}
	server, err := open(windows.FILE_FLAG_FIRST_PIPE_INSTANCE, &windows.SecurityAttributes{
		Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(server)

	impostor, err := open(0, nil)
	if err == nil {
		windows.CloseHandle(impostor)
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Errorf("outra ponta do canal: %v, queria acesso negado", err)
	}

	conn, err := namedpipe.DialTimeout(path, 2*time.Second)
	if err != nil {
		t.Fatalf("a janela não conecta mais: %v", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write([]byte("pedido")); err != nil {
		t.Fatal(err)
	}
	buffer := make([]byte, 16)
	if n, err := windows.Read(server, buffer); err != nil || string(buffer[:n]) != "pedido" {
		t.Errorf("o serviço leu %q, %v", buffer[:max(n, 0)], err)
	}
	if _, err := windows.Write(server, []byte("resposta")); err != nil {
		t.Fatal(err)
	}
	if n, err := conn.Read(buffer); err != nil || string(buffer[:n]) != "resposta" {
		t.Errorf("a janela leu %q, %v", buffer[:n], err)
	}
}
