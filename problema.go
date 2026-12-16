package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Núcleo do ARA 168 — Resolução de Problemas.
// Método estruturado em quatro movimentos, tudo local e determinístico:
//  1. 5 porquês: cadeia de causas até a causa-raiz, com validação de profundidade.
//  2. Ishikawa simplificado: causas agrupadas nas categorias 6M.
//  3. Priorização impacto × esforço: quadrantes e ranking das ações.
//  4. Plano de ação: ação, responsável e prazo, com próximos passos.

type AcaoEntrada struct {
	Acao        string `json:"acao"`
	Causa       string `json:"causa,omitempty"`
	Responsavel string `json:"responsavel"`
	Prazo       string `json:"prazo"`   // AAAA-MM-DD
	Impacto     int    `json:"impacto"` // 1..5
	Esforco     int    `json:"esforco"` // 1..5
}

type ProblemaEntrada struct {
	Titulo         string              `json:"titulo"`
	Problema       string              `json:"problema"`
	DataReferencia string              `json:"data_referencia,omitempty"` // AAAA-MM-DD
	Porques        []string            `json:"porques"`
	Ishikawa       map[string][]string `json:"ishikawa"`
	Acoes          []AcaoEntrada       `json:"acoes"`
}

// Categorias 6M na ordem canônica do diagrama.
var categorias6M = []struct{ Chave, Rotulo string }{
	{"metodo", "Método"},
	{"maquina", "Máquina"},
	{"mao_de_obra", "Mão de obra"},
	{"material", "Material"},
	{"medida", "Medida"},
	{"meio_ambiente", "Meio ambiente"},
}

type EloPorque struct {
	Nivel    int    `json:"nivel"`
	Pergunta string `json:"pergunta"`
	Resposta string `json:"resposta"`
	Raiz     bool   `json:"causa_raiz"`
}

type CategoriaIshikawa struct {
	Chave  string   `json:"chave"`
	Rotulo string   `json:"rotulo"`
	Causas []string `json:"causas"`
	Total  int      `json:"total"`
}

type AcaoAnalisada struct {
	Posicao       int    `json:"posicao"`
	Acao          string `json:"acao"`
	Causa         string `json:"causa,omitempty"`
	Responsavel   string `json:"responsavel"`
	Prazo         string `json:"prazo"`
	Impacto       int    `json:"impacto"`
	Esforco       int    `json:"esforco"`
	Pontuacao     int    `json:"pontuacao"` // impacto*2 - esforço
	Quadrante     string `json:"quadrante"`
	Situacao      string `json:"situacao_prazo"` // vencida | hoje | próxima | futura | sem referência
	DiasRestantes *int   `json:"dias_restantes,omitempty"`
}

type Analise struct {
	Titulo             string              `json:"titulo"`
	Problema           string              `json:"problema"`
	DataReferencia     string              `json:"data_referencia,omitempty"`
	Cadeia             []EloPorque         `json:"cadeia_5_porques"`
	Profundidade       int                 `json:"profundidade"`
	StatusProfundidade string              `json:"status_profundidade"`
	CausaRaiz          string              `json:"causa_raiz"`
	Ishikawa           []CategoriaIshikawa `json:"ishikawa_6m"`
	TotalCausas        int                 `json:"total_causas_ishikawa"`
	CategoriasCobertas int                 `json:"categorias_cobertas"`
	CoberturaPct       int                 `json:"cobertura_6m_pct"`
	CategoriaDominante string              `json:"categoria_dominante"`
	Ranking            []AcaoAnalisada     `json:"ranking_acoes"`
	Quadrantes         map[string]int      `json:"quadrantes"`
	ProximosPassos     []string            `json:"proximos_passos"`
	IndiceMaturidade   int                 `json:"indice_maturidade"` // 0..100
	Avisos             []string            `json:"avisos"`
}

func normalizarChave(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'á', 'à', 'â', 'ã':
			r = 'a'
		case 'é', 'ê':
			r = 'e'
		case 'í':
			r = 'i'
		case 'ó', 'ô', 'õ':
			r = 'o'
		case 'ú':
			r = 'u'
		case 'ç':
			r = 'c'
		}
		if unicode.IsSpace(r) || r == '-' {
			r = '_'
		}
		b.WriteRune(r)
	}
	return b.String()
}

func quadrante(impacto, esforco int) string {
	alto, baixoEsforco := impacto >= 4, esforco <= 2
	switch {
	case alto && baixoEsforco:
		return "fazer agora"
	case alto && !baixoEsforco:
		return "planejar"
	case !alto && baixoEsforco:
		return "quando sobrar tempo"
	default:
		return "evitar"
	}
}

