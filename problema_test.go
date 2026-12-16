package main

import (
	"strings"
	"testing"
)

func analisar(t *testing.T, json string) *Analise {
	t.Helper()
	a, err := analisarProblema([]byte(json))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	return a
}

func TestDemoDeterministica(t *testing.T) {
	d1, d2 := rodarDemo(), rodarDemo()
	if d1 != d2 {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"ARA 168", "CAUSA-RAIZ", "Ishikawa 6M", "fazer agora", "Próximos passos", "2026-12-16"} {
		if !strings.Contains(d1, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
	a := demoAnalise()
	if a.Profundidade != 5 || a.StatusProfundidade != "completa" {
		t.Errorf("profundidade = %d (%s), quero 5 (completa)", a.Profundidade, a.StatusProfundidade)
	}
	if a.TotalCausas != 8 || a.CategoriasCobertas != 6 || a.CoberturaPct != 100 {
		t.Errorf("ishikawa = %d causas, %d cat, %d%%", a.TotalCausas, a.CategoriasCobertas, a.CoberturaPct)
	}
	if a.IndiceMaturidade != 90 { // 30 profundidade + 30 cobertura + 30 plano (há vencida)
		t.Errorf("maturidade = %d, quero 90", a.IndiceMaturidade)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := graficoSVG(), graficoSVG()
	if g1 != g2 {
		t.Fatal("gráfico não é determinístico byte a byte")
	}
	for _, trecho := range []string{"<svg", "PROBLEMA", "Método", "Meio ambiente", "Causa-raiz:"} {
		if !strings.Contains(g1, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}

func TestCadeiaRasaEProfunda(t *testing.T) {
	rasa := analisar(t, `{"problema":"x","porques":["a","b"]}`)
	if rasa.StatusProfundidade != "rasa" || rasa.CausaRaiz != "b" || len(rasa.Avisos) == 0 {
		t.Errorf("rasa: %+v", rasa)
	}
	profunda := analisar(t, `{"problema":"x","porques":["a","b","c","d","e","f"]}`)
	if profunda.StatusProfundidade != "profunda" || !profunda.Cadeia[5].Raiz {
		t.Errorf("profunda: %+v", profunda)
	}
}

func TestValidacoesCadeia(t *testing.T) {
	casos := []string{
		`{"porques":["a"]}`,                          // sem problema
		`{"problema":"x"}`,                           // sem porquês
		`{"problema":"x","porques":["a",""]}`,        // elo vazio
		`{"problema":"x","porques":["a","A"]}`,       // elo repetido
		`{"problema":"x","porques":["a"],"campo":1}`, // campo desconhecido
		`{"problema":"x","porques":["a"],"data_referencia":"16/12/2026"}`,
		`não é json`,
	}
	for _, c := range casos {
		if _, err := analisarProblema([]byte(c)); err == nil {
			t.Errorf("esperava erro para %s", c)
		}
	}
}

func TestIshikawaNormalizaEValida(t *testing.T) {
	a := analisar(t, `{"problema":"x","porques":["a","b","c","d","e"],
		"ishikawa":{"Método":["m1","m2"],"mão de obra":["p1"],"MEIO AMBIENTE":["e1"]}}`)
	if a.TotalCausas != 4 || a.CategoriasCobertas != 3 || a.CoberturaPct != 50 {
		t.Errorf("totais: %d causas %d cat %d%%", a.TotalCausas, a.CategoriasCobertas, a.CoberturaPct)
	}
	if a.CategoriaDominante != "Método" {
		t.Errorf("dominante = %q", a.CategoriaDominante)
	}
	if len(a.Ishikawa) != 6 || a.Ishikawa[1].Total != 0 {
		t.Errorf("categorias fora da ordem 6M: %+v", a.Ishikawa)
	}
	if _, err := analisarProblema([]byte(
		`{"problema":"x","porques":["a"],"ishikawa":{"sorte":["s"]}}`)); err == nil {
		t.Error("categoria desconhecida deveria falhar")
	}
	if _, err := analisarProblema([]byte(
		`{"problema":"x","porques":["a"],"ishikawa":{"metodo":[" "]}}`)); err == nil {
		t.Error("causa vazia deveria falhar")
	}
}

func TestPriorizacaoQuadrantesERanking(t *testing.T) {
	a := analisar(t, `{"problema":"x","porques":["a","b","c","d","e"],"data_referencia":"2026-12-16","acoes":[
		{"acao":"grande e difícil","responsavel":"Ana","prazo":"2027-02-01","impacto":5,"esforco":5},
		{"acao":"rápida e forte","responsavel":"Bia","prazo":"2026-12-20","impacto":5,"esforco":1},
		{"acao":"fraca e difícil","responsavel":"Cid","prazo":"2026-12-20","impacto":1,"esforco":5},
		{"acao":"fraca e fácil","responsavel":"Duda","prazo":"2026-12-16","impacto":2,"esforco":1}]}`)
	esperado := []string{"rápida e forte", "grande e difícil", "fraca e fácil", "fraca e difícil"}
	for i, nome := range esperado {
		if a.Ranking[i].Acao != nome || a.Ranking[i].Posicao != i+1 {
			t.Errorf("posição %d = %q, quero %q", i+1, a.Ranking[i].Acao, nome)
		}
	}
	if a.Ranking[0].Pontuacao != 9 || a.Ranking[0].Quadrante != "fazer agora" {
		t.Errorf("topo: %+v", a.Ranking[0])
	}
	if a.Quadrantes["planejar"] != 1 || a.Quadrantes["evitar"] != 1 ||
		a.Quadrantes["quando sobrar tempo"] != 1 {
		t.Errorf("quadrantes: %v", a.Quadrantes)
	}
	if a.Ranking[2].Situacao != "hoje" || *a.Ranking[2].DiasRestantes != 0 {
		t.Errorf("prazo de hoje: %+v", a.Ranking[2])
	}
}

func TestPlanoVencidasPrimeiro(t *testing.T) {
	a := demoAnalise()
	if len(a.ProximosPassos) != 3 || !strings.HasPrefix(a.ProximosPassos[0], "URGENTE") {
		t.Errorf("próximos passos: %v", a.ProximosPassos)
	}
	vencida := false
	for _, ac := range a.Ranking {
		if ac.Situacao == "vencida" && *ac.DiasRestantes == -1 {
			vencida = true
		}
	}
	if !vencida {
		t.Error("ação vencida de 2026-12-15 não detectada")
	}
}

func TestValidacoesAcoes(t *testing.T) {
	base := `"problema":"x","porques":["a"]`
	casos := []string{
		`{` + base + `,"acoes":[{"acao":"","responsavel":"Ana","prazo":"2026-12-20","impacto":3,"esforco":3}]}`,
		`{` + base + `,"acoes":[{"acao":"a","responsavel":"","prazo":"2026-12-20","impacto":3,"esforco":3}]}`,
		`{` + base + `,"acoes":[{"acao":"a","responsavel":"Ana","prazo":"20/12/2026","impacto":3,"esforco":3}]}`,
		`{` + base + `,"acoes":[{"acao":"a","responsavel":"Ana","prazo":"2026-12-20","impacto":6,"esforco":3}]}`,
		`{` + base + `,"acoes":[{"acao":"a","responsavel":"Ana","prazo":"2026-12-20","impacto":3,"esforco":0}]}`,
	}
	for _, c := range casos {
		if _, err := analisarProblema([]byte(c)); err == nil {
			t.Errorf("esperava erro para %s", c)
		}
	}
}

func TestSemAcoesNemIshikawaAvisa(t *testing.T) {
	a := analisar(t, `{"problema":"x","porques":["a","b","c","d","e"]}`)
	if a.CategoriaDominante != "—" || len(a.ProximosPassos) != 1 || len(a.Avisos) < 2 {
		t.Errorf("avisos/passos: %v %v", a.Avisos, a.ProximosPassos)
	}
	if a.Ranking == nil {
		t.Error("ranking deveria ser lista vazia, não null")
	}
}
