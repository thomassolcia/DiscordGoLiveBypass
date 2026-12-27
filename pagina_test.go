package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Os testes do app.js são em JavaScript e rodam pelo Node, que a máquina do Actions já tem.
// Em casa, sem ele, ficam de fora com aviso; no Actions a falta é erro.
func TestPagina(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("sem Node para testar a página")
		}
		t.Skip("instale o Node para rodar os testes da página")
	}
	// O Go guarda o resultado dos testes e só repete quando muda um arquivo que ele mesmo leu.
	for _, name := range []string{"frontend/app.js", "ferramentas/janela/pagina.test.cjs"} {
		if _, err := os.ReadFile(name); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("node", "--test", "ferramentas/janela/pagina.test.cjs").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

var (
	paletaRe = regexp.MustCompile(`(?s)\[data-theme="(\w+)"\] \{(.*?)\n\}`)
	corRe    = regexp.MustCompile(`--([\w-]+): #([0-9a-f]{6});`)
)

func luminancia(t *testing.T, cor string) float64 {
	t.Helper()
	var soma float64
	for i, peso := range []float64{0.2126, 0.7152, 0.0722} {
		n, err := strconv.ParseUint(cor[i*2:i*2+2], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		c := float64(n) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		soma += peso * c
	}
	return soma
}

// Todo texto precisa de contraste 4,5 com o fundo em que aparece, o mínimo da WCAG AA, nos
// dois temas. O tema claro antigo tinha avisos em amarelo que mal davam para ler.
func TestContrasteDasCores(t *testing.T) {
	css, err := os.ReadFile("frontend/style.css")
	if err != nil {
		t.Fatal(err)
	}
	pares := []string{
		"texto/fundo", "texto/cartao", "texto/elevado", "texto/campo",
		"apagado/fundo", "apagado/cartao", "apagado/elevado", "apagado/campo",
		"destaque-texto/fundo", "destaque-texto/cartao", "sobre-destaque/destaque",
		"amarelo/cartao", "amarelo/elevado", "vermelho/fundo", "vermelho/cartao",
		"texto/vermelho-suave", "texto/amarelo-suave", "texto/destaque-suave",
		"verde/verde-suave", "amarelo/amarelo-suave", "vermelho/vermelho-suave",
	}
	paletas := paletaRe.FindAllStringSubmatch(string(css), -1)
	vistas := map[string]bool{}
	for _, paleta := range paletas {
		cores := map[string]string{}
		for _, cor := range corRe.FindAllStringSubmatch(paleta[2], -1) {
			cores[cor[1]] = cor[2]
		}
		if cores["fundo"] == "" {
			continue
		}
		vistas[paleta[1]] = true
		for _, par := range pares {
			frente, fundo, _ := strings.Cut(par, "/")
			if cores[frente] == "" || cores[fundo] == "" {
				t.Errorf("%s: falta a cor de %s", paleta[1], par)
				continue
			}
			a, b := luminancia(t, cores[frente]), luminancia(t, cores[fundo])
			if razao := (max(a, b) + 0.05) / (min(a, b) + 0.05); razao < 4.5 {
				t.Errorf("%s: %s tem contraste %s", paleta[1], par, fmt.Sprintf("%.2f", razao))
			}
		}
	}
	if !vistas["claro"] || !vistas["escuro"] {
		t.Errorf("paletas encontradas: %v", vistas)
	}
}
