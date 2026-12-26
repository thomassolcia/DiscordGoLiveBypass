//go:build windows

package main

import (
	"encoding/binary"
	"net/netip"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// O Discord que já estava conectado quando as rotas entraram continua pela conexão antiga, e
// o Go Live segue bloqueado mesmo com o túnel perfeito. Acontece ao ligar o túnel com ele
// aberto, ao trocar de servidor, quando o servidor cai e volta e no login do Windows, se o
// Discord abrir antes do primeiro handshake. Em vez de adivinhar por horário, a resposta sai
// das conexões que ele tem agora: um endereço do gateway ou da API falando por fora do
// adaptador é Discord fora do túnel.

var procGetExtendedTcpTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

type tcpConn struct {
	pid           uint32
	local, remote netip.Addr
}

// discordOutside diz quais Discords têm conexão com control, os endereços do gateway e da
// API, sem ser pelos endereços do túnel.
func discordOutside(conns []tcpConn, owners map[uint32]string, control []netip.Prefix, tunnel []netip.Addr) []string {
	outside := map[string]bool{}
	for _, conn := range conns {
		if name := owners[conn.pid]; name != "" && covered(control, conn.remote) && !contains(tunnel, conn.local) {
			outside[name] = true
		}
	}
	var names []string
	for _, key := range channelOrder {
		if outside[channels[key].Friendly] {
			names = append(names, channels[key].Friendly)
		}
	}
	return names
}

// tcpConnections lista as conexões IPv4 abertas. O gateway do Discord não tem IPv6.
func tcpConnections() []tcpConn {
	const (
		ownerPidConnections = 4
		established         = 5
	)
	var size uint32
	procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, windows.AF_INET, ownerPidConnections, 0)
	for range 4 {
		// A tabela cresce entre uma chamada e outra.
		size += 4096
		buffer := make([]byte, size)
		status, _, _ := procGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)), 0,
			windows.AF_INET, ownerPidConnections, 0)
		if windows.Errno(status) == windows.ERROR_INSUFFICIENT_BUFFER {
			continue
		}
		if status != 0 {
			return nil
		}
		return parseTCPTable(buffer, established)
	}
	return nil
}

// Cada linha da MIB_TCPTABLE_OWNER_PID são seis números de 32 bits: estado, endereço e porta
// daqui, endereço e porta de lá e o processo.
func parseTCPTable(table []byte, state uint32) []tcpConn {
	const row = 24
	if len(table) < 4 {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(table))
	table = table[4:]
	var conns []tcpConn
	for i := 0; i < count && len(table) >= row; i++ {
		if binary.LittleEndian.Uint32(table) == state {
			conns = append(conns, tcpConn{
				local:  netip.AddrFrom4([4]byte(table[4:8])),
				remote: netip.AddrFrom4([4]byte(table[12:16])),
				pid:    binary.LittleEndian.Uint32(table[20:]),
			})
		}
		table = table[row:]
	}
	return conns
}

func discordProcesses() map[uint32]string {
	owners := map[uint32]string{}
	eachProcess(func(entry *windows.ProcessEntry32) bool {
		name := windows.UTF16ToString(entry.ExeFile[:])
		for _, channel := range channels {
			if strings.EqualFold(name, channel.Binary) {
				owners[entry.ProcessID] = channel.Friendly
			}
		}
		return true
	})
	return owners
}