func analisarProblema(dados []byte) (*Analise, error) {
	var e ProblemaEntrada
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	e.Titulo = strings.TrimSpace(e.Titulo)
	e.Problema = strings.TrimSpace(e.Problema)
	if e.Problema == "" {
		return nil, fmt.Errorf("campo \"problema\" é obrigatório: descreva o sintoma observado")
	}
	if e.Titulo == "" {
		e.Titulo = "Problema sem título"
	}

	var ref *time.Time
	if strings.TrimSpace(e.DataReferencia) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(e.DataReferencia))
		if err != nil {
			return nil, fmt.Errorf("data_referencia %q inválida (use AAAA-MM-DD)", e.DataReferencia)
		}
		ref = &t
	}

	// 1) Cadeia dos 5 porquês.
	if len(e.Porques) == 0 {
		return nil, fmt.Errorf("informe ao menos um \"porquê\" em porques[]: a cadeia leva à causa-raiz")
	}
	if len(e.Porques) > 10 {
		return nil, fmt.Errorf("cadeia com %d porquês é longa demais (máx. 10): provavelmente há dois problemas misturados", len(e.Porques))
	}
	a := &Analise{Titulo: e.Titulo, Problema: e.Problema, DataReferencia: e.DataReferencia,
		Quadrantes: map[string]int{"fazer agora": 0, "planejar": 0, "quando sobrar tempo": 0, "evitar": 0},
		Avisos:     []string{}}
	anterior := ""
	for i, p := range e.Porques {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, fmt.Errorf("porques[%d] está vazio: cada elo precisa de uma causa concreta", i)
		}
		if strings.EqualFold(p, anterior) {
			return nil, fmt.Errorf("porques[%d] repete o elo anterior: avance uma camada de causa", i)
		}
		anterior = p
		pergunta := "Por que isso acontece?"
		if i == 0 {
			pergunta = "Por que o problema acontece?"
		}
		a.Cadeia = append(a.Cadeia, EloPorque{Nivel: i + 1, Pergunta: pergunta, Resposta: p, Raiz: i == len(e.Porques)-1})
	}
	a.Profundidade = len(e.Porques)
	a.CausaRaiz = a.Cadeia[len(a.Cadeia)-1].Resposta
	switch {
	case a.Profundidade < 3:
		a.StatusProfundidade = "rasa"
		a.Avisos = append(a.Avisos, "cadeia rasa: com menos de 3 porquês você ainda está no sintoma, não na causa")
	case a.Profundidade < 5:
		a.StatusProfundidade = "em andamento"
		a.Avisos = append(a.Avisos, "cadeia em andamento: tente chegar a 5 porquês antes de fechar a causa-raiz")
	case a.Profundidade == 5:
		a.StatusProfundidade = "completa"
	default:
		a.StatusProfundidade = "profunda"
		a.Avisos = append(a.Avisos, "cadeia profunda (mais de 5): confira se a causa-raiz ainda é acionável pela equipe")
	}

	// 2) Ishikawa 6M.
	validas := map[string]string{}
	for _, c := range categorias6M {
		validas[c.Chave] = c.Rotulo
	}
	agrupadas := map[string][]string{}
	for chaveBruta, causas := range e.Ishikawa {
		chave := normalizarChave(chaveBruta)
		if _, ok := validas[chave]; !ok {
			return nil, fmt.Errorf("categoria de Ishikawa desconhecida %q (use as 6M: metodo, maquina, mao_de_obra, material, medida, meio_ambiente)", chaveBruta)
		}
		for _, c := range causas {
			c = strings.TrimSpace(c)
			if c == "" {
				return nil, fmt.Errorf("causa vazia na categoria %q", chaveBruta)
			}
			agrupadas[chave] = append(agrupadas[chave], c)
		}
	}
	maior := -1
	for _, c := range categorias6M {
		causas := agrupadas[c.Chave]
		if causas == nil {
			causas = []string{}
		}
		a.Ishikawa = append(a.Ishikawa, CategoriaIshikawa{Chave: c.Chave, Rotulo: c.Rotulo, Causas: causas, Total: len(causas)})
		a.TotalCausas += len(causas)
		if len(causas) > 0 {
			a.CategoriasCobertas++
		}
		if len(causas) > maior {
			maior, a.CategoriaDominante = len(causas), c.Rotulo
		}
	}
	if a.TotalCausas == 0 {
		a.CategoriaDominante = "—"
		a.Avisos = append(a.Avisos, "Ishikawa vazio: levante causas nas 6M para não depender de uma única hipótese")
	}
	a.CoberturaPct = a.CategoriasCobertas * 100 / 6
	if a.CategoriasCobertas > 0 && a.CategoriasCobertas < 6 {
		a.Avisos = append(a.Avisos, fmt.Sprintf("Ishikawa cobre %d de 6 categorias: as vazias podem esconder a causa real", a.CategoriasCobertas))
	}

	// 3+4) Priorização e plano de ação.
	if len(e.Acoes) == 0 {
		a.Avisos = append(a.Avisos, "sem ações: causa-raiz sem plano vira só diagnóstico")
	}
	for i, ac := range e.Acoes {
		ac.Acao = strings.TrimSpace(ac.Acao)
		ac.Responsavel = strings.TrimSpace(ac.Responsavel)
		if ac.Acao == "" {
			return nil, fmt.Errorf("acoes[%d].acao está vazia", i)
		}
		if ac.Responsavel == "" {
			return nil, fmt.Errorf("acoes[%d] (%q) sem responsável: ação sem dono não acontece", i, ac.Acao)
		}
		if ac.Impacto < 1 || ac.Impacto > 5 || ac.Esforco < 1 || ac.Esforco > 5 {
			return nil, fmt.Errorf("acoes[%d] (%q): impacto e esforço devem estar entre 1 e 5", i, ac.Acao)
		}
		prazo, err := time.Parse("2006-01-02", strings.TrimSpace(ac.Prazo))
		if err != nil {
			return nil, fmt.Errorf("acoes[%d] (%q): prazo %q inválido (use AAAA-MM-DD)", i, ac.Acao, ac.Prazo)
		}
		aa := AcaoAnalisada{Acao: ac.Acao, Causa: strings.TrimSpace(ac.Causa), Responsavel: ac.Responsavel,
			Prazo: prazo.Format("2006-01-02"), Impacto: ac.Impacto, Esforco: ac.Esforco,
			Pontuacao: ac.Impacto*2 - ac.Esforco, Quadrante: quadrante(ac.Impacto, ac.Esforco),
			Situacao: "sem referência"}
		if ref != nil {
			dias := int(prazo.Sub(*ref).Hours() / 24)
			aa.DiasRestantes = &dias
			switch {
			case dias < 0:
				aa.Situacao = "vencida"
			case dias == 0:
				aa.Situacao = "hoje"
			case dias <= 7:
				aa.Situacao = "próxima"
			default:
				aa.Situacao = "futura"
			}
		}
		a.Quadrantes[aa.Quadrante]++
		a.Ranking = append(a.Ranking, aa)
	}
	if a.Ranking == nil {
		a.Ranking = []AcaoAnalisada{}
	}
	sort.SliceStable(a.Ranking, func(i, j int) bool {
		x, y := a.Ranking[i], a.Ranking[j]
		if x.Pontuacao != y.Pontuacao {
			return x.Pontuacao > y.Pontuacao
		}
		if x.Impacto != y.Impacto {
			return x.Impacto > y.Impacto
		}
		if x.Esforco != y.Esforco {
			return x.Esforco < y.Esforco
		}
		if x.Prazo != y.Prazo {
			return x.Prazo < y.Prazo
		}
		return x.Acao < y.Acao
	})
	for i := range a.Ranking {
		a.Ranking[i].Posicao = i + 1
	}
	// Próximos passos: vencidas primeiro (pelo prazo), depois o topo do ranking.
	porPrazo := append([]AcaoAnalisada{}, a.Ranking...)
	sort.SliceStable(porPrazo, func(i, j int) bool { return porPrazo[i].Prazo < porPrazo[j].Prazo })
	a.ProximosPassos = []string{}
	for _, ac := range porPrazo {
		if ac.Situacao == "vencida" {
			a.ProximosPassos = append(a.ProximosPassos,
				fmt.Sprintf("URGENTE — %s (%s, prazo %s vencido)", ac.Acao, ac.Responsavel, ac.Prazo))
		}
	}
	for _, ac := range a.Ranking {
		if len(a.ProximosPassos) >= 3 {
			break
		}
		if ac.Situacao == "vencida" {
			continue
		}
		a.ProximosPassos = append(a.ProximosPassos,
			fmt.Sprintf("%s — %s até %s [%s]", ac.Acao, ac.Responsavel, ac.Prazo, ac.Quadrante))
	}
	if len(a.ProximosPassos) == 0 {
		a.ProximosPassos = append(a.ProximosPassos, "Definir a primeira ação contra a causa-raiz, com responsável e prazo.")
	}

	// Índice de maturidade da análise (0..100), transparente e reproduzível:
	// profundidade (até 30) + cobertura 6M (até 30) + plano (até 40).
	prof := a.Profundidade
	if prof > 5 {
		prof = 5
	}
	plano := 0
	if len(a.Ranking) > 0 {
		plano = 20
		if a.Quadrantes["fazer agora"] > 0 {
			plano += 10
		}
		vencidas := 0
		for _, ac := range a.Ranking {
			if ac.Situacao == "vencida" {
				vencidas++
			}
		}
		if vencidas == 0 {
			plano += 10
		}
	}
	a.IndiceMaturidade = prof*6 + a.CategoriasCobertas*5 + plano
	return a, nil
}
