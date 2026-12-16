
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	r := analisar(demoDados())
	if r.Participantes != 53 || r.Entregas != 41 || r.EntregaPct != 77 {
		t.Fatalf("entregas inesperadas: %+v", r)
	}
	if r.Fotos != 177 || r.OcupacaoPct != 84 || r.DesafioDoMes != "Sombras do meio-dia" {
		t.Fatalf("resumo inesperado: %+v", r)
	}
}
func TestAvisos(t *testing.T) {
	r := analisar(demoDados())
	j := strings.Join(r.Avisos, " ")
	if !strings.Contains(j, "sem curador") || !strings.Contains(j, "faltam") {
		t.Fatalf("avisos: %s", j)
	}
}
func TestMascara(t *testing.T) {
	if strings.Contains(mascarar("segredo-ficticio-263"), "segredo") {
		t.Fatal("segredo vazou")
	}
	if strings.Contains(string(resultadoJSON(analisar(demoDados()))), "segredo") {
		t.Fatal("segredo no JSON")
	}
}
func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "77%") {
		t.Fatal("grafico instável")
	}
}
func TestServidor(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v", err)
	}
	var h map[string]any
	json.NewDecoder(resp.Body).Decode(&h)
	if h["agente"] != "ara263" || h["porta"].(float64) != 2630 {
		t.Fatalf("health: %v", h)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var d map[string]any
	json.NewDecoder(resp.Body).Decode(&d)
	if d["resultado"] == nil {
		t.Fatal("demo sem resultado")
	}
	resp, _ = http.Post(srv.URL+"/api/organizar", "application/json", strings.NewReader(`{"nome":"X"}`))
	var r Resultado
	json.NewDecoder(resp.Body).Decode(&r)
	if r.Agente != "ara263" {
		t.Fatalf("post: %+v", r)
	}
	resp, _ = http.Get(srv.URL + "/")
	buf := make([]byte, 8192)
	n, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "grade") {
		t.Fatal("página sem grade")
	}
}
