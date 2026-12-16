package main

import "fmt"

// SVG determinístico: escaninhos + barras de tempo com/sem cache.
func GraficoSVG() string {
	r := RelatorioDemo()
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="980" height="440" viewBox="0 0 980 440" font-family="monospace">
<rect width="100%%" height="100%%" fill="#3d2c1e"/>
<text x="36" y="48" font-size="24" fill="#f3e7cf">ARA 748 · Cache de CI</text>
<text x="36" y="76" font-size="13" fill="#cbb68f">pipelines rápidas reaproveitando o que não mudou</text>
`)
	// escaninhos
	for i, p := range r.Passos {
		x := 36 + (i%6)*152
		y := 104 + (i/6)*118
		cor := "#7a5c38"
		if p.Resultado == "hit" {
			cor = "#2e6e3c"
		} else if p.Resultado == "expirado" || p.Resultado == "grande demais" {
			cor = "#a03a2a"
		}
		s += fmt.Sprintf(`<rect x="%d" y="%d" width="138" height="102" fill="#543d26" stroke="#2c1f13" stroke-width="4"/>
<rect x="%d" y="%d" width="118" height="26" fill="#efe3c2"/>
<rect x="%d" y="%d" width="118" height="8" fill="%s"/>
<text x="%d" y="%d" font-size="11" fill="#33302a" text-anchor="middle">%s</text>
<text x="%d" y="%d" font-size="15" fill="#f3e7cf" text-anchor="middle">%s</text>
<text x="%d" y="%d" font-size="10" fill="#cbb68f" text-anchor="middle">%s…</text>
`, x, y, x+10, y+10, x+10, y+94, cor, x+69, y+27, p.Job, x+69, y+66, p.Resultado, x+69, y+88, p.Chave[:8])
	}
	// barras de tempo
	largSem := 700
	largCom := 0
	if r.TempoSemCache > 0 {
		largCom = largSem * r.TempoComCache / r.TempoSemCache
	}
	s += fmt.Sprintf(`<text x="36" y="372" font-size="13" fill="#f3e7cf">sem cache %ds</text>
<rect x="190" y="358" width="%d" height="18" fill="#a03a2a"/>
<text x="36" y="402" font-size="13" fill="#f3e7cf">com cache %ds</text>
<rect x="190" y="388" width="%d" height="18" fill="#2e6e3c"/>
<text x="36" y="430" font-size="12" fill="#cbb68f">%s · economia de %ds (%.0f%%)</text>
</svg>
`, r.TempoSemCache, largSem, r.TempoComCache, largCom, r.Veredito, r.EconomiaSeg, r.EconomiaPct)
	return s
}
