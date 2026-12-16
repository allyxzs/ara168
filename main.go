package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 168 — Resolução de Problemas
Do sintoma à causa-raiz: 5 porquês, Ishikawa 6M e plano de ação priorizado.

Uso:
  ara168 demo                          análise determinística offline (exemplo fictício)
  ara168 analisar <arquivo.json>       analisa o seu problema (JSON) e imprime o relatório
  ara168 serve [porta]                 painel web em http://127.0.0.1:1680
  ara168 grafico [arquivo]             diagrama SVG da demo (padrão: assets/grafico.svg)
  ara168 --version                     mostra a versão
  ara168 help                          esta ajuda

Tudo roda só nesta máquina: sem rede externa, sem telemetria, só biblioteca
padrão do Go. Formato do JSON: veja exemplo/problema.json e o README.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 168 Resolução de Problemas %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "erro: informe o arquivo (ex.: ara168 analisar exemplo/problema.json)")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		a, err := analisarProblema(dados)
		if err != nil {
			falhar(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(a); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 1680
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
