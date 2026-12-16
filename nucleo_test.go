package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, b := RelatorioDemo(), RelatorioDemo()
	if a.Hits != b.Hits || a.EconomiaSeg != b.EconomiaSeg || len(a.Passos) != 11 {
		t.Fatalf("demo não determinística: %+v × %+v", a, b)
	}
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico não determinístico")
	}
	if !strings.Contains(a.ResumoTexto(), "Cache de CI") {
		t.Fatal("resumo sem cabeçalho")
	}
}

func TestChaveSensivelAEntradasEAmbiente(t *testing.T) {
	base := jobDemo("deps", "lock-v1", "instalar", 100, 60, 0)
	mesmo := jobDemo("outro-nome", "lock-v1", "instalar", 999, 5, 50)
	if Chave(base) != Chave(mesmo) {
		t.Fatal("nome/tamanho/duração/minuto não deveriam mudar a chave")
	}
	mudouLock := jobDemo("deps", "lock-v2", "instalar", 100, 60, 0)
	if Chave(base) == Chave(mudouLock) {
		t.Fatal("lockfile novo deveria mudar a chave")
	}
	mudouAmb := jobDemo("deps", "lock-v1", "instalar", 100, 60, 0)
	mudouAmb.Ambiente["runtime"] = "1.23"
	if Chave(base) == Chave(mudouAmb) {
		t.Fatal("ambiente novo deveria mudar a chave")
	}
}

func TestHitMissTTLGrandeDemais(t *testing.T) {
	cfg := Config{CapacidadeBytes: 100 << 20, TTLMin: 60, Jobs: []Job{
		jobDemo("a", "l1", "cmd-a", 50, 30, 0),
		jobDemo("a", "l1", "cmd-a", 50, 30, 10),   // hit
		jobDemo("a", "l1", "cmd-a", 50, 30, 100),  // expirado (TTL 60)
		jobDemo("gigante", "l1", "cmd-g", 500, 30, 110), // grande demais
		jobDemo("gigante", "l1", "cmd-g", 500, 30, 120), // nunca guarda: miss de novo
	}}
	rel := Simular(cfg)
	esperado := []string{"miss", "hit", "expirado", "grande demais", "grande demais"}
	for i, e := range esperado {
		if rel.Passos[i].Resultado != e {
			t.Fatalf("passo %d: %q, esperado %q", i, rel.Passos[i].Resultado, e)
		}
	}
	if rel.Hits != 1 || rel.EconomiaSeg != 30 {
		t.Fatalf("hits/economia errados: %+v", rel)
	}
}

func TestDespejoLRU(t *testing.T) {
	cfg := Config{CapacidadeBytes: 100 << 20, TTLMin: 0, Jobs: []Job{
		jobDemo("a", "l1", "cmd-a", 60, 10, 0),
		jobDemo("b", "l1", "cmd-b", 40, 10, 1),
		jobDemo("a", "l1", "cmd-a", 60, 10, 2), // hit: a vira o mais recente
		jobDemo("c", "l1", "cmd-c", 40, 10, 3), // precisa despejar b (LRU), não a
	}}
	rel := Simular(cfg)
	ultimo := rel.Passos[3]
	if len(ultimo.Despejados) != 1 || ultimo.Despejados[0] != "b" {
		t.Fatalf("despejo LRU errado: %+v", ultimo)
	}
	if rel.OcupacaoBytes != 100<<20 {
		t.Fatalf("ocupação errada: %d", rel.OcupacaoBytes)
	}
}
