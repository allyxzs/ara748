package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	srv := httptest.NewServer(manipulador())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if health["agente"] != "ara748" || health["porta"] != float64(7480) {
		t.Fatalf("health errado: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var rel Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(rel.Passos) != 11 || rel.Hits == 0 {
		t.Fatalf("demo errada: %+v", rel)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 200_000)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	if !strings.Contains(string(corpo[:n]), "escaninho") {
		t.Fatal("página sem escaninhos")
	}

	payload := `{"capacidade_bytes":104857600,"ttl_min":60,"jobs":[
	 {"nome":"a","entradas":[{"nome":"lock","hash":"l1"}],"comando":"cmd","ambiente":{},
	  "tamanho_bytes":1048576,"duracao_seg":30,"minuto":0},
	 {"nome":"a","entradas":[{"nome":"lock","hash":"l1"}],"comando":"cmd","ambiente":{},
	  "tamanho_bytes":1048576,"duracao_seg":30,"minuto":5}]}`
	resp, err = http.Post(srv.URL+"/api/simular", "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	var sim Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&sim); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if sim.Hits != 1 || sim.Misses != 1 {
		t.Fatalf("simulação errada: %+v", sim)
	}
}
