package main

// Núcleo do ARA 748 — Cache de CI: chave por hash das entradas,
// simulação hit/miss com LRU + TTL e economia de tempo. Só stdlib.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

type Entrada struct {
	Nome string `json:"nome"`
	Hash string `json:"hash"`
}

type Job struct {
	Nome         string            `json:"nome"`
	Entradas     []Entrada         `json:"entradas"`
	Comando      string            `json:"comando"`
	Ambiente     map[string]string `json:"ambiente"`
	TamanhoBytes int64             `json:"tamanho_bytes"`
	DuracaoSeg   int               `json:"duracao_seg"`
	Minuto       int               `json:"minuto"` // relógio lógico da simulação
}

type Config struct {
	CapacidadeBytes int64 `json:"capacidade_bytes"`
	TTLMin          int   `json:"ttl_min"`
	Jobs            []Job `json:"jobs"`
}

type Passo struct {
	Job         string   `json:"job"`
	Chave       string   `json:"chave"`
	Resultado   string   `json:"resultado"` // hit | miss | expirado | grande demais
	EconomiaSeg int      `json:"economia_seg"`
	Despejados  []string `json:"despejados,omitempty"`
	Minuto      int      `json:"minuto"`
}

type Relatorio struct {
	Passos          []Passo  `json:"passos"`
	Hits            int      `json:"hits"`
	Misses          int      `json:"misses"`
	TaxaHitPct      float64  `json:"taxa_hit_pct"`
	TempoSemCache   int      `json:"tempo_sem_cache_seg"`
	TempoComCache   int      `json:"tempo_com_cache_seg"`
	EconomiaSeg     int      `json:"economia_seg"`
	EconomiaPct     float64  `json:"economia_pct"`
	OcupacaoBytes   int64    `json:"ocupacao_bytes"`
	CapacidadeBytes int64    `json:"capacidade_bytes"`
	TTLMin          int      `json:"ttl_min"`
	Escaninhos      []string `json:"escaninhos"` // do mais recente ao mais antigo (LRU)
	Veredito        string   `json:"veredito"`
}

// Chave: SHA-256 de comando + ambiente (ordenado) + entradas (ordenadas
// por nome). Mudou qualquer entrada, muda a chave — e só ela.
func Chave(job Job) string {
	entradas := append([]Entrada(nil), job.Entradas...)
	sort.Slice(entradas, func(i, j int) bool { return entradas[i].Nome < entradas[j].Nome })
	chavesAmb := make([]string, 0, len(job.Ambiente))
	for k := range job.Ambiente {
		chavesAmb = append(chavesAmb, k)
	}
	sort.Strings(chavesAmb)
	var b strings.Builder
	b.WriteString(job.Comando)
	b.WriteByte(0)
	for _, k := range chavesAmb {
		fmt.Fprintf(&b, "%s=%s\x00", k, job.Ambiente[k])
	}
	for _, e := range entradas {
		fmt.Fprintf(&b, "%s\x00%s\x00", e.Nome, e.Hash)
	}
	soma := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(soma[:])
}

type itemCache struct {
	job       string
	tamanho   int64
	criadoMin int
	usoMin    int
}

