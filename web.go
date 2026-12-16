package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 7480

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(valor)
}

func manipulador() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "não encontrado"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara748", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, RelatorioDemo())
	})
	mux.HandleFunc("/api/simular", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		var cfg Config
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2_000_000))
		if err := dec.Decode(&cfg); err != nil {
			escreverJSON(w, http.StatusBadRequest,
				map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, Simular(cfg))
	})
	return mux
}

func Servir() error {
	fmt.Printf("ARA 748 Cache de CI em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), manipulador())
}
