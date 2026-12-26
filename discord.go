package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Channel struct {
	Key      string
	Folder   string
	Binary   string
	Friendly string
}

var channels = map[string]Channel{
	"stable": {"stable", "Discord", "Discord.exe", "Discord"},
	"ptb":    {"ptb", "DiscordPTB", "DiscordPTB.exe", "Discord PTB"},
	"canary": {"canary", "DiscordCanary", "DiscordCanary.exe", "Discord Canary"},
}

var channelOrder = []string{"stable", "ptb", "canary"}

// channelOfLog acha o canal pela pasta em que o registro mora: %APPDATA%\discordptb no cliente
// antigo e %LOCALAPPDATA%\DiscordPTB no Phoenix.
func channelOfLog(path string) Channel {
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		for _, channel := range channels {
			if strings.EqualFold(filepath.Base(dir), channel.Folder) {
				return channel
			}
		}
	}
	return Channel{}
}

// Ordenar as pastas como texto colocaria app-1.0.998 na frente de app-1.0.9184, e o
// launcher abriria uma versão que o updater já aposentou.
func versionOf(name string) []int {
	raw := strings.TrimPrefix(strings.TrimPrefix(name, "app-"), "phoenix-")
	var parts []int
	for _, piece := range strings.Split(raw, ".") {
		number, err := strconv.Atoi(piece)
		if err != nil {
			return nil
		}
		parts = append(parts, number)
	}
	return parts
}

func newerThan(a, b []int) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return len(a) > len(b)
}

// launchTarget é como abrir o Discord do jeito que o menu Iniciar abre: pelo lançador da raiz
// da instalação, que é quem sabe se a pessoa está no cliente antigo (pastas app-<versão>) ou
// no Phoenix (pastas phoenix-<versão>). Os dois convivem na mesma instalação, e abrir direto
// o executável de uma das pastas traria de volta o cliente que a pessoa já deixou.
func launchTarget(channel Channel) (binary string, args []string, err error) {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return "", nil, errors.New("o Windows não informou a pasta onde o Discord fica instalado")
	}
	root := filepath.Join(local, channel.Folder)
	installed := installedBinaries(root, channel.Binary)
	if len(installed) == 0 {
		return "", nil, fmt.Errorf("não achei o %s instalado", channel.Friendly)
	}

	if launcher := filepath.Join(root, channel.Binary); isFile(launcher) {
		return launcher, nil, nil
	}
	// Instalação de antes do lançador na raiz.
	if updater := filepath.Join(root, "Update.exe"); isFile(updater) {
		return updater, []string{"--processStart", channel.Binary}, nil
	}
	for _, binary := range installed {
		if complete(filepath.Dir(binary)) {
			return binary, nil, nil
		}
	}
	return "", nil, fmt.Errorf("a instalação do %s está incompleta, coisa de atualização interrompida. Abra ele uma vez pelo menu Iniciar, deixe terminar de se atualizar e tente de novo", channel.Friendly)
}

// installedBinaries lista os executáveis das duas gerações, da versão mais nova para a mais
// velha. Pasta de versão sem o executável é sobra de atualização e não conta.
func installedBinaries(root, name string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	type install struct {
		version []int
		binary  string
	}
	var found []install
	for _, entry := range entries {
		if !entry.IsDir() || !(strings.HasPrefix(entry.Name(), "app-") || strings.HasPrefix(entry.Name(), "phoenix-")) {
			continue
		}
		version, binary := versionOf(entry.Name()), filepath.Join(root, entry.Name(), name)
		if version != nil && isFile(binary) {
			found = append(found, install{version, binary})
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return newerThan(found[i].version, found[j].version) })

	binaries := make([]string, len(found))
	for i, f := range found {
		binaries[i] = f.binary
	}
	return binaries
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// discordToOpen é o Discord que "Abrir o Discord" abre: o que já está aberto, ou o primeiro
// instalado.
func discordToOpen() (Channel, error) {
	if running := RunningChannels(); len(running) > 0 {
		return running[0], nil
	}
	for _, key := range channelOrder {
		if _, _, err := launchTarget(channels[key]); err == nil {
			return channels[key], nil
		}
	}
	return Channel{}, errors.New("não achei o Discord instalado neste computador")
}

// Update interrompido deixa a pasta da versão nova com o executável, mas sem os arquivos que
// o Chromium precisa para subir. O processo nasce e morre sozinho, então a pasta mais nova
// não serve só por ser a mais nova. O Phoenix não usa o Chromium e não tem esses arquivos: a
// pasta dele só é aberta pelo lançador.
var runtimeFiles = []string{"icudtl.dat", "resources.pak", "locales"}

func complete(dir string) bool {
	for _, name := range runtimeFiles {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return false
		}
	}
	return true
}

// O Discord é instância única: subir um segundo processo só acorda a janela do primeiro, e as
// conexões que ele já tinha aberto continuam pela rota de antes do túnel.
func IsRunning(channel Channel) bool {
	return processRunning(channel.Binary)
}

func Terminate(channel Channel) error {
	return terminateAll(channel.Binary)
}

// RunningChannels diz quais Discords estão abertos agora, na ordem de channelOrder.
func RunningChannels() []Channel {
	var open []Channel
	for _, key := range channelOrder {
		if IsRunning(channels[key]) {
			open = append(open, channels[key])
		}
	}
	return open
}

// Launch abre o canal e solta o processo: o Discord segue vivo depois que a janela fecha.
func Launch(channel Channel) error {
	binary, args, err := launchTarget(channel)
	if err != nil {
		return err
	}
	cmd := exec.Command(binary, args...)
	cmd.Dir = filepath.Dir(binary)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("não consegui abrir o %s: %v", channel.Friendly, err)
	}
	return cmd.Process.Release()
}
