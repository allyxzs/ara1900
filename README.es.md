<p align="center"><img src="assets/demo.gif" alt="ARA 1900 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1900 logo" width="120"></p>

# ARA 1900 — Receituário Vivo · Feiras e Mercados

**Recetas organizadas según lo que el puesto del mercado realmente ofrece hoy.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1900/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1900 — Receituário Vivo · Feiras e Mercados — toma tu cesta del mercado (artículos, cantidades, unidades y precios) y un recetario, y ordena cada receta según cuánto cubre ya la cesta. Convierte g/kg, ml/l y unidad/docena, pone precio a los ingredientes que usaría cada receta, lista lo que falta y marca lo que puedes cocinar ahora.

- Tablero de puesto de mercado con toldo a rayas y cajas de ingredientes
- Cobertura %, artículos faltantes y costo de ingredientes usados por receta
- Conversión g/kg · ml/l · unidad/docena, precios proporcionales de la cesta
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1900](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1900 demo
./bin/ara1900 match exemplo/feira.json
./bin/ara1900 grafico assets/grafico.svg
./bin/ara1900 serve   # http://127.0.0.1:19000
make check
```

## Demo determinista

```text
ARA 1900 — Receituário Vivo · Feiras e Mercados (demo, 2026-12-18)
basket 10 items · cost 68.00 · 3 cookable now · best Omelete da feira
1. Omelete da feira                   coverage 100.0% · score  98.5 · 15 min · 2 servings · ingredients 8.40 · nothing missing
2. Feijao fradinho com couve e farofa coverage 100.0% · score  96.5 · 35 min · 4 servings · ingredients 9.45 · nothing missing
3. Caldo de mandioca com couve        coverage 100.0% · score  96.0 · 40 min · 4 servings · ingredients 8.90 · nothing missing
4. Bolo de fuba com queijo            coverage  60.0% · score  47.0 · 50 min · 8 servings · ingredients 8.25 · missing fuba 0/300 g, acucar 0/200 g
5. Moqueca de peixe                   coverage  50.0% · score  37.5 · 45 min · 4 servings · ingredients 4.20 · missing peixe 0/800 g, leite de coco 0/400 ml
```

## Ejemplo de entrada

[`exemplo/feira.json`](exemplo/feira.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1900","porta":19000}` — comprobación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/match` | análisis principal (cuerpo JSON) |

## Pruebas

```bash
make check
```

## Privacidad

Local-first: el servidor escucha solo en `127.0.0.1:19000`, sin red externa, sin CDN, sin telemetría. Tus datos nunca salen de tu máquina.

## Límites honestos

Límites honestos: la cobertura y los costos vienen solo de la cesta y las recetas que aportas; los precios son los que escribiste, no cotizaciones en vivo del mercado. No juzga frescura, nutrición ni seguridad alimentaria: inspecciona los productos, lávalos, respeta las fechas de caducidad y cocina bien cuando haga falta. No sustituye a un nutricionista ni las guías de seguridad alimentaria.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
