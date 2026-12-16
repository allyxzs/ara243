package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Servidor local: só 127.0.0.1, corpo limitado, sem rede externa.

const maxCorpo = 1 << 20

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, 404, "rota não encontrada")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"ok": true, "agente": "ara243", "porta": 2430})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, 405, "use POST com o JSON dos chats")
			return
		}
		dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo))
		if err != nil {
			erroJSON(w, 400, "não li o corpo")
			return
		}
		res, err := Analisar(dados)
		if err != nil {
			erroJSON(w, 400, err.Error())
			return
		}
		escreverJSON(w, 200, res)
	})
	return cabecalhos(mux)
}

func cabecalhos(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 243 Chats Saudáveis em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"erro": msg})
}
