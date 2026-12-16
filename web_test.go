package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoPagina(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara243" || health["porta"] != float64(2430) {
		t.Fatalf("health inesperado: %v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo Resultado
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo.IndiceBemEstar != 33 {
		t.Fatalf("demo via API: índice %d", demo.IndiceBemEstar)
	}
	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, trecho := range []string{"Chats", "Volume por conversa", "Etiqueta nas amostras"} {
		if !strings.Contains(string(corpo), trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestPostAnalisarEErro(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(demoJSON))
	if err != nil {
		t.Fatal(err)
	}
	var res Resultado
	_ = json.NewDecoder(resp.Body).Decode(&res)
	resp.Body.Close()
	if resp.StatusCode != 200 || res.TotalNotificacoesDia != 165 {
		t.Fatalf("POST inesperado: %d %+v", resp.StatusCode, res)
	}
	resp, err = http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("POST inválido deveria dar 400, deu %d", resp.StatusCode)
	}
}
