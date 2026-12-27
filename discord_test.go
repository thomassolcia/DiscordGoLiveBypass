package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNewerThan(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want bool
	}{
		{"numero maior no ultimo campo", "app-1.0.9184", "app-1.0.998", true},
		{"numero menor no ultimo campo", "app-1.0.998", "app-1.0.9184", false},
		{"versoes iguais", "app-1.0.9253", "app-1.0.9253", false},
		{"campo a mais desempata", "app-1.0.9253.1", "app-1.0.9253", true},
		{"phoenix contra o cliente antigo", "phoenix-2.0.102228", "app-1.0.1445", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := newerThan(versionOf(c.a), versionOf(c.b)); got != c.want {
				t.Errorf("newerThan(%s, %s) = %v, queria %v", c.a, c.b, got, c.want)
			}
		})
	}
}

func TestVersionOf(t *testing.T) {
	for _, name := range []string{"app-1.0.beta", "app-", "Update.exe"} {
		if got := versionOf(name); got != nil {
			t.Errorf("versionOf(%q) = %v, queria nil", name, got)
		}
	}
}

func TestLaunchTarget(t *testing.T) {
	channel := channels["canary"]
	arquivo := func(t *testing.T, path string) {
		t.Helper()
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// As pastas de cada caso saem de instalações de verdade: a do Canary com as duas gerações
	// lado a lado, a do PTB e a de antes do lançador na raiz.
	for name, c := range map[string]struct {
		app, phoenix, incompleta bool
		lancador, updater        bool
		quer                     string
		args                     []string
	}{
		"duas gerações, com lançador":   {app: true, phoenix: true, lancador: true, updater: true, quer: channel.Binary},
		"só o Phoenix, com lançador":    {phoenix: true, lancador: true, updater: true, quer: channel.Binary},
		"sem lançador, com Update.exe":  {app: true, phoenix: true, updater: true, quer: "Update.exe", args: []string{"--processStart", channel.Binary}},
		"só a pasta da versão":          {app: true, incompleta: true, quer: filepath.Join("app-1.0.998", channel.Binary)},
		"lançador sem nenhuma versão":   {lancador: true, updater: true},
		"nada instalado":                {},
		"só uma versão pela metade":     {incompleta: true},
		"só o Phoenix, sem o lançador":  {phoenix: true},
		"versão pela metade e lançador": {incompleta: true, lancador: true, quer: channel.Binary},
	} {
		t.Run(name, func(t *testing.T) {
			local := t.TempDir()
			t.Setenv("LOCALAPPDATA", local)
			root := filepath.Join(local, channel.Folder)
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatal(err)
			}
			if c.app {
				install(t, filepath.Join(root, "app-1.0.998"), channel.Binary, true)
			}
			if c.incompleta {
				install(t, filepath.Join(root, "app-1.0.9184"), channel.Binary, false)
			}
			if c.phoenix {
				install(t, filepath.Join(root, "phoenix-2.0.102228"), channel.Binary, false)
			}
			if c.lancador {
				arquivo(t, filepath.Join(root, channel.Binary))
			}
			if c.updater {
				arquivo(t, filepath.Join(root, "Update.exe"))
			}

			binary, args, err := launchTarget(channel)
			if c.quer == "" {
				if err == nil {
					t.Fatalf("queria erro, veio %s", binary)
				}
				return
			}
			if err != nil {
				t.Fatalf("launchTarget: %v", err)
			}
			if want := filepath.Join(root, c.quer); binary != want || !slices.Equal(args, c.args) {
				t.Errorf("abriria %s %q, queria %s %q", binary, args, want, c.args)
			}
		})
	}
}

// Instalação incompleta é a que tem o executável e não tem os arquivos do Chromium.
func install(t *testing.T, dir, binary string, complete bool) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	names := []string{binary}
	if complete {
		names = append(names, runtimeFiles...)
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
