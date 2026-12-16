package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// A demo analisa o problema fictício de exemplo/problema.json, embutido no
// binário, com data de referência fixa (2026-12-16): mesmos valores em
// qualquer máquina, totalmente offline.

//go:embed exemplo/problema.json
var problemaExemplo []byte

func demoAnalise() *Analise {
	a, err := analisarProblema(problemaExemplo)
	if err != nil {
		panic("exemplo inválido: " + err.Error())
	}
	return a
}

func rodarDemo() string {
	a := demoAnalise()
	var b strings.Builder
	b.WriteString("ARA 168 — Resolução de Problemas · do sintoma à causa-raiz\n")
	fmt.Fprintf(&b, "Caso fictício: %s (referência %s)\n", a.Titulo, a.DataReferencia)
	fmt.Fprintf(&b, "Problema: %s\n\n", a.Problema)
	b.WriteString("Árvore dos 5 porquês:\n")
	for _, elo := range a.Cadeia {
		marca := ""
		if elo.Raiz {
			marca = "  ← CAUSA-RAIZ"
		}
		fmt.Fprintf(&b, "  %s%d. %s%s\n", strings.Repeat("  ", elo.Nivel-1), elo.Nivel, elo.Resposta, marca)
	}
	fmt.Fprintf(&b, "\nProfundidade: %d porquês (%s) · índice de maturidade da análise: %d/100\n",
		a.Profundidade, a.StatusProfundidade, a.IndiceMaturidade)
	fmt.Fprintf(&b, "\nIshikawa 6M — %d causas em %d/6 categorias (cobertura %d%%, dominante: %s):\n",
		a.TotalCausas, a.CategoriasCobertas, a.CoberturaPct, a.CategoriaDominante)
	for _, c := range a.Ishikawa {
		fmt.Fprintf(&b, "  %-14s %d  %s\n", c.Rotulo, c.Total, strings.Join(c.Causas, " · "))
	}
	b.WriteString("\nRanking impacto × esforço (pontuação = impacto×2 − esforço):\n")
	for _, ac := range a.Ranking {
		fmt.Fprintf(&b, "  %d. [%+d] %s — %s até %s (%s, %s)\n",
			ac.Posicao, ac.Pontuacao, ac.Acao, ac.Responsavel, ac.Prazo, ac.Quadrante, ac.Situacao)
	}
	fmt.Fprintf(&b, "\nQuadrantes: fazer agora %d · planejar %d · quando sobrar tempo %d · evitar %d\n",
		a.Quadrantes["fazer agora"], a.Quadrantes["planejar"],
		a.Quadrantes["quando sobrar tempo"], a.Quadrantes["evitar"])
	b.WriteString("\nPróximos passos:\n")
	for i, p := range a.ProximosPassos {
		fmt.Fprintf(&b, "  %d. %s\n", i+1, p)
	}
	if len(a.Avisos) > 0 {
		b.WriteString("\nAvisos do método:\n")
		for _, av := range a.Avisos {
			fmt.Fprintf(&b, "  ⚠ %s\n", av)
		}
	}
	b.WriteString("\nNada saiu desta máquina: a análise é local, sem rede e sem telemetria.\n")
	return b.String()
}
