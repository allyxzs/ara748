package main

import (
	"fmt"
	"html"
	"strings"
)

// Página: parede de escaninhos de correio de madeira com etiquetas.
func PaginaHTML() string {
	r := RelatorioDemo()
	var slots strings.Builder
	for _, p := range r.Passos {
		classe := "miss"
		if p.Resultado == "hit" {
			classe = "hit"
		} else if p.Resultado == "expirado" || p.Resultado == "grande demais" {
			classe = "ruim"
		}
		extra := ""
		if p.EconomiaSeg > 0 {
			extra = fmt.Sprintf("<small>economizou %ds</small>", p.EconomiaSeg)
		}
		if len(p.Despejados) > 0 {
			extra += fmt.Sprintf("<small>despejou: %s</small>", html.EscapeString(strings.Join(p.Despejados, ", ")))
		}
		fmt.Fprintf(&slots, `<div class="escaninho %s">
<div class="etiqueta">%s</div>
<div class="carimbo">%s</div>
<code>chave %s… · min %d</code>%s</div>`,
			classe, html.EscapeString(p.Job), html.EscapeString(p.Resultado),
			p.Chave, p.Minuto, extra)
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<title>ARA 748 — Cache de CI</title>
<style>
 body{margin:0;background:#3d2c1e;color:#f3e7cf;font-family:Georgia,serif}
 header{padding:28px 40px 4px} h1{margin:0;font-size:30px}
 .sub{color:#cbb68f;font-style:italic;max-width:840px}
 .placar{margin:16px 40px;padding:12px 18px;background:#2c1f13;border:2px solid #7a5c38;
   border-radius:4px;font-family:monospace;font-size:14px}
 .parede{margin:10px 40px;padding:22px;background:#543d26;border:10px solid #2c1f13;
   display:grid;grid-template-columns:repeat(auto-fill,minmax(190px,1fr));gap:14px;
   box-shadow:inset 0 0 46px rgba(0,0,0,.65)}
 .escaninho{background:#3a2a19;border:3px solid #241809;min-height:128px;padding:10px;
   box-shadow:inset 0 10px 18px rgba(0,0,0,.7);text-align:center}
 .etiqueta{background:#efe3c2;color:#33302a;padding:5px 4px;font-size:13px;
   letter-spacing:.5px;box-shadow:0 2px 4px rgba(0,0,0,.5)}
 .carimbo{margin:16px auto 6px;display:inline-block;padding:3px 14px;border:3px solid #7a5c38;
   color:#d9c49a;border-radius:4px;transform:rotate(-3deg);text-transform:uppercase;
   letter-spacing:2px;font-size:14px}
 .hit .carimbo{border-color:#4caf6d;color:#8fe3a8}
 .ruim .carimbo{border-color:#c0503c;color:#f0a08e}
 .escaninho code{display:block;font-size:11px;color:#cbb68f;margin-top:6px}
 .escaninho small{display:block;font-size:11px;color:#a8d8a8;margin-top:3px}
 section{padding:8px 40px 44px;max-width:920px}
 textarea{width:100%%;height:200px;background:#241809;color:#d8e6c8;border:1px solid #7a5c38;
   font-family:monospace;font-size:12px;padding:10px}
 button{background:#7a5c38;border:0;padding:11px 24px;font-family:Georgia,serif;
   font-size:15px;cursor:pointer;border-radius:3px;margin-top:10px;color:#fff8ea}
 pre{background:#241809;padding:14px;overflow:auto;font-size:13px;white-space:pre-wrap}
</style></head><body>
<header><h1>🗄 ARA 748 · Cache de CI</h1>
<p class="sub">A parede de escaninhos do correio do seu pipeline: cada job procura a
sua carta pela chave (hash de comando + ambiente + entradas). Achou, é <strong>hit</strong>
e o tempo volta para você; não achou, executa e guarda no escaninho — despejando o
menos usado recentemente (LRU) e respeitando o TTL.</p></header>
<div class="placar">%d hits · %d misses · taxa %.0f%% · tempo %ds → %ds (economia de %ds, %.0f%%) · ocupação %s de %s · TTL %d min<br>%s</div>
<div class="parede">%s</div>
<section>
<h2>Simular outro pipeline</h2>
<p>Cole a configuração JSON (<code>capacidade_bytes</code>, <code>ttl_min</code>,
<code>jobs[]</code> com entradas/comando/ambiente/tamanho/duração/minuto) e simule.</p>
<textarea id="entrada">{"capacidade_bytes":1073741824,"ttl_min":240,"jobs":[
{"nome":"instalar-deps","entradas":[{"nome":"lockfile","hash":"lock-v42"}],"comando":"instalar --congelado","ambiente":{"SO":"ubuntu-24.04"},"tamanho_bytes":503316480,"duracao_seg":95,"minuto":0},
{"nome":"instalar-deps","entradas":[{"nome":"lockfile","hash":"lock-v42"}],"comando":"instalar --congelado","ambiente":{"SO":"ubuntu-24.04"},"tamanho_bytes":503316480,"duracao_seg":95,"minuto":40}]}</textarea><br>
<button onclick="simular()">Simular nos escaninhos</button>
<pre id="saida">aguardando…</pre>
</section>
<script>
async function simular(){
  const r = await fetch('/api/simular', {method:'POST',
    headers:{'Content-Type':'application/json'},
    body: document.getElementById('entrada').value});
  const d = await r.json();
  document.getElementById('saida').textContent = d.erro || (d.veredito +
    '\n' + d.hits + ' hits · ' + d.misses + ' misses · economia de ' + d.economia_seg + 's\n' +
    d.passos.map(p => '[min ' + p.minuto + '] ' + p.job + ': ' + p.resultado).join('\n'));
}
</script></body></html>`,
		r.Hits, r.Misses, r.TaxaHitPct, r.TempoSemCache, r.TempoComCache,
		r.EconomiaSeg, r.EconomiaPct, HumanoBytes(r.OcupacaoBytes),
		HumanoBytes(r.CapacidadeBytes), r.TTLMin, html.EscapeString(r.Veredito),
		slots.String())
}
