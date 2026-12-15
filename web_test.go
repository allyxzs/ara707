package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidorRotas(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 65536)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(corpo[:n]), "farol") {
		t.Errorf("GET / = %d", resp.StatusCode)
	}

	resp, err = http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if resp.StatusCode != 200 || health["ok"] != true || health["agente"] != "ara707" {
		t.Errorf("health = %d %v", resp.StatusCode, health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo RelatorioDemo
	json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if resp.StatusCode != 200 || demo.Pagina.Score < 90 || demo.Sitemap.Total != 5 {
		t.Errorf("demo = %d score=%d sitemap=%d", resp.StatusCode, demo.Pagina.Score, demo.Sitemap.Total)
	}

	resp, err = http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(`{"html":"<html lang=\"pt-BR\"><head><title>Uma página de teste bem feita</title></head><body><h1>Olá</h1></body></html>"}`))
	if err != nil {
		t.Fatal(err)
	}
	var a Analise
	json.NewDecoder(resp.Body).Decode(&a)
	resp.Body.Close()
	if resp.StatusCode != 200 || a.TitleLen == 0 || len(a.H1) != 1 {
		t.Errorf("analisar = %d %+v", resp.StatusCode, a)
	}

	resp, err = http.Post(srv.URL+"/api/robots", "application/json",
		strings.NewReader(`{"robots":"User-agent: *\nDisallow: /admin/","url":"/admin/x","agente":"*"}`))
	if err != nil {
		t.Fatal(err)
	}
	var v VereditoRobots
	json.NewDecoder(resp.Body).Decode(&v)
	resp.Body.Close()
	if resp.StatusCode != 200 || v.Permitido {
		t.Errorf("robots = %d %+v", resp.StatusCode, v)
	}

	// erros: html vazio 400, método errado 405, rota inexistente 404
	resp, _ = http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(`{"html":""}`))
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Errorf("html vazio = %d, esperado 400", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/api/analisar")
	resp.Body.Close()
	if resp.StatusCode != 405 {
		t.Errorf("GET analisar = %d, esperado 405", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/nada")
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Errorf("rota inexistente = %d, esperado 404", resp.StatusCode)
	}
}
