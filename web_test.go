package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var h map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
		t.Fatal(err)
	}
	if h["ok"] != true || h["agente"] != "ara168" || h["porta"] != float64(1680) {
		t.Errorf("health inesperado: %v", h)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Profundidade != 5 || a.TotalCausas != 8 || len(a.Ranking) != 5 {
		t.Errorf("demo da API: profundidade %d causas %d ações %d", a.Profundidade, a.TotalCausas, len(a.Ranking))
	}
}

func TestAnalisarPOST(t *testing.T) {
	rec := pedir(t, "POST", "/api/analisar",
		`{"problema":"site lento","porques":["a","b","c","d","e"],"ishikawa":{"maquina":["servidor fraco"]}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.CausaRaiz != "e" || a.CategoriaDominante != "Máquina" {
		t.Errorf("análise: raiz %q dominante %q", a.CausaRaiz, a.CategoriaDominante)
	}
}

func TestAnalisarInvalido(t *testing.T) {
	for _, corpo := range []string{`{}`, `lixo`, `{"problema":"x","porques":[]}`} {
		rec := pedir(t, "POST", "/api/analisar", corpo)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "erro") {
			t.Errorf("corpo %q: status %d corpo %s", corpo, rec.Code, rec.Body)
		}
	}
}

func TestPaginaEMetodos(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	for _, trecho := range []string{"ARA 168", "Árvore de causas", "Ishikawa", "Modo guiado", "/api/analisar"} {
		if !strings.Contains(rec.Body.String(), trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if rec := pedir(t, "POST", "/api/health", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/health: status %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/analisar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/analisar: status %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/nada", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /nada: status %d", rec.Code)
	}
}
