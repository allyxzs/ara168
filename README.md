# ARA 168 — Resolução de Problemas

![Demo do ARA 168: a árvore dos 5 porquês se revelando até a causa-raiz](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 168 — árvore de causas" width="120" align="left">

**Do sintoma à causa-raiz.** Método estruturado para problemas complexos:
árvore dos **5 porquês**, diagrama de **Ishikawa simplificado (6M)**,
**priorização impacto × esforço** e **plano de ação** com dono e prazo —
tudo rodando só na sua máquina, em Go, só com a biblioteca padrão.

<br clear="left">

## O que ele faz

Você descreve um problema em JSON (ou usa o modo guiado da página web) e o
ARA 168 devolve uma análise completa e reproduzível:

1. **Sessão de 5 porquês** — a cadeia de causas elo a elo, com validação de
   profundidade (rasa / em andamento / completa / profunda), detecção de elo
   vazio ou repetido e a **causa-raiz** destacada no fim da cadeia.
2. **Ishikawa simplificado** — causas agrupadas nas categorias **6M**
   (método, máquina, mão de obra, material, medida, meio ambiente; aceita
   grafias com acento e espaço, como `"mão de obra"`), com contagem por
   categoria, cobertura do diagrama e categoria dominante.
3. **Priorização impacto × esforço** — cada ação recebe pontuação
   (`impacto×2 − esforço`), cai num quadrante (**fazer agora**, **planejar**,
   **quando sobrar tempo**, **evitar**) e entra num ranking determinístico.
4. **Plano de ação** — ação, responsável e prazo validados; situação de cada
   prazo em relação à data de referência (vencida / hoje / próxima / futura)
   e os **próximos passos** (vencidas primeiro, depois o topo do ranking).
5. **Índice de maturidade da análise (0–100)** — transparente: profundidade
   da cadeia (até 30) + cobertura das 6M (até 30) + qualidade do plano
   (até 40). Avisos do método apontam cadeia rasa, categoria vazia ou
   diagnóstico sem plano.

## Exemplo conferido (saída real da demo)

`./bin/ara168 demo` analisa o caso fictício de
[`exemplo/problema.json`](exemplo/problema.json), com data de referência
fixa (2026-12-16) — mesma saída em qualquer máquina, totalmente offline:

```text
ARA 168 — Resolução de Problemas · do sintoma à causa-raiz
Caso fictício: Pedidos chegando atrasados (referência 2026-12-16)
Problema: Na loja fictícia, 3 em cada 10 pedidos chegam depois do prazo prometido

Árvore dos 5 porquês:
  1. Os pedidos saem do estoque no fim do dia, já sem janela de coleta
    2. A separação só começa quando o lote do dia fecha, às 16h
      3. Não existe onda de separação ao meio-dia nem prioridade por prazo
        4. O processo foi desenhado quando eram 20 pedidos por dia; hoje são 200
          5. Ninguém revisou o fluxo de expedição desde que o volume multiplicou por dez  ← CAUSA-RAIZ

Profundidade: 5 porquês (completa) · índice de maturidade da análise: 90/100

Ishikawa 6M — 8 causas em 6/6 categorias (cobertura 100%, dominante: Método):
  Método         2  Separação em lote único às 16h · Sem prioridade por prazo de entrega
  Máquina        1  Impressora de etiquetas lenta e única
  Mão de obra    2  Equipe de separação sem reforço no pico · Treinamento do novo sistema incompleto
  Material       1  Caixas do tamanho certo acabam no meio da semana
  Medida         1  Ninguém mede o horário real de saída por pedido
  Meio ambiente  1  Coleta da transportadora só passa uma vez ao dia

Ranking impacto × esforço (pontuação = impacto×2 − esforço):
  1. [+8] Criar onda de separação ao meio-dia para pedidos com prazo curto — Marina (operações) até 2026-12-19 (fazer agora, próxima)
  2. [+7] Medir horário de saída de cada pedido por uma semana — Rafael (dados) até 2026-12-18 (fazer agora, próxima)
  3. [+6] Negociar segunda coleta diária com a transportadora — Marina (operações) até 2027-01-10 (planejar, futura)
  4. [+5] Revisar o fluxo de expedição inteiro com a equipe — Marina (operações) até 2026-12-15 (planejar, vencida)
  5. [+4] Comprar segunda impressora de etiquetas — Paulo (compras) até 2026-12-23 (quando sobrar tempo, próxima)

Quadrantes: fazer agora 2 · planejar 2 · quando sobrar tempo 1 · evitar 0

Próximos passos:
  1. URGENTE — Revisar o fluxo de expedição inteiro com a equipe (Marina (operações), prazo 2026-12-15 vencido)
  2. Criar onda de separação ao meio-dia para pedidos com prazo curto — Marina (operações) até 2026-12-19 [fazer agora]
  3. Medir horário de saída de cada pedido por uma semana — Rafael (dados) até 2026-12-18 [fazer agora]

Nada saiu desta máquina: a análise é local, sem rede e sem telemetria.
```

## A interface

Dashboard escuro premium em azul profundo, cartões de vidro fosco e neon
azul. O herói é a **árvore de causas**: tronco luminoso com os elos dos
5 porquês em vidro, alternando o recuo, até o nó da causa-raiz aceso.
Ao lado, números grandes (maturidade, causas, cobertura), o Ishikawa 6M
com pílulas clicáveis por categoria, a tabela de priorização e o plano.
O **modo guiado** pergunta um “por quê?” de cada vez, com barra de
progresso, e dispara a análise ao completar a cadeia.

![Print da interface do ARA 168](assets/print.png)

![Diagrama Ishikawa 6M gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (o lançador compila o binário na primeira chamada).

```bash
./bin/ara168 demo                              # análise do caso fictício
./bin/ara168 analisar exemplo/problema.json    # o seu problema, em JSON
./bin/ara168 serve                             # painel em http://127.0.0.1:1680
./bin/ara168 grafico assets/grafico.svg        # diagrama SVG determinístico
./bin/ara168 --version
```

Ou pelos atalhos do `Makefile`: `make build|test|demo|grafico|serve|assets|check|clean`.

### Formato do JSON

```json
{
  "titulo": "Pedidos chegando atrasados",
  "problema": "3 em cada 10 pedidos chegam depois do prazo",
  "data_referencia": "2026-12-16",
  "porques": ["causa 1", "causa 2", "causa 3", "causa 4", "causa-raiz"],
  "ishikawa": {"metodo": ["..."], "maquina": ["..."], "mao_de_obra": ["..."],
               "material": ["..."], "medida": ["..."], "meio_ambiente": ["..."]},
  "acoes": [{"acao": "...", "causa": "...", "responsavel": "...",
             "prazo": "2026-12-19", "impacto": 5, "esforco": 2}]
}
```

Regras: `problema` e ao menos um porquê são obrigatórios; impacto e esforço
vão de 1 a 5; toda ação precisa de responsável e prazo `AAAA-MM-DD`;
categorias fora das 6M e campos desconhecidos são recusados com mensagem
clara. Veja o arquivo completo em [`exemplo/problema.json`](exemplo/problema.json).

## API local

Servidor só em `127.0.0.1:1680`, sem log de acesso, corpo limitado a 1 MiB:

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | página do painel (árvore de causas + modo guiado) |
| `/api/health` | GET | `{"ok":true,"agente":"ara168","porta":1680,...}` |
| `/api/demo` | GET | análise completa do caso fictício |
| `/api/analisar` | POST | análise do JSON enviado (400 com `{"erro":...}` se inválido) |

## Testes

```bash
make check   # go vet + go test + gráfico com diff + demo + analisar o exemplo
```

14 testes cobrem o núcleo (cadeia rasa/profunda e validações, normalização
e contagem das 6M, quadrantes e ranking, vencidas primeiro, validações das
ações), a demo e o gráfico determinísticos byte a byte e o servidor
(health, demo, POST válido/inválido, página e métodos).

## Privacidade

Local e privado por construção: o servidor escuta só em `127.0.0.1`, não há
rede externa, CDN, telemetria nem dependências — só a biblioteca padrão do
Go. Seus problemas, causas e planos nunca saem da sua máquina. O método
organiza o raciocínio; quem valida a causa-raiz com evidências é você e a
sua equipe.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [`LICENSE`](LICENSE).
