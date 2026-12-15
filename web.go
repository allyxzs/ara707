package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			metodoNaoPermitido(w)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, paginaFarol)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			metodoNaoPermitido(w)
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara707", "nome": "SEO Técnico", "versao": versao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			metodoNaoPermitido(w)
			return
		}
		escreverJSON(w, http.StatusOK, relatorioDemo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			metodoNaoPermitido(w)
			return
		}
		var corpo struct {
			HTML string `json:"html"`
		}
		if err := decodificar(w, r, &corpo); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: esperado {\"html\": \"...\"}"})
			return
		}
		if corpo.HTML == "" {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "campo html vazio"})
			return
		}
		escreverJSON(w, http.StatusOK, AnalisarHTML(corpo.HTML))
	})
	mux.HandleFunc("/api/robots", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			metodoNaoPermitido(w)
			return
		}
		var corpo struct {
			Robots string `json:"robots"`
			URL    string `json:"url"`
			Agente string `json:"agente"`
		}
		if err := decodificar(w, r, &corpo); err != nil || corpo.URL == "" {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "esperado {\"robots\": \"...\", \"url\": \"/caminho\", \"agente\": \"*\"}"})
			return
		}
		escreverJSON(w, http.StatusOK, ParseRobots(corpo.Robots).Permitido(corpo.Agente, corpo.URL))
	})
	return mux
}

func decodificar(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	return json.NewDecoder(r.Body).Decode(v)
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func metodoNaoPermitido(w http.ResponseWriter) {
	escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido"})
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 707 — farol aceso em http://%s (só local, Ctrl+C apaga)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
