<p align="center"><img src="assets/demo.gif" alt="ARA 1800 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1800 logo" width="120"></p>

# ARA 1800 — Planificador de Rutas de Autobús Urbano

**Autobuses directos y alternativas con un transbordo, ordenados por tiempo real puerta a puerta — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1800/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1800 planifica viajes de autobús urbano desde una red que tú aportas: encuentra líneas directas y alternativas con un transbordo entre dos paradas, suma caminata, espera media (mitad del intervalo) y tiempo de viaje por tramo, totaliza tarifas y ordena cada alternativa por tiempo total.

- Mapa en cinta de ruta con las paradas de la mejor línea
- Búsqueda directa + un transbordo en tu propia red de paradas
- Espera estimada como mitad del intervalo, tarifas sumadas por embarque
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1800](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1800 demo
./bin/ara1800 plan exemplo/rotas.json
./bin/ara1800 grafico assets/grafico.svg
./bin/ara1800 serve   # http://127.0.0.1:18000
make check
```

## Demo determinista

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

## Entrada de ejemplo

[`exemplo/rotas.json`](exemplo/rotas.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1800","porta":18000}` — verificación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/plan` | análisis principal (cuerpo JSON) |

## Pruebas

```bash
make check
```

## Privacidad

Local-first: el servidor escucha solo en `127.0.0.1:18000`, sin red externa, sin CDN, sin telemetría. Tus datos nunca salen de tu máquina.

## Límites honestos

Límites honestos: planificador local sobre datos que tú aportas. Los tiempos son estimaciones (espera = mitad del intervalo); no tiene tráfico en vivo, GPS ni horarios oficiales y no sustituye la información oficial de la autoridad de transporte.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
