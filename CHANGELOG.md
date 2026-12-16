# Changelog

## 1.0.0 — 2026-12-16

- Lançamento do ARA 168 — Resolução de Problemas (Go, só biblioteca padrão),
  da família 1xx de Fundamentos & Aprendizado.
- Método estruturado em quatro movimentos: sessão de 5 porquês (cadeia de
  causas com validação de profundidade e causa-raiz), Ishikawa simplificado
  nas categorias 6M (contagem, cobertura e categoria dominante),
  priorização impacto × esforço (quadrantes e ranking) e plano de ação
  (responsável, prazo, situação e próximos passos).
- Índice de maturidade da análise (0–100) e avisos do método (cadeia rasa,
  categoria 6M vazia, diagnóstico sem plano).
- CLI `demo` (determinística, data de referência fixa), `analisar` com JSON
  do usuário, `grafico`, `serve` e `--version`.
- Painel web em `127.0.0.1:1680`: azul profundo, vidro fosco e neon azul,
  árvore de causas como herói, Ishikawa 6M clicável, modo guiado dos
  5 porquês e JSON editável; API com `/api/health`, `/api/demo` e
  `/api/analisar`.
- Diagrama SVG (espinha de peixe 6M + causa-raiz) gerado pelo próprio
  código, determinístico byte a byte.
