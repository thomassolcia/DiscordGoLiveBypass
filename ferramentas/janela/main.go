// Prévia da janela no navegador, sem serviço, sem túnel e sem administrador.
//
//	go run ./ferramentas/janela
//
// Serve a pasta frontend/ de verdade e põe o previa.js antes do app.js, no lugar das funções
// que o Go oferece à página. O endereço escolhe o que mostrar; as opções estão no previa.js.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

//go:embed previa.js
var previa []byte

func main() {
	addr := flag.String("endereco", "127.0.0.1:5173", "onde servir a prévia")
	dir := flag.String("frontend", "frontend", "pasta da página")
	flag.Parse()

	files := http.FileServer(http.Dir(*dir))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Sem isto o navegador guarda o style.css e a mudança recém-salva não aparece.
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/previa.js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write(previa)
		case "/", "/index.html":
			page, err := os.ReadFile(filepath.Join(*dir, "index.html"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(bytes.Replace(page, []byte(`<script src="app.js">`), []byte(`<script src="previa.js"></script><script src="app.js">`), 1))
		default:
			files.ServeHTTP(w, r)
		}
	})
	fmt.Printf("Prévia em http://%s/?tela=painel\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
