package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// O trace que a Cloudflare responde no gateway diz o IP e o país de quem pergunta, e é o
// IP do gateway que decide o que a conta pode fazer. No discord.com esse caminho dá 403.
// O location-metadata é a mesma pergunta feita ao próprio Discord, mas ele limita por IP
// em poucos pedidos, e o servidor gratuito da VPN é dividido com muita gente: fica de
// reserva. Os dois endereços ficam dentro do túnel, então a pergunta faz o caminho do app.
const (
	traceURL    = "https://gateway.discord.gg/cdn-cgi/trace"
	locationURL = "https://discord.com/api/v9/auth/location-metadata"
	// No mesmo servidor do location-metadata e sem o limite dele, só para medir a demora.
	gatewayURL = "https://discord.com/api/v9/gateway"
)

type exitInfo struct {
	IP      string
	Country string
	Latency time.Duration
}

func parseTrace(body string) (ip, country string) {
	for _, line := range strings.Split(body, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch key {
		case "ip":
			ip = value
		case "loc":
			country = strings.ToUpper(value)
		}
	}
	return ip, country
}

func parseLocation(body string) string {
	var payload struct {
		Country string `json:"country_code"`
	}
	if json.Unmarshal([]byte(body), &payload) != nil {
		return ""
	}
	return strings.ToUpper(payload.Country)
}

// fetch devolve também quanto a resposta demorou para começar. O resto dela às vezes vem num
// pacote atrasado, que não diz nada sobre a distância do servidor.
func fetch(client *http.Client, url string) (string, time.Duration, error) {
	started := time.Now()
	res, err := client.Get(url)
	if err != nil {
		return "", 0, err
	}
	defer res.Body.Close()
	latency := time.Since(started)

	body, err := io.ReadAll(io.LimitReader(res.Body, 16*1024))
	if err != nil {
		return "", 0, err
	}
	if res.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("o Discord respondeu HTTP %d", res.StatusCode)
	}
	return string(body), latency, nil
}

// Um cliente por conferência: reaproveitar uma conexão aberta antes do túnel subir mediria a
// rota antiga, que é justamente a que não interessa.
func newExitClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: nil}}
}

// fetchTimed mede a demora num segundo pedido, a again, pela conexão que o primeiro abriu. É a
// demora que se sente no Discord, que deixa a conexão aberta. Contada no primeiro, ela somava
// abrir a conexão segura, e um servidor que responde em 130 ms aparecia com mais de 500.
func fetchTimed(client *http.Client, url, again string) (string, time.Duration, error) {
	body, latency, err := fetch(client, url)
	if err != nil {
		return "", 0, err
	}
	quick := *client
	quick.Timeout = min(client.Timeout, 3*time.Second)
	if _, second, err := fetch(&quick, again); err == nil {
		latency = second
	}
	return body, latency, nil
}

func CheckExit(timeout time.Duration) (exitInfo, error) {
	client := newExitClient(timeout)
	defer client.CloseIdleConnections()

	trace, latency, traceErr := fetchTimed(client, traceURL, traceURL)
	if traceErr == nil {
		if ip, country := parseTrace(trace); country != "" {
			return exitInfo{IP: ip, Country: country, Latency: latency}, nil
		}
		traceErr = fmt.Errorf("o gateway não informou o país de saída")
	}

	body, latency, err := fetchTimed(client, locationURL, gatewayURL)
	if err != nil {
		return exitInfo{}, fmt.Errorf("%s; e o location-metadata: %s", DescribeNetwork(traceErr), DescribeNetwork(err))
	}
	country := parseLocation(body)
	if country == "" {
		return exitInfo{}, fmt.Errorf("o Discord não informou o país de saída")
	}
	return exitInfo{IP: "não informado", Country: country, Latency: latency}, nil
}

// O código ISO sozinho não diz nada para quem só quer saber se saiu do Brasil.
var countryNames = map[string]string{
	"AR": "Argentina", "AT": "Áustria", "AU": "Austrália", "BE": "Bélgica",
	"BG": "Bulgária", "BR": "Brasil", "CA": "Canadá", "CH": "Suíça",
	"CL": "Chile", "CO": "Colômbia", "CZ": "Tchéquia", "DE": "Alemanha",
	"DK": "Dinamarca", "EE": "Estônia", "ES": "Espanha", "FI": "Finlândia",
	"FR": "França", "GB": "Reino Unido", "GR": "Grécia", "HK": "Hong Kong",
	"HU": "Hungria", "IE": "Irlanda", "IL": "Israel", "IN": "Índia",
	"IS": "Islândia", "IT": "Itália", "JP": "Japão", "KR": "Coreia do Sul",
	"LT": "Lituânia", "LU": "Luxemburgo", "LV": "Letônia", "MD": "Moldávia",
	"MX": "México", "MY": "Malásia", "NL": "Países Baixos", "NO": "Noruega",
	"NZ": "Nova Zelândia", "PE": "Peru", "PL": "Polônia", "PT": "Portugal",
	"PY": "Paraguai", "RO": "Romênia", "RS": "Sérvia", "SE": "Suécia",
	"SG": "Singapura", "SK": "Eslováquia", "TR": "Turquia", "TW": "Taiwan",
	"UA": "Ucrânia", "US": "Estados Unidos", "UY": "Uruguai", "ZA": "África do Sul",
}

func CountryLabel(code string) string {
	code = strings.ToUpper(code)
	if name, ok := countryNames[code]; ok {
		return fmt.Sprintf("%s (%s)", name, code)
	}
	return code
}
