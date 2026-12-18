<p align="center"><img src="assets/demo.gif" alt="ARA 1800 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1800 logo" width="120"></p>

# ARA 1800 — Roteirista de Rotas · Ônibus Urbano

**Ônibus diretos e alternativas com uma baldeação, ordenados pelo tempo real porta a porta — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1800/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1800 planeja viagens de ônibus urbano a partir de uma rede que você fornece: encontra linhas diretas e alternativas com uma baldeação entre dois pontos, soma caminhada, espera média (metade do intervalo) e tempo de viagem por trecho, totaliza tarifas e ordena cada alternativa pelo tempo total.

- Mapa em fita de rota com os pontos da melhor linha
- Busca direta + uma baldeação na sua própria rede de pontos
- Espera estimada como metade do intervalo, tarifas somadas por embarque
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1800](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1800 demo
./bin/ara1800 plan exemplo/rotas.json
./bin/ara1800 grafico assets/grafico.svg
./bin/ara1800 serve   # http://127.0.0.1:18000
make check
```

## Demo determinística

```text
ARA 1800 — Urban Bus Route Planner (demo, 2026-12-18)
Praça Central -> Universidade · 5 alternatives
1. 101          direct             total  27.0 min (walk 4.0 + wait 5.0 + ride 18.0) · 4 stops · fare 4.50
2. 204          direct             total  27.5 min (walk 4.0 + wait 7.5 + ride 16.0) · 3 stops · fare 4.50
3. 310          direct             total  31.0 min (walk 4.0 + wait 4.0 + ride 23.0) · 4 stops · fare 5.00
4. 412 + 101    via Mercado        total  33.0 min (walk 4.0 + wait 11.0 + ride 18.0) · 4 stops · fare 9.00
5. 412 + 518    via Bairro Alto    total  38.0 min (walk 4.0 + wait 16.0 + ride 18.0) · 4 stops · fare 9.00
best 27.0 min · cheapest fare 4.50
```

## Entrada de exemplo

[`exemplo/rotas.json`](exemplo/rotas.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1800","porta":18000}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/plan` | análise principal (corpo JSON) |

## Testes

```bash
make check
```

## Privacidade

Local-first: o servidor escuta só em `127.0.0.1:18000`, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Limites honestos: planejador local sobre dados que você fornece. Tempos são estimativas (espera = metade do intervalo); não tem trânsito ao vivo, GPS nem tabela oficial e não substitui a informação oficial do órgão de transporte.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