func Simular(cfg Config) Relatorio {
	cache := map[string]*itemCache{}
	ordem := []string{} // chaves, mais recente primeiro
	var ocupacao int64
	rel := Relatorio{CapacidadeBytes: cfg.CapacidadeBytes, TTLMin: cfg.TTLMin}

	tocar := func(chave string) {
		for i, c := range ordem {
			if c == chave {
				ordem = append(ordem[:i], ordem[i+1:]...)
				break
			}
		}
		ordem = append([]string{chave}, ordem...)
	}
	remover := func(chave string) {
		if item, ok := cache[chave]; ok {
			ocupacao -= item.tamanho
			delete(cache, chave)
		}
		for i, c := range ordem {
			if c == chave {
				ordem = append(ordem[:i], ordem[i+1:]...)
				break
			}
		}
	}

	for _, job := range cfg.Jobs {
		chave := Chave(job)
		passo := Passo{Job: job.Nome, Chave: chave[:12], Minuto: job.Minuto}
		rel.TempoSemCache += job.DuracaoSeg
		item, existe := cache[chave]
		switch {
		case existe && cfg.TTLMin > 0 && job.Minuto-item.criadoMin > cfg.TTLMin:
			passo.Resultado = "expirado"
			remover(chave)
			existe = false
		case existe:
			passo.Resultado = "hit"
			passo.EconomiaSeg = job.DuracaoSeg
			item.usoMin = job.Minuto
			tocar(chave)
		default:
			passo.Resultado = "miss"
		}
		if passo.Resultado == "hit" {
			rel.Hits++
			rel.EconomiaSeg += job.DuracaoSeg
		} else {
			rel.Misses++
			rel.TempoComCache += job.DuracaoSeg
			if job.TamanhoBytes > cfg.CapacidadeBytes {
				passo.Resultado = "grande demais"
			} else {
				// despeja os menos usados recentemente até caber
				for ocupacao+job.TamanhoBytes > cfg.CapacidadeBytes && len(ordem) > 0 {
					vitima := ordem[len(ordem)-1]
					passo.Despejados = append(passo.Despejados, cache[vitima].job)
					remover(vitima)
				}
				cache[chave] = &itemCache{job: job.Nome, tamanho: job.TamanhoBytes,
					criadoMin: job.Minuto, usoMin: job.Minuto}
				ocupacao += job.TamanhoBytes
				tocar(chave)
			}
		}
		rel.Passos = append(rel.Passos, passo)
	}
	total := rel.Hits + rel.Misses
	if total > 0 {
		rel.TaxaHitPct = float64(rel.Hits) * 100 / float64(total)
	}
	if rel.TempoSemCache > 0 {
		rel.EconomiaPct = float64(rel.EconomiaSeg) * 100 / float64(rel.TempoSemCache)
	}
	rel.OcupacaoBytes = ocupacao
	for _, chave := range ordem {
		rel.Escaninhos = append(rel.Escaninhos,
			fmt.Sprintf("%s · %s… · %s", cache[chave].job, chave[:8], HumanoBytes(cache[chave].tamanho)))
	}
	switch {
	case rel.TaxaHitPct >= 60:
		rel.Veredito = "cache afiado: a maioria dos jobs reaproveita o escaninho"
	case rel.TaxaHitPct >= 30:
		rel.Veredito = "cache útil, mas há miss evitável (chave instável ou TTL curto?)"
	default:
		rel.Veredito = "cache quase decorativo: revise o que entra na chave"
	}
	return rel
}

func HumanoBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.0f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Cache de CI: %d hits, %d misses (taxa %.0f%%) · ocupação %s de %s · TTL %d min\n",
		r.Hits, r.Misses, r.TaxaHitPct, HumanoBytes(r.OcupacaoBytes),
		HumanoBytes(r.CapacidadeBytes), r.TTLMin)
	fmt.Fprintf(&b, "Tempo: %ds sem cache → %ds com cache (economia de %ds, %.0f%%)\n",
		r.TempoSemCache, r.TempoComCache, r.EconomiaSeg, r.EconomiaPct)
	fmt.Fprintf(&b, "Veredito: %s\n", r.Veredito)
	for _, p := range r.Passos {
		marca := map[string]string{"hit": "✉✓", "miss": "✉·", "expirado": "✉⌛",
			"grande demais": "✉✗"}[p.Resultado]
		fmt.Fprintf(&b, "  %s [min %3d] %-22s %-13s chave %s…", marca, p.Minuto,
			p.Job, p.Resultado, p.Chave)
		if p.EconomiaSeg > 0 {
			fmt.Fprintf(&b, " economizou %ds", p.EconomiaSeg)
		}
		if len(p.Despejados) > 0 {
			fmt.Fprintf(&b, " despejou: %s", strings.Join(p.Despejados, ", "))
		}
		b.WriteByte('\n')
	}
	b.WriteString("Escaninhos ocupados (mais recente → mais antigo):\n")
	for _, e := range r.Escaninhos {
		fmt.Fprintf(&b, "  ▦ %s\n", e)
	}
	return b.String()
}
