package main

import (
	"encoding/json"
	"os"
	"testing"
)

// O Windows usa o FileDescription como nome do programa no Gerenciador de Tarefas, na lista
// de aplicativos de inicialização, nas notificações e no pedido de administrador. Ali já
// esteve a frase inteira do que o programa faz.
func TestNomeQueOWindowsMostra(t *testing.T) {
	raw, err := os.ReadFile("winres/winres.json")
	if err != nil {
		t.Fatal(err)
	}
	var res struct {
		Version map[string]map[string]struct {
			Info map[string]map[string]string `json:"info"`
		} `json:"RT_VERSION"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	info := res.Version["#1"]["0000"].Info["0409"]
	for _, campo := range []string{"FileDescription", "ProductName", "InternalName"} {
		if info[campo] != "DiscordGoLiveBypass" {
			t.Errorf("%s = %q, queria DiscordGoLiveBypass", campo, info[campo])
		}
	}
}
