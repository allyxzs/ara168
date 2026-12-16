package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha o diagrama da demo: espinha de peixe (Ishikawa 6M)
// apontando para o problema, com a causa-raiz dos 5 porquês em destaque.
// Determinístico byte a byte (sem relógio, sem aleatório).
func graficoSVG() string {
	a := demoAnalise()
	const largura, altura = 1000, 560
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Ishikawa 6M e causa-raiz do caso %s">`+"\n",
		largura, altura, largura, altura, html.EscapeString(a.Titulo))
	b.WriteString(`<defs><linearGradient id="fundo" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#04122e"/><stop offset="1" stop-color="#0a2a5e"/></linearGradient>` +
		`<linearGradient id="neon" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#38bdf8"/><stop offset="1" stop-color="#2563eb"/></linearGradient></defs>` + "\n")
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="url(#fundo)"/>`+"\n", largura, altura)
	b.WriteString(`<rect x="14" y="14" width="972" height="532" rx="22" fill="none" stroke="#1d4ed8" stroke-width="1.5" opacity="0.7"/>` + "\n")
	fmt.Fprintf(&b, `<text x="500" y="52" text-anchor="middle" font-family="Verdana,sans-serif" font-size="25" font-weight="bold" fill="#e0f2fe">ARA 168 — %s</text>`+"\n", html.EscapeString(a.Titulo))
	fmt.Fprintf(&b, `<text x="500" y="78" text-anchor="middle" font-family="monospace" font-size="13" fill="#7dd3fc">Ishikawa 6M · %d causas · cobertura %d%% · maturidade %d/100 · referência %s</text>`+"\n",
		a.TotalCausas, a.CoberturaPct, a.IndiceMaturidade, a.DataReferencia)

	// Espinha dorsal horizontal apontando para a cabeça (problema).
	const espinhaY, espinhaX1, espinhaX2 = 280, 70, 760
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="url(#neon)" stroke-width="5" stroke-linecap="round"/>`+"\n",
		espinhaX1, espinhaY, espinhaX2, espinhaY)
	// Cabeça do peixe: o problema.
	b.WriteString(`<rect x="760" y="218" width="200" height="124" rx="18" fill="#0b2f66" stroke="#38bdf8" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="860" y="248" text-anchor="middle" font-family="Verdana,sans-serif" font-size="12" letter-spacing="2" fill="#7dd3fc">PROBLEMA</text>` + "\n")
	for i, linha := range quebrarTexto(a.Problema, 26) {
		if i > 3 {
			break
		}
		fmt.Fprintf(&b, `<text x="860" y="%d" text-anchor="middle" font-family="Verdana,sans-serif" font-size="12.5" fill="#e0f2fe">%s</text>`+"\n",
			272+i*17, html.EscapeString(linha))
	}

	// Seis costelas: três para cima, três para baixo, na ordem 6M.
	xs := []int{170, 370, 570, 170, 370, 570}
	for i, cat := range a.Ishikawa {
		cima := i < 3
		xBase := xs[i]
		xPonta, yPonta := xBase-90, espinhaY-128
		yRotulo := yPonta - 34
		if !cima {
			yPonta = espinhaY + 128
			yRotulo = yPonta + 52
		}
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#38bdf8" stroke-width="3" stroke-linecap="round" opacity="0.9"/>`+"\n",
			xBase, espinhaY, xPonta, yPonta)
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="17" fill="#082a57" stroke="#38bdf8" stroke-width="2"/>`+"\n", xPonta, yPonta)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Verdana,sans-serif" font-size="15" font-weight="bold" fill="#e0f2fe">%d</text>`+"\n",
			xPonta, yPonta+5, cat.Total)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Verdana,sans-serif" font-size="14" font-weight="bold" fill="#bae6fd">%s</text>`+"\n",
			xPonta, yRotulo, html.EscapeString(cat.Rotulo))
		// Causas ao longo da costela, em texto pequeno.
		for j, causa := range cat.Causas {
			if j > 1 {
				break
			}
			t := 0.38 + float64(j)*0.34
			cx := float64(xBase) + (float64(xPonta)-float64(xBase))*t
			cy := float64(espinhaY) + (float64(yPonta)-float64(espinhaY))*t
			ancora := "end"
			if cima {
				cy -= 8
			} else {
				cy += 16
			}
			fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="%s" font-family="Verdana,sans-serif" font-size="10.5" fill="#93c5fd">%s</text>`+"\n",
				cx-6, cy, ancora, html.EscapeString(encurtar(causa, 34)))
		}
	}

	// Rodapé: cadeia resumida e causa-raiz.
	fmt.Fprintf(&b, `<text x="500" y="500" text-anchor="middle" font-family="monospace" font-size="12" fill="#7dd3fc">5 porquês: profundidade %d (%s) · quadrantes: fazer agora %d · planejar %d · quando sobrar tempo %d · evitar %d</text>`+"\n",
		a.Profundidade, a.StatusProfundidade, a.Quadrantes["fazer agora"], a.Quadrantes["planejar"],
		a.Quadrantes["quando sobrar tempo"], a.Quadrantes["evitar"])
	fmt.Fprintf(&b, `<text x="500" y="526" text-anchor="middle" font-family="Verdana,sans-serif" font-size="13.5" font-weight="bold" fill="#f0f9ff">Causa-raiz: %s</text>`+"\n",
		html.EscapeString(encurtar(a.CausaRaiz, 96)))
	b.WriteString("</svg>\n")
	return b.String()
}

func encurtar(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

func quebrarTexto(s string, largura int) []string {
	palavras := strings.Fields(s)
	linhas := []string{}
	atual := ""
	for _, p := range palavras {
		if atual != "" && len([]rune(atual))+1+len([]rune(p)) > largura {
			linhas = append(linhas, atual)
			atual = p
		} else if atual == "" {
			atual = p
		} else {
			atual += " " + p
		}
	}
	if atual != "" {
		linhas = append(linhas, atual)
	}
	return linhas
}
